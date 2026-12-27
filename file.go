// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastooxml

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"iter"
	"maps"
	"os"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/clean"
	"github.com/go-fast-docs/go-fast-core/input"
	"github.com/go-fast-docs/go-fast-core/loss"
	"github.com/go-fast-docs/go-fast-core/metafile"
	"github.com/go-fast-docs/go-fast-core/picture"
	"github.com/go-fast-docs/go-fast-core/xmlscan"
	"github.com/go-fast-docs/go-fast-ooxml/internal/media"
	"github.com/go-fast-docs/go-fast-ooxml/internal/ns"
	"github.com/go-fast-docs/go-fast-ooxml/internal/opc"
	"github.com/go-fast-docs/go-fast-ooxml/internal/pml"
	"github.com/go-fast-docs/go-fast-ooxml/internal/props"
	"github.com/go-fast-docs/go-fast-ooxml/internal/sml"
	"github.com/go-fast-docs/go-fast-ooxml/internal/unit"
	"github.com/go-fast-docs/go-fast-ooxml/internal/vsd"
	"github.com/go-fast-docs/go-fast-ooxml/internal/warn"
	"github.com/go-fast-docs/go-fast-ooxml/internal/wml"
	"github.com/go-fast-docs/go-fast-ooxml/internal/xmlroot"
)

// File is a Word, Excel, PowerPoint or Visio file opened for reading a part
// at a time: a Word document's one body, a workbook's sheets, a
// presentation's slides, a drawing's pages. Opening a file identifies it
// and reads its properties and what its parts share; the parts are read
// when they are asked for, so a caller that handles one part and lets it
// go holds little at a time however large the file is.
//
// The parts are the same as those in the document that Extract returns,
// each complete: its warnings are on it, and what the file declares about
// the display of its text is set (Part.Finish has been called).
//
// A File is safe for concurrent use. A limit of Options.Limits counts
// over one pass: one call of Document, Part or Children, or one run
// through Parts or Rows. Passes that run at the same time share what is
// read of the file, and one that meets a limit then reads its parts again
// by itself: they are cut where they would have been alone. Rows, which
// reads nothing twice, shares nothing: while another pass runs it has an
// opening of the file to itself, which the File keeps for later calls.
// Only the files embedded in the parts may be given more of
// Limits.MaxDecodedBytes than alone.
type File struct {
	e         Extractor
	opts      gofastcore.Options
	r         *input.Reader // the file
	size      int64
	body      io.ReaderAt // the package: the file, or what it decrypts to
	bodySize  int64
	closer    io.Closer
	source    gofastcore.Source
	meta      gofastcore.Metadata
	opened    []gofastcore.Warning // warnings about the document known when it was opened
	decrypted bool                 // the file was encrypted, and unlock decrypted it
	xml       xmlroot.Kind         // what the file is, if it is XML: a Flat OPC package, or not read
	within    int64                // for a file embedded in a document: the bytes that document has left to decompress; 0 otherwise
	parts     int
	stored    int // the index of the stored part, or -1
	noun      string
	sheets    []Sheet

	mu       sync.Mutex
	sess     *session            // the reading in use
	spare    []*session          // readings Rows had beside others, free to be used again
	running  int                 // the passes under way
	most     int                 // the most there were at once since there was none
	tallies  map[int]*unit.Tally // what the parts read so far found out, by index
	drawings metafile.Remarks    // what there is to say of the drawings of Windows they show
	replaced opc.Replaced        // what the scanners read as U+FFFD in the readings other than sess
	over     bool                // the decompression budget ran out when the file was opened
	// What the latest pass over the parts took, which the files embedded
	// in them cannot have (Children): of the text, and of the
	// decompression budget.
	took, cost int64
	// What the latest Children left out: the embedded files past the most
	// a document lists, and those the decompression budget ran out before.
	past      int
	childOver bool
}

// session is one opening of the package: its archive, with its
// decompression budget, and the format's reader on it.
type session struct {
	pkg *opc.Package
	src unit.Source
	// What its scanners read as U+FFFD, until the latest pass began and
	// since.
	before, replaced opc.Replaced

	// Under File.mu: the passes that use it now; whether a pass has used
	// it; whether more than one has since it was last free; whether one
	// has it to itself; whether a limit has cut it short, so that it is
	// not used again; whether Rows has had it, so that it is kept when
	// another is in use; and whether what it counted is to be forgotten,
	// as the one pass that used it begins again on another.
	users                                  int
	used, shared, alone, cut, rows, forget bool
}

// weight returns what the part with the given index weighs where parts wait
// behind a picture (File.Parts): the bytes of its XML as the package states
// them, 0 where the reader of the format gives none. It is the same in
// every reading of a file.
func (s *session) weight(index int) int64 {
	if w, ok := s.src.(interface{ Weight(index int) int64 }); ok {
		// A hostile archive can state anything, and -1 is a part that is
		// not there.
		return min(max(w.Weight(index), 0), 1<<40)
	}
	return 0
}

// reading is what the context tells a file embedded in a document of the
// reading of the parts it is read in (File.pass).
type reading struct {
	// inOrder: it is the second reading, and the last, which reads
	// everything in it in order, as the one worker does that reads the
	// document. No limit has any of it read again.
	inOrder bool
	// givenUp: a limit was met in an embedded file, which was read by
	// several workers. All of the document is read again in order, the
	// embedded file with it, which therefore is not read again before.
	givenUp atomic.Bool
	// cancel ends the reading: what it would still find is not wanted,
	// and has the whole of the limits each embedded file gave back.
	cancel context.CancelFunc
}

// giveUp says that a limit was met, and ends the reading.
func (r *reading) giveUp() {
	r.givenUp.Store(true)
	r.cancel()
}

// readingKey is the context key of the reading.
type readingKey struct{}

// errReadAgain is the error of an embedded file that is not read to its
// end, as the document it is in is read again.
var errReadAgain = fmt.Errorf("gofastooxml: a limit was reached; the file is read again with the document that embeds it: %w", gofastcore.ErrLimitExceeded)

// mark notes in res, just read, whether the decompression budget has run
// out, which the package knows whether or not a reader took notice, and
// whether the part says so.
func (s *session) mark(res *unit.Result) {
	res.Over, res.Told = s.pkg.Spent(), saysDecode(res.Part.Warnings)
}

// saysDecode reports whether one of ws says that the limit on decoded
// bytes was reached. It goes by the message, which is safe: the readers
// and this function have it from the same function of go-fast-core, no
// warning with this code holds text of the file before it, and the
// warnings of the document that are asked too have no other mark.
func saysDecode(ws []gofastcore.Warning) bool {
	for i := range ws {
		if ws[i].Code == gofastcore.WarnLimitExceeded && strings.HasPrefix(ws[i].Message, gofastcore.DecodeLimitMessage("")) {
			return true
		}
	}
	return false
}

// Sheet is a sheet of a workbook as the workbook lists it.
type Sheet struct {
	// Number is the sheet's part number, from 1.
	Number int
	// Name is the sheet's name.
	Name string
	// Hidden says the workbook marks the sheet hidden.
	Hidden bool
}

// Open opens the named file with default settings. It is
// (&Extractor{}).Open.
func Open(path string, opts *gofastcore.Options) (*File, error) {
	return (&Extractor{}).Open(path, opts)
}

// OpenBytes opens a file held in memory with default settings.
func OpenBytes(data []byte, opts *gofastcore.Options) (*File, error) {
	return (&Extractor{}).OpenBytes(data, opts)
}

// OpenReaderAt opens a file of the given size read through r, with
// default settings.
func OpenReaderAt(r io.ReaderAt, size int64, opts *gofastcore.Options) (*File, error) {
	return (&Extractor{}).OpenReaderAt(r, size, opts)
}

// Open opens the named file. The file name is recorded as the source
// name unless opts.Name is set. Close the File when done with it.
func (e *Extractor) Open(path string, opts *gofastcore.Options) (*File, error) {
	return e.openFile(context.Background(), path, opts)
}

func (e *Extractor) openFile(ctx context.Context, path string, opts *gofastcore.Options) (*File, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	info, err := file.Stat()
	if err != nil {
		file.Close()
		return nil, err
	}
	var o gofastcore.Options
	if opts != nil {
		o = *opts
	}
	if o.Name == "" {
		o.Name = path
	}
	f, err := e.open(ctx, file, info.Size(), &o)
	if err != nil {
		file.Close()
		return nil, err
	}
	f.closer = file
	return f, nil
}

// OpenBytes opens a file held in memory. The bytes must not change while
// the File is in use.
func (e *Extractor) OpenBytes(data []byte, opts *gofastcore.Options) (*File, error) {
	return e.OpenReaderAt(bytes.NewReader(data), int64(len(data)), opts)
}

// OpenReaderAt opens a file of the given size read through r, which must
// stay readable until the File is closed. The errors are those of
// Extract.
//
// A password-protected file is opened with Options.Password. Trying a
// password takes as long as the file's encryption is made to take: a
// hundredth of a second is usual.
func (e *Extractor) OpenReaderAt(r io.ReaderAt, size int64, opts *gofastcore.Options) (*File, error) {
	return e.open(context.Background(), r, size, opts)
}

func (e *Extractor) open(ctx context.Context, r io.ReaderAt, size int64, opts *gofastcore.Options) (*File, error) {
	if r == nil {
		return nil, fmt.Errorf("gofastooxml: no input to read: %w", gofastcore.ErrMalformed)
	}
	in := input.New("gofastooxml", r)
	f, err := e.openInput(ctx, in, size, opts)
	return f, in.Explain(ctx, err)
}

// openInput is open, of an input there is.
func (e *Extractor) openInput(ctx context.Context, r *input.Reader, size int64, opts *gofastcore.Options) (*File, error) {
	f := &File{r: r, size: size, body: r, bodySize: size, tallies: map[int]*unit.Tally{}}
	if e != nil {
		f.e = *e
	}
	if opts != nil {
		f.opts = *opts
	}
	// A file embedded in a document may decompress what that document
	// has left to decompress, and no more: the limit is the document's
	// and its embedded files' together.
	if parent := gofastcore.DecodeBudgetFrom(ctx); parent != nil {
		f.within = max(parent.Left(), 1)
	}
	if limit := gofastcore.ResolveLimit(f.opts.Limits.MaxInputBytes, DefaultMaxInputBytes); size > limit {
		return nil, fmt.Errorf("gofastooxml: input is %d bytes, limit is %d: %w", size, limit, gofastcore.ErrLimitExceeded)
	}
	if size < 4 {
		return nil, fmt.Errorf("gofastooxml: input is %d bytes: %w", size, gofastcore.ErrMalformed)
	}
	// A compound file is a password-protected package, which is opened
	// here, or a file of the formats before these, which is not read.
	if err := f.unlock(ctx); err != nil {
		return nil, err
	}
	if !f.decrypted {
		if err := f.detectXML(); err != nil {
			return nil, err
		}
	}
	sess, err := f.open(ctx, true)
	if err != nil {
		if f.over {
			// The document this one is embedded in, if it is, is told that
			// all it had left was taken, and more.
			gofastcore.DecodeBudgetFrom(ctx).Settle(-1)
		}
		return nil, err
	}
	f.sess, f.over = sess, sess.pkg.Spent()
	sess.cut = sess.src.Limited()
	f.parts, f.noun = sess.src.Len(), sess.src.Noun()
	f.stored = sess.src.Stored()
	if book, ok := sess.src.(*sml.Book); ok {
		for i, sh := range book.Sheets() {
			f.sheets = append(f.sheets, Sheet{Number: i + 1, Name: sh.Name, Hidden: sh.Hidden})
		}
	}
	return f, nil
}

// refused is the error for a package that could not be opened; first is
// open's.
func (f *File) refused(first bool, err error) error {
	if first {
		f.over = errors.Is(err, opc.ErrBudget)
	}
	return wrap(err)
}

// open opens the package and the format's reader on it. first says this
// is the opening of the File, which keeps what is found out about the
// document; a later opening goes through the same steps, so that it
// meets every limit where the first did.
func (f *File) open(ctx context.Context, first bool) (*session, error) {
	opts := &f.opts
	members := int(gofastcore.ResolveLimit(int64(f.e.MaxArchiveMembers), DefaultMaxArchiveMembers))
	decoded := gofastcore.ResolveLimit(opts.Limits.MaxDecodedBytes, DefaultMaxDecodedBytes)
	if f.within > 0 {
		decoded = min(decoded, f.within)
	}
	lim := opc.Limits{MaxDecodedBytes: decoded, MaxMembers: members}
	switch f.xml {
	case xmlroot.SpreadsheetML:
		return f.openSpreadsheetML(first, lim)
	case xmlroot.WordML:
		return f.openWordML(first, lim)
	}
	var pkg *opc.Package
	var err error
	if f.xml == xmlroot.FlatOPC {
		pkg, err = opc.OpenFlat(f.body, f.bodySize, lim)
	} else {
		pkg, err = opc.Open(f.body, f.bodySize, lim)
	}
	if err != nil {
		return nil, f.refused(first, err)
	}
	sess := &session{pkg: pkg}
	pkg.CountReplaced(&sess.replaced)
	main, format, mime, err := pkg.Main()
	if err != nil {
		switch d := pkg.FlatDamage(); {
		case pkg.Recovered() != nil:
			err = opc.ErrCutOff // the part that says what the file is was lost with its end
		case d != nil:
			err = fmt.Errorf("%w: %s", opc.ErrDamaged, d.Message())
		}
		return nil, f.refused(first, err)
	}
	meta, err := props.Read(pkg)
	if first {
		f.source = gofastcore.Source{Format: string(format), MIME: mime, Name: opts.Name, Size: f.size}
		f.meta = meta.Metadata
		f.meta.Encrypted = f.decrypted
		warn := func(severity gofastcore.Severity, code, message string) {
			f.opened = append(f.opened, gofastcore.Warning{Code: code, Severity: severity, Message: message})
		}
		for _, name := range meta.Damaged {
			warn(gofastcore.SeverityWarning, gofastcore.WarnInputStreamDamaged,
				"the document properties ("+clean.Label(name)+") could not be read to their end; the properties read before the damage are kept")
		}
		// The package's own relationships name the main part and the
		// properties (Main, props.Read), which use those read before
		// damage. The decompression budget running out in them stops
		// Main, and the file is not read.
		if _, err := pkg.RootRels(); err != nil && !errors.Is(err, opc.ErrBudget) {
			warn(gofastcore.SeverityWarning, gofastcore.WarnInputStreamDamaged,
				"the package's relationships ("+opc.RelsName("")+") could not be read to their end; the relationships read before the damage are used")
		}
		f.opened = append(f.opened, meta.Warnings()...)
		cleaned(warn, meta.Cleaned, "the document properties")
		if rec := pkg.Recovered(); rec != nil {
			warn(gofastcore.SeverityWarning, gofastcore.WarnInputRepaired, rec.Message(clean.Label))
		}
		if d := pkg.FlatDamage(); d != nil {
			warn(gofastcore.SeverityWarning, gofastcore.WarnInputRepaired, clean.Label(d.Message()))
		}
		if pkg.Flat() {
			// The same document as the archive would be, written as one
			// XML file.
			if f.meta.Extra == nil {
				f.meta.Extra = map[string]string{}
			}
			f.meta.Extra["packaging"] = "flat_opc"
		}
		if n := pkg.Ambiguous(); n > 0 {
			warn(gofastcore.SeverityWarning, gofastcore.WarnInputAmbiguous,
				fmt.Sprintf("%d archive members are named twice or share a name; programs differ in which they read", n))
		}
		if pkg.Untyped() {
			warn(gofastcore.SeverityInfo, gofastcore.WarnInputRepaired, "the package has no table of content types ([Content_Types].xml); its parts were found by the relationships that lead to them")
		}
		if errors.Is(err, opc.ErrBudget) {
			warn(gofastcore.SeverityError, gofastcore.WarnLimitExceeded, gofastcore.DecodeLimitMessage("the document properties are cut off there"))
		}
	}
	switch format {
	case opc.Docx:
		body := wml.Open(pkg, main, opts)
		body.Pages = meta.Pages
		sess.src = body
	case opc.Xlsx:
		sess.src = sml.Open(pkg, main, opts, sml.Config{
			MaxCells: gofastcore.ResolveLimit(f.e.MaxCells, DefaultMaxCells),
		})
	case opc.Vsdx:
		sess.src = vsd.Open(pkg, main, opts, vsd.Config{
			MaxCells: gofastcore.ResolveLimit(f.e.MaxCells, DefaultMaxCells),
			Size:     f.size,
			Stencil:  strings.HasPrefix(mime, "application/vnd.ms-visio.stencil"),
		})
	default:
		sess.src = pml.Open(ctx, pkg, main, opts, pml.Config{
			MaxCells: gofastcore.ResolveLimit(f.e.MaxCells, DefaultMaxCells),
			Size:     f.size,
		})
	}
	if err := ctx.Err(); err != nil {
		return nil, err // what was read then is not all there is
	}
	return sess, nil
}

// Close closes the file if Open opened it. The File must not be used
// afterwards.
func (f *File) Close() error {
	if f.closer == nil {
		return nil
	}
	return f.closer.Close()
}

// Format returns the kind of file: "docx", "xlsx", "pptx" or "vsdx". A
// macro-enabled file or a template is the format it is a variant of, and
// so is a Visio stencil; a binary workbook (.xlsb) is "xlsx"; a package written as one XML file
// (Flat OPC) is the format of the package. An Excel 2003 XML spreadsheet
// is "spreadsheetml", a Word 2003 XML document "wordml".
func (f *File) Format() string { return f.source.Format }

// Source returns what is known of where the document came from, as in
// gofastcore.Document.Source.
func (f *File) Source() gofastcore.Source { return f.source }

// Metadata returns the document's properties.
func (f *File) Metadata() gofastcore.Metadata { return f.meta }

// Outline returns the document's own table of contents, as in
// gofastcore.Document.Outline: a presentation's sections, each with the
// number of its first slide. It is known once the file is open.
func (f *File) Outline() []gofastcore.OutlineItem {
	f.mu.Lock()
	src := f.sess.src
	f.mu.Unlock()
	if o, ok := src.(interface {
		Outline() []gofastcore.OutlineItem
	}); ok {
		return o.Outline()
	}
	return nil
}

// NumParts returns the number of parts: 1 for a Word document, the
// number of sheets of a workbook, the number of slides of a
// presentation, the number of pages of a drawing that are parts (its
// foreground pages, its background pages behind no page, and a stencil's
// masters). A workbook, presentation or drawing with none has one part,
// which says so. A document that stores what it shows nowhere (defined
// names, macro code, data recordsets) has one more, last, of kind
// gofastcore.PartStored; it comes with the whole document, not with a
// range of parts.
func (f *File) NumParts() int { return f.parts }

// Sheets lists the sheets of a workbook in order, without reading them.
// It is empty for other formats.
func (f *File) Sheets() []Sheet { return append([]Sheet(nil), f.sheets...) }

// How a pass uses a reading (acquire).
type sharing int

const (
	shared sharing = iota // with the passes that run at the same time
	alone                 // with none
	unused                // with none, nor any before
)

// acquire returns a reading to make a pass with: the one in use if no
// limit has cut it short, no pass has it to itself and how allows it,
// otherwise one that Rows had and is free (free), or a new one, since what
// a reading keeps after meeting a limit is what the limit left of it. The
// limits count from here, unless another pass is using it. used says that
// one has. The caller releases it.
func (f *File) acquire(ctx context.Context, how sharing) (sess *session, used bool, err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	sess = f.sess
	usable := !sess.cut && !sess.alone && !f.spent(sess)
	if !usable || how != shared && sess.users > 0 || how == unused && sess.used {
		if n := len(f.spare); n > 0 && how != unused {
			sess, f.spare = f.spare[n-1], f.spare[:n-1]
		} else if sess, err = f.open(ctx, false); err != nil {
			return nil, false, f.r.Explain(ctx, err)
		}
		if !usable {
			f.use(sess)
		} // else the one in use stays so, for other passes
	}
	if sess.users == 0 {
		// What was counted until now stays counted if this pass gives
		// the session up.
		sess.before.Take(&sess.replaced)
		sess.src.Begin()
	}
	sess.alone = how != shared
	sess.rows = sess.rows || how == alone
	used = sess.used
	f.join(sess)
	return sess, used, nil
}

// use puts sess in the place of the reading in use, whose counts are
// kept. The caller holds f.mu.
func (f *File) use(sess *session) {
	f.keep(f.sess)
	f.sess = sess
}

// free keeps sess, which a pass has released, for later ones if it is one
// Rows had and no limit has cut it short. It keeps no more than would have
// served the passes that ran at once, and one at most when none runs. The
// caller holds f.mu.
func (f *File) free(sess *session) {
	if sess != f.sess && sess.rows && sess.users == 0 && !sess.cut && !f.spent(sess) {
		f.spare = append(f.spare, sess)
	}
	if f.running == 0 {
		f.most = 0
	}
	if n := max(1, f.most-1); len(f.spare) > n {
		clear(f.spare[n:])
		f.spare = f.spare[:n]
	}
}

// keep has the File count what sess did, unless that is to be forgotten.
func (f *File) keep(sess *session) {
	f.replaced.Copy(&sess.before)
	if !sess.forget {
		f.replaced.Copy(&sess.replaced)
	}
}

// join counts one more pass that uses sess; the caller holds f.mu.
func (f *File) join(sess *session) {
	f.running++
	f.most = max(f.most, f.running)
	sess.users++
	sess.used = true
	sess.shared = sess.shared || sess.users > 1
}

// release counts one less; sess may be nil.
func (f *File) release(sess *session) {
	if sess == nil {
		return
	}
	f.mu.Lock()
	f.running--
	if sess.users--; sess.users == 0 {
		sess.shared, sess.alone = false, false
	}
	if sess != f.sess {
		f.keep(sess)
	}
	f.free(sess)
	f.mu.Unlock()
}

// disturbed reports whether other passes used sess while one did, so that
// a limit may have been met for what they read.
func (f *File) disturbed(sess *session) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return sess.shared
}

// apart returns a reading that no pass uses while the files embedded in
// the parts of tallies are read: sess, which the caller uses, if no other
// pass does, else a new one. What the parts took of the decompression
// budget, cost, is gone from it. done gives it back.
func (f *File) apart(ctx context.Context, sess *session, tallies []*unit.Tally, cost int64) (_ *session, done func()) {
	f.mu.Lock()
	defer f.mu.Unlock()
	own, was := sess, sess.alone
	if sess.users > 1 {
		if !slices.ContainsFunc(tallies, func(t *unit.Tally) bool { return len(t.Rels) > 0 }) {
			return sess, func() {} // nothing will be read
		}
		fresh, err := f.open(ctx, false)
		if err != nil {
			return sess, func() {} // the file can no longer be read, which reading them says
		}
		own, was = fresh, false
	}
	own.alone = true
	own.src.Begin()
	own.pkg.Restore(own.pkg.Budget() - cost)
	return own, func() {
		f.mu.Lock()
		own.alone = was
		if own != sess {
			sess.replaced.Copy(&own.replaced)
		}
		f.mu.Unlock()
	}
}

// spent reports whether the decompression budget ran out in sess after it
// was opened. A file whose opening takes all of it, as one with a bomb in
// its properties does, is the same in every reading: nothing is read again
// for it.
func (f *File) spent(sess *session) bool { return !f.over && sess.pkg.Spent() }

// spoil records that a limit has cut a reading short.
func (f *File) spoil(sess *session) {
	f.mu.Lock()
	sess.cut = true
	f.mu.Unlock()
}

// selection returns the indexes of the parts Options.Parts asks for, cut
// to Options.Limits.MaxParts.
func (f *File) selection() (selected []int, asked int, err error) {
	whole := f.opts.Parts == (gofastcore.PartRange{})
	for i := 0; i < f.parts; i++ {
		// The stored part comes with the whole document only.
		if i == f.stored && !whole {
			continue
		}
		if f.opts.Parts.Contains(i + 1) {
			selected = append(selected, i)
		}
	}
	if len(selected) == 0 {
		return nil, 0, fmt.Errorf("gofastooxml: the %s has %s, numbered from 1: %w", f.kind(), counted(f.parts, f.noun), gofastcore.ErrNoPartsSelected)
	}
	asked = len(selected)
	if limit := f.opts.Limits.MaxParts; limit > 0 && asked > limit {
		selected = selected[:limit]
	}
	return selected, asked, nil
}

// kind names the kind of document.
func (f *File) kind() string {
	switch f.source.Format {
	case "xlsx", formatSpreadsheetML:
		return "workbook"
	case "pptx":
		return "presentation"
	case "vsdx":
		return "drawing"
	}
	return "Word document"
}

// pass reads the parts with the given indexes and hands each to yield,
// in order, until yield returns false. window is how many parts may be
// read ahead of the one being handed on; zero means all of them.
//
// With more than one worker, which parts are read before a limit is
// reached depends on which worker gets there first. What a limit leaves
// out must not, so when one is met the parts are read again in order on
// a reading of their own, and those already handed on, which are the
// same in both, are passed over. So it is with one worker when another
// pass used the same reading meanwhile. The reading given up leaves
// nothing behind: what it found is its own and goes with it, and what
// was taken of the limits is given back (attempt).
//
// A document that embeds this file may be in either of the two readings
// itself (reading). In the first, this file is not read again but the
// document told to be; in the second it is read in order at once. So the
// files of a chain, each embedded in the one before, are read twice at
// most, however long it is, and not twice at every step.
//
// document says that the parts are a document's, which is to say only
// what was found in them: where they are not all the file has, or a limit
// is met, they are read on a reading no other pass has used.
//
// Each part is read on one of the workers that pictures makes pictures on.
//
// The caller releases the session returned, with an error too; cost is
// what the parts took of the decompression budget.
func (f *File) pass(ctx context.Context, selected []int, window int, document bool, pictures *picture.Delivery, yield func(index int, res *unit.Result) bool) (used *session, cost int64, err error) {
	how := shared
	if document && len(selected) < f.parts {
		how = unused
	}
	sess, before, err := f.acquire(ctx, how)
	if err != nil {
		return nil, 0, err
	}
	whole, text := ctx, gofastcore.TextBudgetFrom(ctx)
	outer, _ := whole.Value(readingKey{}).(*reading)
	ctx, keep, undo := f.attempt(whole)
	// What the parts take of the text the document may hold, and of the
	// bytes it may decompress, is not there for the files they embed,
	// which Children reads later on budgets of its own. Of a pass left
	// early nothing is counted: how far the workers had read ahead by
	// then depends on how many there are. Nor are the bytes of a pass
	// that shared its reading: whose they were is not known.
	start, budget := text.Left(), sess.pkg.Budget()
	f.mu.Lock()
	f.took, f.cost = 0, 0
	f.mu.Unlock()
	handed := 0
	var order ordered
	hand := yield
	yield = func(index int, res *unit.Result) bool {
		handed++
		return hand(index, res)
	}
	defer func() {
		if handed == len(selected) && used != nil {
			if !f.disturbed(used) {
				cost = budget - used.pkg.Budget()
			}
			f.mu.Lock()
			f.took, f.cost = start-text.Left(), cost
			f.mu.Unlock()
		}
		if used != sess {
			f.release(sess) // given up, or with an error
		} else {
			keep()
		}
	}()
	// again reads the parts again in order, those handed on passed over.
	again := func() (*session, int64, error) {
		f.mu.Lock()
		sess.forget = !sess.shared
		f.mu.Unlock()
		undo()
		if outer != nil && !outer.inOrder {
			outer.giveUp()
			return nil, 0, errReadAgain
		}
		fresh, err := f.inOrder(whole, selected, handed, pictures, yield)
		return fresh, 0, err
	}
	workers := f.opts.Workers
	if workers <= 0 {
		workers = runtime.GOMAXPROCS(0)
	}
	workers = min(workers, len(selected))
	if workers <= 1 || outer != nil && outer.inOrder {
		limited := false
		for _, index := range selected {
			pictures.Enter()
			res := sess.src.Read(ctx, index)
			pictures.Leave()
			if err := ctx.Err(); err != nil {
				return sess, 0, err
			}
			order.part(ctx, sess.pkg, res)
			limited = limited || res.Limited || sess.src.Limited() || f.spent(sess) || text.HeldOver()
			if limited {
				f.spoil(sess)
				if f.disturbed(sess) || document && before || outer != nil && !outer.inOrder {
					return again()
				}
			}
			sess.mark(res)
			if !yield(index, res) {
				break
			}
		}
		return sess, 0, nil
	}
	if window <= 0 {
		window = len(selected)
	}
	// The workers take the parts in order, and each is handed on as soon
	// as it and those before it are read: no more than window are begun
	// and not yet handed on. A part handed on was read to its end with
	// nothing cut, and so were those before it, so a reading in order
	// would have given the same; when a limit is met, the parts not yet
	// handed on are read again in order.
	first := &reading{}
	ctx, first.cancel = context.WithCancel(context.WithValue(ctx, readingKey{}, first))
	defer first.cancel()
	n := len(selected)
	results := make([]*unit.Result, n)
	ready := make([]chan struct{}, n)
	for k := range ready {
		ready[k] = make(chan struct{})
	}
	slots := make(chan struct{}, window) // a part begun and not yet handed on holds one
	stop := make(chan struct{})
	var limited atomic.Bool
	var next atomic.Int64
	var wg sync.WaitGroup
	for w := 0; w < min(workers, n); w++ {
		wg.Go(func() {
			for {
				select {
				case <-stop:
					return
				default:
				}
				select {
				case slots <- struct{}{}:
				case <-stop:
					return
				}
				k := int(next.Add(1)) - 1
				if k >= n || ctx.Err() != nil {
					return
				}
				pictures.Enter()
				res := sess.src.Read(ctx, selected[k])
				pictures.Leave()
				results[k] = res
				if res.Limited {
					limited.Store(true)
				}
				close(ready[k])
			}
		})
	}
	finish := func() {
		close(stop)
		wg.Wait()
	}
	for k := range n {
		select {
		case <-ready[k]:
		case <-ctx.Done():
		}
		if err := ctx.Err(); err != nil && !first.givenUp.Load() {
			finish()
			return sess, 0, err
		}
		if limited.Load() || first.givenUp.Load() || sess.src.Limited() || f.spent(sess) || text.HeldOver() {
			finish()
			f.spoil(sess)
			return again()
		}
		res := results[k]
		results[k] = nil // handed on: not held here
		if order.part(ctx, sess.pkg, res); res.Limited || f.spent(sess) || text.HeldOver() {
			finish()
			f.spoil(sess)
			return again()
		}
		<-slots
		if !yield(selected[k], res) {
			finish()
			return sess, 0, nil
		}
	}
	finish()
	return sess, 0, nil
}

// ordered is what is settled for the parts in their order, before each is
// handed on: at which of the pictures that show a drawing of Windows the
// text in it is given, which takes it from the text the document may hold,
// and the numbers of the files whose looks pictures are.
type ordered struct {
	texts metafile.Texts
	links media.Numbers
}

func (o *ordered) part(ctx context.Context, pkg *opc.Package, res *unit.Result) {
	if !o.texts.Part(ctx, &res.Part) {
		res.Limited = true
	}
	if res.Children == nil { // a Word document's reader has numbered its own
		o.links.Part(pkg, &res.Part, res.Rels, res.Linked)
	}
}

// inOrder reads the parts one after another on a reading of its own,
// and hands on those after the first handed, which were handed on
// before.
func (f *File) inOrder(ctx context.Context, selected []int, handed int, pictures *picture.Delivery, yield func(index int, res *unit.Result) bool) (*session, error) {
	sess, err := f.open(ctx, false)
	if err != nil {
		return nil, f.r.Explain(ctx, err)
	}
	// It has met the limit too by the end, so it is kept only for what
	// it knows of the document, not to read with again.
	f.mu.Lock()
	sess.cut = true
	f.use(sess)
	f.join(sess)
	f.mu.Unlock()
	sess.src.Begin()
	ctx, keep, _ := f.attempt(context.WithValue(ctx, readingKey{}, &reading{inOrder: true}))
	defer keep()
	var order ordered
	for k, index := range selected {
		pictures.Enter()
		res := sess.src.Read(ctx, index)
		pictures.Leave()
		if err := ctx.Err(); err != nil {
			return sess, err
		}
		order.part(ctx, sess.pkg, res) // of those handed on before too: where the text ends depends on them
		sess.mark(res)
		if k >= handed && !yield(index, res) {
			break
		}
	}
	return sess, nil
}

// given is the parts that a picture.Delivery was given and has not yet
// handed on, which it does in their order: one function hands them all on,
// where one for each part would cost an allocation.
type given struct {
	parts  []givenPart
	weight int64 // of all of them
}

type givenPart struct {
	index  int
	res    *unit.Result
	weight int64
}

func (g *given) add(index int, res *unit.Result, weight int64) {
	g.parts = append(g.parts, givenPart{index, res, weight})
	g.weight += weight
}

// next takes the part to be handed on.
func (g *given) next() (int, *unit.Result) {
	p := g.parts[0]
	g.parts = slices.Delete(g.parts, 0, 1)
	g.weight -= p.weight
	return p.index, p.res
}

// maxHeld is what the parts may weigh that are read and wait behind a
// picture still being made (Parts), besides those read ahead.
const maxHeld = 64 << 20

// weight is that of session, of the reading in use.
func (f *File) weight(index int) int64 {
	f.mu.Lock()
	sess := f.sess
	f.mu.Unlock()
	return sess.weight(index)
}

// summary is the source's Summary of the parts of tallies, with what there
// is to say of the drawings of Windows they show: each is counted once,
// however many parts show it.
func summary(sess *session, tallies []*unit.Tally, drawings *metafile.Remarks) []gofastcore.Warning {
	if drawings.Empty() {
		return sess.src.Summary(tallies)
	}
	unread := map[string]int{}
	for _, u := range drawings.Unread() {
		if u.N > 0 {
			unread[u.One] = u.N
		}
	}
	out := sess.src.Summary(append(slices.Clone(tallies), &unit.Tally{Unread: unread}))
	if w, ok := drawings.Limited(); ok {
		out = append(out, w)
	}
	return out
}

// record keeps what reading a part found out about the document. Most
// parts find out nothing, and of those nothing is kept: what a File holds
// on to does not grow with the parts read.
func (f *File) record(index int, t *unit.Tally, drawings *metafile.Remarks) {
	// Of its relationships only those that embed a file are needed, an
	// ActiveX control's among them (media.Embedded hands on its state).
	var embeds []opc.Rel
	for _, rel := range t.Rels {
		if !rel.External && ns.IsRel(rel.Type, ns.RelOLEObject, ns.RelPackage, ns.RelAltChunk, ns.RelControl) {
			embeds = append(embeds, rel)
		}
	}
	t.Rels = embeds
	empty := len(t.Unread) == 0 && len(t.Damaged) == 0 && t.External == 0 && t.Programs == 0 && t.Actions == 0 && t.FormMacros == 0 &&
		!t.Over && !t.Told && t.MacroButtons == 0 && t.ScriptLinks == 0 && t.PrintFields == 0 && !t.Macros && !t.Limited &&
		len(t.Rels) == 0 && len(t.Warnings) == 0 && len(t.Children) == 0 && t.Unknown == nil && t.Sheet == nil
	f.mu.Lock()
	f.drawings.Join(drawings)
	if empty {
		delete(f.tallies, index)
	} else {
		f.tallies[index] = t
	}
	f.mu.Unlock()
}

// known returns copies of what the parts read so far found out, in the
// order of the parts, with the indexes of those parts.
func (f *File) known() (*session, []int, []*unit.Tally) {
	f.mu.Lock()
	defer f.mu.Unlock()
	indexes := make([]int, 0, len(f.tallies))
	for index := range f.tallies {
		indexes = append(indexes, index)
	}
	sort.Ints(indexes)
	out := make([]*unit.Tally, len(indexes))
	for i, index := range indexes {
		tally := *f.tallies[index]
		out[i] = &tally
	}
	return f.sess, indexes, out
}

// embedded extracts the files embedded in the parts whose tallies are
// given, through Options.Child, each file once. An embedded file that
// could not be read is added to the damaged parts of the tally of the
// part that embeds it. A document lists no more than warn.MaxObjects of
// them, over all its parts: past counts those left out, and over says
// that the decompression budget ran out while one was read. cost is what
// the parts took of that budget.
func (f *File) embedded(ctx context.Context, sess *session, tallies []*unit.Tally, cost int64) (out []*gofastcore.Document, past int, over bool) {
	sess, done := f.apart(ctx, sess, tallies, cost)
	defer done()
	seen := map[string]bool{}
	limited := false
	for _, t := range tallies {
		if t.Children != nil {
			out = append(out, t.Children...) // the reader extracted them itself
			continue
		}
		limited = limited || t.Limited
		// With a limit met, or no text left to take, the embedded files
		// are listed and not read.
		children, bad, equations, n, err := media.Embedded(ctx, sess.pkg, &f.opts, t.Rels, seen, !limited && !gofastcore.TextBudgetFrom(ctx).Spent(), len(out))
		past += n
		for _, c := range children {
			if o := c.Source.Origin; o != nil && o.Part == 0 {
				o.Part = int(t.Part) // the part that embeds it
			}
		}
		out = append(out, children...)
		if equations > 0 {
			// Set, not added: the files are handed on again each time
			// they are asked for (Children). No reader counts equations
			// of its own in a part whose files are handed on here.
			unread := make(map[string]int, len(t.Unread)+1)
			maps.Copy(unread, t.Unread)
			unread[warn.UnreadEquation] = equations
			t.Unread = unread
		}
		if len(bad) > 0 {
			t.Damaged = append(t.Damaged[:len(t.Damaged):len(t.Damaged)], bad...)
		}
		over = over || err != nil
		limited = limited || over
	}
	return out, past, over
}

// decodeSaid adds to ws, the warnings of a document, that the limit on
// decoded bytes was reached, if it was while the file was opened, the
// parts of tallies or the embedded files (over) were read, and neither a
// part nor one of ws says so.
func (f *File) decodeSaid(ws []gofastcore.Warning, tallies []*unit.Tally, over bool) []gofastcore.Warning {
	over = over || f.over
	for _, t := range tallies {
		if t.Told {
			return ws
		}
		over = over || t.Over
	}
	if !over || saysDecode(ws) {
		return ws
	}
	return append(ws, gofastcore.Warning{Code: gofastcore.WarnLimitExceeded, Severity: gofastcore.SeverityError,
		Message: gofastcore.DecodeLimitMessage("what had not been read by then is left out")})
}

// objectsPast is the warning that past embedded files were not listed,
// in the words go-fast-msbin and go-fast-rtf say it with.
func objectsPast(past int) gofastcore.Warning {
	return gofastcore.Warning{Code: gofastcore.WarnLimitExceeded, Severity: gofastcore.SeverityError, Message: warn.CapObjects.Message(int64(past))}
}

// Document reads the parts Options.Parts selects and returns the
// document, the same one Extract returns.
func (f *File) Document(ctx context.Context) (*gofastcore.Document, error) {
	ctx, done := f.tree(ctx)
	defer done()
	selected, asked, err := f.selection()
	if err != nil {
		return nil, err
	}
	doc := gofastcore.New(f.source.Format)
	doc.Source, doc.Metadata = f.source, f.meta
	doc.Outline = f.Outline()
	ws := append([]gofastcore.Warning(nil), f.opened...)
	if asked > len(selected) {
		ws = append(ws, f.capped(asked, len(selected)))
	}
	pictures := picture.NewDelivery(ctx, f.opts.Workers)
	defer pictures.Close()
	var tallies []*unit.Tally
	var parts given
	var drawings metafile.Remarks
	hand := func() bool {
		index, res := parts.next()
		drawings.Join(res.Drawings)
		doc.Parts = append(doc.Parts, res.Part)
		res.Tally.Part = int32(res.Part.Number)
		tally, kept := res.Tally, res.Tally
		tallies = append(tallies, &tally)
		f.record(index, &kept, res.Drawings)
		return true
	}
	sess, cost, err := f.pass(ctx, selected, 0, true, pictures, func(index int, res *unit.Result) bool {
		parts.add(index, res, 0)
		return pictures.Part(&res.Part, res.Marks, hand)
	})
	defer f.release(sess)
	if err == nil && !pictures.End() {
		err = ctx.Err()
	}
	if err != nil {
		return nil, err
	}
	var past int
	var over bool
	doc.Children, past, over = f.embedded(ctx, sess, tallies, cost)
	ws = append(ws, summary(sess, tallies, &drawings)...)
	if past > 0 {
		ws = append(ws, objectsPast(past))
	}
	warnAll(doc, oneEach(append(f.decodeSaid(ws, tallies, over), replacedWarnings(opc.TotalOf(&sess.before, &sess.replaced))...)))
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return doc, nil
}

// counted writes n of what noun names in the plural ("parts", "sheets",
// "slides", "pages"): "3 sheets", and "1 sheet" for one.
func counted(n int, noun string) string {
	if n == 1 {
		noun = strings.TrimSuffix(noun, "s")
	}
	return strconv.Itoa(n) + " " + noun
}

// capped is the warning that fewer parts are given than were asked for.
func (f *File) capped(asked, given int) gofastcore.Warning {
	return gofastcore.Warning{Code: gofastcore.WarnLimitExceeded, Severity: gofastcore.SeverityError,
		Message: fmt.Sprintf("%d %s were asked for; the first %d are given", asked, f.noun, given)}
}

// Parts returns an iterator over the parts Options.Parts selects, in
// order. Each part is read when the loop reaches it, a few ahead with
// more than one worker, and is the caller's to keep or let go. The bytes
// of a picture that several parts show (Options.Images) come with the
// first of them.
//
// The iterator yields an error, with an empty part, and stops: when no
// part is selected (gofastcore.ErrNoPartsSelected), when ctx is
// cancelled, or when the file can no longer be read. A part that is
// damaged or cut short by a limit is not an error: it is yielded with a
// warning that says so.
//
// What the parts say about the document as a whole is in Warnings and
// Children once they have been read.
func (f *File) Parts(ctx context.Context) iter.Seq2[gofastcore.Part, error] {
	return func(yield func(gofastcore.Part, error) bool) {
		ctx, done := f.tree(ctx)
		defer done()
		selected, _, err := f.selection()
		if err == nil {
			err = ctx.Err()
		}
		if err != nil {
			yield(gofastcore.Part{}, err)
			return
		}
		workers := f.opts.Workers
		if workers <= 0 {
			workers = runtime.GOMAXPROCS(0)
		}
		pictures := picture.NewDelivery(ctx, workers)
		defer pictures.Close()
		stopped, handed := false, 0
		var parts given
		hand := func() bool {
			index, res := parts.next()
			res.Tally.Part = int32(res.Part.Number)
			tally := res.Tally
			f.record(index, &tally, res.Drawings)
			handed++
			stopped = !yield(res.Part, nil)
			return !stopped
		}
		sess, _, err := f.pass(ctx, selected, 4*workers, false, pictures, func(index int, res *unit.Result) bool {
			parts.add(index, res, f.weight(index))
			more := pictures.Part(&res.Part, res.Marks, hand)
			// For pass these parts are handed on. Where pictures keeps them
			// behind one still being made, they wait to no more than
			// maxHeld, and the reading goes on when they are handed on.
			if parts.weight > maxHeld {
				more = pictures.End()
			}
			return more
		})
		// The parts read before an error are handed on before it.
		whole := pictures.End()
		if stopped && handed < len(selected) {
			// Left early, though all the parts were read while a picture
			// was made: nothing is counted (pass).
			f.mu.Lock()
			f.took, f.cost = 0, 0
			f.mu.Unlock()
		}
		f.release(sess)
		if err == nil && !whole {
			err = ctx.Err()
		}
		if err != nil && !stopped {
			yield(gofastcore.Part{}, err)
		}
	}
}

// Part reads the part with the given number, from 1, whether or not
// Options.Parts selects it.
func (f *File) Part(ctx context.Context, number int) (gofastcore.Part, error) {
	ctx, done := f.tree(ctx)
	defer done()
	if number < 1 || number > f.parts {
		return gofastcore.Part{}, fmt.Errorf("gofastooxml: part %d: the %s has %s, numbered from 1: %w", number, f.kind(), counted(f.parts, f.noun), gofastcore.ErrNoPartsSelected)
	}
	if err := ctx.Err(); err != nil {
		return gofastcore.Part{}, err
	}
	var part gofastcore.Part
	pictures := picture.NewDelivery(ctx, f.opts.Workers)
	defer pictures.Close()
	sess, _, err := f.pass(ctx, []int{number - 1}, 1, false, pictures, func(index int, res *unit.Result) bool {
		return pictures.Part(&res.Part, res.Marks, func() bool {
			part = res.Part
			res.Tally.Part = int32(res.Part.Number)
			tally := res.Tally
			f.record(index, &tally, res.Drawings)
			return true
		})
	})
	f.release(sess)
	if err == nil && !pictures.End() {
		err = ctx.Err()
	}
	if err != nil {
		return gofastcore.Part{}, err
	}
	return part, nil
}

// Rows returns an iterator over the cells of a sheet of a workbook, a
// band of rows at a time. number is the sheet's part number, from 1, and
// band the number of rows that have cells to a band. Each band is
// yielded as a part with the sheet's kind, number and name, holding the
// tables its cells make, with what the file declares about the display
// of cells as in the sheet read whole.
//
// It is for sheets too long to hold: what is held at a time is one band,
// whatever the length of the sheet, and the limits on cells and text do
// not apply. In exchange the sheet's part is read twice; a table that
// runs past the end of a band is cut there, at the band end the caller
// chose, and continues in the next band as a table marked Continued (the
// only pieces of a table there are: the sheet read whole gives each table
// as one block); the tables a sheet declares
// are not looked up, so every table is origin inferred; and comments,
// shapes and pictures are not read (Part reads them). A sheet with no
// cells yields one part with no blocks.
//
// Bands follow the order of the rows in the file, which in a sound
// workbook is the order of the sheet. Rows a file gives out of order are
// put in order within a band and not across bands, and a cell a damaged
// file gives twice, which the sheet read whole has once, is in each band
// it falls in.
//
// With more than one worker (Options.Workers) the sheet is decompressed
// on a goroutine of its own, a few chunks ahead of the reading of its
// rows; the bands are the same as with one.
//
// The limit on decompressed bytes is that of these rows alone. Where Rows
// is called while another pass over the File runs, as within a loop over
// Parts, it opens the file again for that, and reads again what the
// sheets share (the shared strings). The File keeps what was opened for
// the calls after it, so that a loop opens the file once more, and calls
// that run at once one time fewer than there are of them; one in which a
// limit was met is not kept. When no pass runs, the File holds one such
// opening at most besides its own.
//
// The iterator yields an error and stops as Parts does; for a file that
// is not a workbook the error wraps gofastcore.ErrUnsupported.
func (f *File) Rows(ctx context.Context, number, band int) iter.Seq2[gofastcore.Part, error] {
	return func(yield func(gofastcore.Part, error) bool) {
		var sess *session
		var err error
		switch {
		case f.kind() != "workbook":
			err = fmt.Errorf("gofastooxml: a %s has no rows: %w", f.kind(), gofastcore.ErrUnsupported)
		case number < 1 || number > len(f.sheets):
			err = fmt.Errorf("gofastooxml: sheet %d: the workbook has %s, numbered from 1: %w", number, counted(len(f.sheets), "sheets"), gofastcore.ErrNoPartsSelected)
		default:
			if err = ctx.Err(); err == nil {
				sess, _, err = f.acquire(ctx, alone)
			}
		}
		if err != nil {
			yield(gofastcore.Part{}, err)
			return
		}
		defer f.release(sess)
		book := sess.src.(*sml.Book)
		stopped := false
		tally := book.Rows(ctx, number-1, band, func(part gofastcore.Part) bool {
			if ctx.Err() != nil {
				return false
			}
			stopped = !yield(part, nil)
			return !stopped
		})
		if tally.Limited || book.Limited() || f.spent(sess) {
			f.spoil(sess)
		}
		if err := ctx.Err(); err != nil && !stopped {
			yield(gofastcore.Part{}, err)
		}
	}
}

// Warnings returns the warnings about the document as a whole, as in
// gofastcore.Document.Warnings: those known when the file was opened,
// and those that the parts read so far give rise to (content of a kind
// that is not read, damaged supporting parts, references to things
// outside the file). It is complete once every part has been read.
func (f *File) Warnings() []gofastcore.Warning {
	var doc gofastcore.Document
	ws := append([]gofastcore.Warning(nil), f.opened...)
	if selected, asked, err := f.selection(); err == nil && asked > len(selected) {
		ws = append(ws, f.capped(asked, len(selected)))
	}
	sess, _, tallies := f.known()
	f.mu.Lock()
	var drawings metafile.Remarks
	drawings.Join(&f.drawings)
	f.mu.Unlock()
	ws = append(ws, summary(sess, tallies, &drawings)...)
	f.mu.Lock()
	past, over := f.past, f.childOver
	replaced := opc.TotalOf(&f.replaced, &f.sess.before, &f.sess.replaced)
	f.mu.Unlock()
	if past > 0 {
		ws = append(ws, objectsPast(past))
	}
	warnAll(&doc, oneEach(append(f.decodeSaid(ws, tallies, over), replacedWarnings(replaced)...)))
	return doc.Warnings
}

// replacedWarnings are the warnings of n, what scanners read as U+FFFD
// (character references to no character, and bytes that are not UTF-8),
// what their bounds cut, what they read past that breaks a rule of XML,
// kept as written, and the document type declarations with an internal
// subset passed over unread, with what go-fast-core's opc counted in the
// table of content types and the relationships parts (CountReplaced).
func replacedWarnings(n opc.Counts) []gofastcore.Warning {
	var w []gofastcore.Warning
	if n.CharRefs > 0 {
		w = append(w, gofastcore.Warning{Code: gofastcore.WarnTextUnmappedGlyphs, Severity: gofastcore.SeverityWarning, Message: warn.CharRefs(n.CharRefs)})
	}
	if n.InvalidUTF8 > 0 {
		w = append(w, gofastcore.Warning{Code: gofastcore.WarnTextUnmappedGlyphs, Severity: gofastcore.SeverityWarning, Message: warn.InvalidUTF8(n.InvalidUTF8)})
	}
	// What the scanners' own bounds left out: attributes past the most
	// kept of one tag, values cut, elements nested too deep, tags and
	// other constructs longer than the token limit cut.
	if msg := n.Cuts.CutMessage(); msg != "" {
		w = append(w, gofastcore.Warning{Code: gofastcore.WarnLimitExceeded, Severity: gofastcore.SeverityError, Message: msg})
	}
	// What the index of a file that is one XML file read leniently
	// around its parts (Counts.Lenient), then what breaks a rule of XML;
	// one warning, as oneEach would join them.
	var repaired []string
	if n.Lenient > 0 {
		what := "places"
		if n.Lenient == 1 {
			what = "place"
		}
		repaired = append(repaired, fmt.Sprintf("%d %s where the markup around the parts is not well formed read leniently (for example, an end tag that does not match the element open)", n.Lenient, what))
	}
	if msg := xmlscan.InternalSubsetMessage(n.Doctypes); msg != "" {
		repaired = append(repaired, msg)
	}
	if msg := n.Malformed.Message(); msg != "" {
		repaired = append(repaired, msg)
	}
	if len(repaired) > 0 {
		w = append(w, gofastcore.Warning{Code: gofastcore.WarnInputRepaired, Severity: gofastcore.SeverityWarning, Message: strings.Join(repaired, "; ")})
	}
	return w
}

// oneEach gives each shared code once, as core's rule asks of a document's
// warnings, but limit.exceeded, which is given once for each bound
// reached: two warnings of one code (control characters removed in the
// document properties and in the shared strings of a workbook; a package
// repaired in two ways) become one, at the place of the first, with the
// higher severity. Messages that each begin with a number become their
// sum, with each in brackets ("15 (12 in document properties, 3 in
// shared strings)"); others are joined with "; ".
func oneEach(ws []gofastcore.Warning) []gofastcore.Warning {
	seen := map[string][]int{}
	for i, w := range ws {
		if w.Code != gofastcore.WarnLimitExceeded {
			seen[w.Code] = append(seen[w.Code], i)
		}
	}
	out := ws[:0:0]
	for i, w := range ws {
		at := seen[w.Code]
		if len(at) < 2 {
			out = append(out, w)
			continue
		}
		if at[0] != i {
			continue // merged into the first
		}
		sum, numbered := 0, true
		msgs := make([]string, len(at))
		for k, j := range at {
			msgs[k] = ws[j].Message
			n, err := strconv.Atoi(strings.Fields(ws[j].Message + " x")[0])
			numbered = numbered && err == nil
			sum += n
			w.Severity = max(w.Severity, ws[j].Severity)
		}
		if numbered {
			w.Message = strconv.Itoa(sum) + " (" + strings.Join(msgs, ", ") + ")"
		} else {
			w.Message = strings.Join(msgs, "; ")
		}
		out = append(out, w)
	}
	return out
}

// warnAll adds ws to doc through Document.Warn, which bounds how many a
// document keeps.
func warnAll(doc *gofastcore.Document, ws []gofastcore.Warning) {
	for _, w := range ws {
		doc.Warn(w.Severity, w.Code, w.Message)
	}
}

// Children extracts the files embedded in the parts read so far (a
// workbook in a slide, a document in a document) through Options.Child,
// and returns them as in gofastcore.Document.Children. With no
// Options.Child each is listed, not extracted. They have what the parts
// read last left of the text the document may hold (Limits.MaxTextBytes)
// and of the bytes it may decompress (Limits.MaxDecodedBytes), as in
// Document; within a loop over Parts, and after one that was left early,
// they have all of both. What the File still holds of an earlier reading
// (a slide layout, the size of a picture) was not decompressed again, and
// is not counted again.
func (f *File) Children(ctx context.Context) ([]*gofastcore.Document, error) {
	ctx, done := f.tree(ctx)
	defer done()
	// The text the document may hold is the document's and its embedded
	// files' together: what the parts took is gone, as when the document
	// is read whole.
	_, indexes, tallies := f.known()
	f.mu.Lock()
	sess, took, cost := f.sess, f.took, f.cost
	f.join(sess)
	f.mu.Unlock()
	defer f.release(sess)
	text := gofastcore.TextBudgetFrom(ctx)
	for ; took > 0; took -= 1 << 30 {
		text.Take(int(min(took, 1<<30)))
	}
	out, past, over := f.embedded(ctx, sess, tallies, cost)
	// An embedded file that could not be read is a damaged part of the
	// document, which Warnings reports; so is an equation object, as
	// content that is not read.
	f.mu.Lock()
	for i, index := range indexes {
		if t := f.tallies[index]; t != nil && len(tallies[i].Damaged) > len(t.Damaged) {
			t.Damaged = tallies[i].Damaged
		}
		// And an equation object, which Warnings counts as not read.
		if t := f.tallies[index]; t != nil && tallies[i].Unread[warn.UnreadEquation] > 0 {
			t.Unread = tallies[i].Unread
		}
	}
	// And the files past the most a document lists, and those the
	// decompression budget ran out before, which Warnings says.
	f.past, f.childOver = past, over
	f.mu.Unlock()
	return out, ctx.Err()
}

// cleaned raises what cleaning did to text (loss.Cleaned), for a caller
// whose warn is a function of its own.
func cleaned(raise func(gofastcore.Severity, string, string), n clean.Counts, where string) {
	loss.Cleaned(raise, n, where)
}
