// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

// Package sml reads Excel workbooks (SpreadsheetML) into the shared
// document model: one part per sheet, the cells as tables, with what each
// cell displays rather than what it stores.
package sml

import (
	"bytes"
	"context"
	"errors"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/clean"
	"github.com/go-fast-docs/go-fast-core/grid"
	"github.com/go-fast-docs/go-fast-core/loss"
	"github.com/go-fast-docs/go-fast-core/numfmt"
	"github.com/go-fast-docs/go-fast-core/picture"
	"github.com/go-fast-docs/go-fast-core/xmlscan"
	"github.com/go-fast-docs/go-fast-ooxml/internal/media"
	"github.com/go-fast-docs/go-fast-ooxml/internal/ns"
	"github.com/go-fast-docs/go-fast-ooxml/internal/opc"
	"github.com/go-fast-docs/go-fast-ooxml/internal/outside"
	"github.com/go-fast-docs/go-fast-ooxml/internal/stored"
	"github.com/go-fast-docs/go-fast-ooxml/internal/theme"
	"github.com/go-fast-docs/go-fast-ooxml/internal/unit"
	"github.com/go-fast-docs/go-fast-ooxml/internal/warn"
	"github.com/go-fast-docs/go-fast-ooxml/internal/xlsb"
)

// Config holds the limits that are this format's own.
type Config struct {
	// MaxCells bounds the cells kept from a workbook, all sheets
	// together.
	MaxCells int64
}

// cachedNumbers is how many numbers a sheet's reader remembers the
// displayed text of. Most sheets have fewer distinct ones, and more
// entries gave no measurable gain.
const cachedNumbers = 256

// scanOptions give elements nested deeper than the scanner's bound as
// tokens with their names, their end tags counted and not matched to their
// start tags, counted in the warning of what the scanners' bounds cut
// (xmlscan's DeepNames): the reader reads them as any other, and the text
// in them with them.
var scanOptions = &xmlscan.Options{Spaces: ns.Spaces, DeepNames: true}

// workbook is what the sheets of a workbook share. Apart from the
// budgets and the record of pictures, nothing in it changes once the
// sheets are being read.
type workbook struct {
	pkg      *opc.Package
	opts     *gofastcore.Options
	strings  *stringTable
	styles   *styleSheet
	theme    *theme.Scheme
	date1904 bool
	// cellImages are the pictures placed in cells, by the value metadata
	// record a cell names (vm); nil if the workbook has none.
	cellImages map[int32]cellImage
	persons    map[string]string // authors of threaded comments, by id
	formulas   *xlsb.Book        // what the formulas of a binary workbook refer to; nil for XML
	ss         bool              // a SpreadsheetML 2003 workbook (ss2003.go)
	ssStyles   map[string]int    // its styles' numbers, by their IDs

	cells atomic.Int64 // cells that may still be kept

	mu      sync.Mutex
	images  map[string]*media.Picture
	objects media.Objects
	marks   picture.Marks // the pictures that are cropped
}

// sheetRef is a sheet as the workbook lists it.
type sheetRef struct {
	name   string
	hidden bool
	target string // its part; empty if the workbook does not say
	kind   string // the ending of its relationship type
	// cleaned is what cleaning counted in its name, counted with the part
	// that has the name (unit.SheetCleaned).
	cleaned clean.Counts
}

// maxSheets bounds the sheets of a workbook that are listed at all.
const maxSheets = warn.MaxSheets

// Book is a workbook opened for reading a sheet at a time. What the sheets
// share (the list of them, the styles, the shared strings, the theme) is
// read when it is opened.
type Book struct {
	wb   *workbook
	refs []sheetRef
	cfg  Config

	after   int64    // the decompression budget once the shared parts were read
	budget  bool     // it ran out while they were read
	damaged []string // shared parts that could not be read to their end

	// What stopped a shared part read while the sheets are (the tables
	// of a binary workbook, read when a formula first names one) being
	// read to its end: noted apart, as sheets may be read at once.
	lateMu      sync.Mutex
	lateDamaged []string
	lateBudget  bool
	external    int        // links to other workbooks and files
	stringsFull bool       // the shared strings were cut off at their limit
	unreadNames int        // formulas a binary workbook keeps outside its sheets (defined names, calculated fields) not read back
	linkParts   []linkPart // the parts of a binary workbook's links to other files

	// What the workbook stores and shows on no sheet (stored.go).
	names       []definedName
	localNames  []localName
	macroSheets bool
	caches      []pivotCache
	calculated  []calcField
	extra       stored.Source // the VBA project and custom XML data
	raw         []byte

	// What the fixed bounds left out: of the stored part, and of the
	// workbook as a whole (sheets not listed, what formulas take from
	// other workbooks).
	lost, docLost loss.Lost
}

// note records a failure to read a part the sheets share, while the
// workbook is opened.
func (b *Book) note(name string, err error) {
	switch {
	case err == nil:
	case errors.Is(err, opc.ErrBudget):
		b.budget = true
	default:
		b.damaged = append(b.damaged, name)
	}
}

// noteLate is note for a shared part read while the sheets are: it may be
// called from several goroutines at once.
func (b *Book) noteLate(name string, err error) {
	if err == nil {
		return
	}
	b.lateMu.Lock()
	defer b.lateMu.Unlock()
	if errors.Is(err, opc.ErrBudget) {
		b.lateBudget = true
	} else {
		b.lateDamaged = append(b.lateDamaged, name)
	}
}

// SheetInfo is a sheet as the workbook lists it.
type SheetInfo struct {
	Name   string
	Hidden bool
}

// Open reads what the sheets of the workbook in main share. It does not
// fail: what could not be read is reported by Summary, and a workbook
// that lists no sheets has one part that says so.
func Open(pkg *opc.Package, main string, opts *gofastcore.Options, cfg Config) *Book {
	wb := &workbook{pkg: pkg, opts: opts, images: map[string]*media.Picture{}}
	b := &Book{wb: wb, cfg: cfg}
	note := b.note
	load := func(name string, read func(*xmlscan.Scanner)) {
		if b.budget || !pkg.Has(name) {
			return
		}
		var s xmlscan.Scanner
		c, err := pkg.Scan(name, &s, scanOptions)
		if err != nil {
			note(name, err)
			return
		}
		read(&s)
		for pkg.Again(c) {
			read(&s)
		}
		c.Close()
		note(name, s.Err())
	}
	// loadBin reads a part of a binary workbook, as load an XML one.
	loadBin := func(name string, read func(*xlsb.Reader)) {
		if b.budget || !pkg.Has(name) {
			return
		}
		note(name, records(pkg, name, read))
	}

	rels, err := pkg.Rels(main)
	note(opc.RelsName(main), err)
	byID := make(map[string]opc.Rel, len(rels))
	for _, rel := range rels {
		byID[rel.ID] = rel
	}
	b.extra = stored.Find(pkg, rels)
	if binary(pkg, main) {
		var names []binName
		loadBin(main, func(r *xlsb.Reader) { names = b.readBinaryBook(r, byID) })
		// What formulas take from other workbooks, before the names'
		// formulas are read.
		for _, l := range b.linkParts {
			loadBin(l.target, func(r *xlsb.Reader) { readLink(r, &wb.formulas.Links[l.index], &b.docLost) })
		}
		b.binaryNames(names, main)
	} else {
		b.readBook(main, byID, load)
	}
	// A name local to a sheet has the sheet's name in front.
	for _, l := range b.localNames {
		if l.sheet >= 0 && l.sheet < len(b.refs) {
			n := &b.names[l.index]
			n.name = b.refs[l.sheet].name + "!" + n.name
		}
	}

	// Pivot caches whose source is not in the workbook hold data that is
	// shown nowhere: the stored part reads it.
	if len(b.caches) > 0 && !b.budget {
		b.judgeCaches(rels)
	}

	// What the sheets share. If no sheet is asked for there is nothing to
	// read it for.
	wanted := false
	for i := range b.refs {
		wanted = wanted || opts.Parts.Contains(i+1)
	}
	for _, rel := range rels {
		switch {
		case ns.IsRel(rel.Type, ns.RelExternalLink) || outside.Counts(rel):
			b.external++
		case rel.External || !wanted:
		case ns.IsRel(rel.Type, ns.RelTheme):
			load(rel.Target, func(s *xmlscan.Scanner) { wb.theme = theme.Read(s) })
		case ns.IsRel(rel.Type, ns.RelPerson):
			load(rel.Target, func(s *xmlscan.Scanner) { wb.persons = readPersons(s, &b.docLost) })
		}
	}
	if wanted {
		wb.loadCellImages(rels, load, note)
	}
	// The styles first: whether the workbook has a symbol font decides
	// whether the fonts of its strings' runs are kept, and a binary
	// workbook's runs name its fonts by number.
	for _, rel := range rels {
		if rel.External || !wanted || !ns.IsRel(rel.Type, ns.RelStyles) {
			continue
		}
		if binary(pkg, rel.Target) {
			loadBin(rel.Target, func(r *xlsb.Reader) { wb.styles = readBinaryStyles(r, &b.docLost, wb.opts.Rounded) })
		} else {
			load(rel.Target, func(s *xmlscan.Scanner) { wb.styles = readStyles(s, &b.docLost, wb.opts.Rounded) })
		}
	}
	for _, rel := range rels {
		if rel.External || !wanted {
			continue
		}
		bin := binary(pkg, rel.Target)
		switch {
		case ns.IsRel(rel.Type, ns.RelSharedStrings):
			var full bool
			if bin {
				loadBin(rel.Target, func(r *xlsb.Reader) { wb.strings, full = readBinaryStrings(r, wb.styles) })
			} else {
				load(rel.Target, func(s *xmlscan.Scanner) { wb.strings, full = readStrings(s, wb.styles.hasSymbolFont()) })
			}
			b.stringsFull = b.stringsFull || full
		}
	}
	b.after = pkg.Budget()
	b.Begin()
	return b
}

// readBook reads the workbook part of an XML workbook: the dates' epoch,
// the sheets, the defined names and the pivot caches.
func (b *Book) readBook(main string, byID map[string]opc.Rel, load func(string, func(*xmlscan.Scanner))) {
	wb := b.wb
	load(main, func(s *xmlscan.Scanner) {
		for s.Next() != xmlscan.EOF {
			if s.Kind() != xmlscan.Start || s.Space() != ns.Sheet {
				continue
			}
			switch {
			case s.Depth() == 2 && s.Is(ns.Sheet, "workbookPr"):
				if v, ok := s.Attr(xmlscan.NoSpace, "date1904"); ok {
					wb.date1904 = isTrue(v)
				}
			case s.Depth() == 3 && s.Is(ns.Sheet, "sheet") && len(b.refs) >= maxSheets:
				b.docLost.Add(warn.CapSheets, 1)
			case s.Depth() == 3 && s.Is(ns.Sheet, "sheet"):
				var ref sheetRef
				if v, ok := s.Attr(xmlscan.NoSpace, "name"); ok {
					// A sheet's name is an ST_Xstring, as a cell's text is.
					if bytes.Contains(v, []byte("_x")) {
						v = unescape(nil, v)
					}
					ref.name, ref.cleaned = clean.StringCounts(v, clean.Prose)
				}
				if v, ok := s.Attr(xmlscan.NoSpace, "state"); ok {
					ref.hidden = string(v) == "hidden" || string(v) == "veryHidden"
				}
				if id, ok := s.Attr(ns.Rel, "id"); ok {
					if rel, found := byID[string(id)]; found && !rel.External {
						ref.target = rel.Target
						if i := strings.LastIndexByte(rel.Type, '/'); i >= 0 {
							ref.kind = rel.Type[i+1:]
						}
					}
				}
				b.refs = append(b.refs, ref)
				b.macroSheets = b.macroSheets || ref.kind == ns.RelMacrosheet || ref.kind == ns.RelIntlMacrosheet
			case s.Depth() == 2 && s.Is(ns.Sheet, "definedNames"):
				b.readNames(s, main)
			case s.Depth() == 2 && s.Is(ns.Sheet, "pivotCaches"):
				b.readCaches(s, byID)
			}
		}
	})
}

// Len returns the number of parts: one for each sheet, and one for a
// workbook that lists none; then the stored part, if there is one.
func (b *Book) Len() int {
	if i := b.storedIndex(); i >= 0 {
		return i + 1
	}
	return max(len(b.refs), 1)
}

// Stored returns the index of the stored part, or -1 if there is none.
func (b *Book) Stored() int { return b.storedIndex() }

// Weight returns what the sheet with the given index weighs where parts
// wait to be handed on: the bytes of its XML.
func (b *Book) Weight(index int) int64 {
	if index < 0 || index >= len(b.refs) {
		return 0
	}
	return b.wb.pkg.Size(b.refs[index].target)
}

// Noun names the parts of a workbook.
func (b *Book) Noun() string { return "sheets" }

// Begin starts a pass over the workbook: the limits count from here.
func (b *Book) Begin() {
	b.wb.pkg.Restore(b.after)
	b.wb.cells.Store(b.cfg.MaxCells)
}

// Limited reports whether the decompression budget ran out while the
// shared parts were read.
func (b *Book) Limited() bool { return b.budget }

// Sheets lists the sheets in the order of the workbook.
func (b *Book) Sheets() []SheetInfo {
	out := make([]SheetInfo, len(b.refs))
	for i, ref := range b.refs {
		out[i] = SheetInfo{Name: ref.name, Hidden: ref.hidden}
	}
	return out
}

// Read reads the sheet with the given index into a part.
func (b *Book) Read(ctx context.Context, index int) *unit.Result {
	if index == b.storedIndex() {
		return b.readStored(ctx)
	}
	if len(b.refs) == 0 {
		// A workbook with no sheets, or whose list of them could not be
		// read. A document has at least one part, and this one says why
		// it is empty.
		res := &unit.Result{Part: gofastcore.Part{Kind: gofastcore.PartSheet, Number: 1}}
		if b.budget {
			res.Part.Warn(gofastcore.SeverityError, gofastcore.WarnPartFailed, "nothing was read before the limit")
		} else {
			res.Part.Warn(gofastcore.SeverityError, gofastcore.WarnPartFailed, "the workbook lists no sheets")
		}
		res.Part.Finish()
		return res
	}
	return b.wb.sheet(ctx, index, b.refs[index], b.budget).result()
}

// result is what reading the sheet gave.
func (sh *sheet) result() *unit.Result {
	return &unit.Result{Part: sh.part, Marks: &sh.wb.marks, Drawings: unit.Drawn(&sh.drawn), Tally: unit.Tally{
		Linked: sh.linked,
		Unread: sh.unread, Damaged: sh.damaged, Macros: sh.macros, Rels: append(sh.list[:len(sh.list):len(sh.list)], sh.charts...),
		// The places of the sheet's part (an object linked to a file),
		// and each of its relationships that counts and that nothing
		// read names, once; and those of its drawings.
		External: int32(sh.external + sh.places.Total(sh.rels)),
		Actions:  int32(sh.actions),
		Limited:  sh.budget || sh.capped || sh.g.Cut != "" && sh.g.Cut != "cancelled",
		Unknown:  sh.unknown,
		Sheet:    sh.sheetCleaned(),
	}}
}

// Summary turns what was found while the sheets were read into warnings
// about the workbook.
func (b *Book) Summary(tallies []*unit.Tally) []gofastcore.Warning {
	var out []gofastcore.Warning
	add := func(severity gofastcore.Severity, code, message string) {
		out = append(out, gofastcore.Warning{Code: code, Severity: severity, Message: message})
	}
	if b.stringsFull {
		add(gofastcore.SeverityError, gofastcore.WarnLimitExceeded, "the shared strings are cut off at 4 GiB; cells that use later ones are empty")
	}
	// What cleaning counted in the names of the sheets read, with the
	// other names and values, and in the shared strings the sheets give.
	var lost loss.Lost
	lost.Merge(&b.docLost)
	for _, t := range tallies {
		if t.Sheet != nil {
			lost.Cleaned(t.Sheet.Name)
		}
	}
	out = append(out, lost.Warnings()...)
	out = append(out, warn.Package(b.wb.pkg)...)
	unread := map[string]int{}
	if b.unreadNames > 0 {
		unread[unreadFormula] += b.unreadNames
	}
	damaged := append([]string(nil), b.damaged...)
	b.lateMu.Lock()
	damaged = append(damaged, b.lateDamaged...)
	lateBudget := b.lateBudget
	b.lateMu.Unlock()
	if lateBudget {
		add(gofastcore.SeverityError, gofastcore.WarnLimitExceeded, gofastcore.DecodeLimitMessage("the tables the sheets declare are not all read"))
	}
	macros, actions := 0, 0
	external := b.external
	for _, t := range tallies {
		actions += int(t.Actions)
		for kind, n := range t.Unread {
			unread[kind] += n
		}
		damaged = append(damaged, t.Damaged...)
		if t.Macros {
			macros++
		}
		external += int(t.External)
	}
	if w, ok := warn.Active(b.wb.pkg.HasContentType(warn.VBAContentType), append(warn.Actions(actions, unread[warn.UnreadActions]), warn.ActiveCount{Kind: warn.ActiveMacroSheet, N: macros},
		warn.ActiveCount{Kind: warn.ActiveScriptLink, N: b.wb.pkg.ScriptLinks()}, warn.ActiveCount{Kind: warn.ActiveXControl, N: b.wb.pkg.Controls()})...); ok {
		out = append(out, w)
	}
	if external > 0 {
		add(gofastcore.SeverityWarning, gofastcore.WarnInputExternalReference,
			gofastcore.ExternalReferenceMessage(external, ""))
	}
	if msg := warn.Unread(unread); msg != "" {
		add(gofastcore.SeverityWarning, gofastcore.WarnInputUnreadContent, msg)
	}
	sort.Strings(damaged)
	var names loss.Names
	for _, name := range damaged {
		names.AddOnce(clean.Label(b.wb.pkg.Written(name)))
	}
	if msg := names.Message(warn.DamagedOne, warn.DamagedMany); msg != "" {
		add(gofastcore.SeverityWarning, gofastcore.WarnInputStreamDamaged, msg)
	}
	loss.Cleaned(add, b.wb.strings.given(tallies), "the shared strings")
	if w, ok := unit.UnknownSchemes(tallies); ok {
		out = append(out, w)
	}
	return out
}

// sheet reads one sheet into a part.
func (wb *workbook) sheet(ctx context.Context, index int, ref sheetRef, budget bool) *sheet {
	sh, readable := wb.start(ctx, index, ref, budget)
	sawImage := false
	switch {
	case readable:
		sawImage = sh.content()
	case sh.chartSheet:
		sawImage = sh.chartContent()
	}
	sh.limits()
	sh.finish(sawImage)
	return sh
}

// start sets up the reading of a sheet: its part, and its relationships.
// readable is false for a sheet with no cells to read: one that is
// missing, a chart, a dialog, or one the limit was reached before.
func (wb *workbook) start(ctx context.Context, index int, ref sheetRef, budget bool) (sh *sheet, readable bool) {
	sh = &sheet{wb: wb, ctx: ctx, name: ref.target, nameCleaned: ref.cleaned, budget: budget, unread: map[string]int{}}
	sh.numbers = numfmt.NewCache(cachedNumbers)
	sh.bin = ref.target != "" && binary(wb.pkg, ref.target)
	sh.g.Room = gofastcore.TextBudgetFrom(ctx)
	sh.shapes.Budget, sh.shapes.Cost = sh.g.Room, gofastcore.BlockCost
	part := &sh.part
	part.Kind, part.Number, part.Name = gofastcore.PartSheet, index+1, ref.name
	if ref.hidden {
		part.Display = gofastcore.DisplayHidden
	}
	switch {
	case ref.target == "" || !wb.pkg.Has(ref.target):
		part.Warn(gofastcore.SeverityError, gofastcore.WarnPartFailed, "the workbook lists the sheet but does not contain it")
	case sh.budget:
		part.Warn(gofastcore.SeverityError, gofastcore.WarnPartFailed, "nothing was read before the limit")
	default:
		rels, err := wb.pkg.Rels(ref.target)
		sh.noteErr(opc.RelsName(ref.target), err)
		sh.list = rels
		sh.rels = make(map[string]opc.Rel, len(rels))
		for _, rel := range rels {
			sh.rels[rel.ID] = rel
		}
		switch ref.kind {
		case ns.RelChartsheet:
			// A sheet that is a chart: what is on it is read from its
			// drawing.
			sh.chartSheet = true
		case ns.RelMacrosheet, ns.RelIntlMacrosheet:
			// A sheet of macros in the language Excel had before VBA. It
			// is a sheet of cells like any other: what the cells show is
			// read, and the macros in their formulas are not.
			sh.macros = true
			return sh, true
		case ns.RelDialogsheet:
			sh.unread[warn.UnreadDialogSheet]++
		default:
			return sh, true
		}
	}
	return sh, false
}

// limits says on the part which limits cut the sheet short, if any did.
func (sh *sheet) limits() {
	if sh.budget {
		sh.part.Warn(gofastcore.SeverityError, gofastcore.WarnLimitExceeded, gofastcore.DecodeLimitMessage("the sheet is cut off there"))
	}
	if sh.g.Cut != "" && sh.g.Cut != "cancelled" && sh.g.Cut != "stopped" {
		tail := "the sheet is cut off there"
		if sh.g.Cut == gofastcore.TextLimitMessage("") {
			tail = sh.tableCuts.Message(tail)
		}
		sh.part.Warn(gofastcore.SeverityError, gofastcore.WarnLimitExceeded, sh.g.Cut+"; "+tail)
	}
	// What cleaning counted in names and values is said with the text's.
	sh.cleaned.Add(sh.lost.TakeCleaned())
	if sh.lost.Say(&sh.part) {
		sh.capped = true
	}
}

// finish completes the part: what it lacks, and what was found while its
// cells were read.
func (sh *sheet) finish(sawImage bool) {
	hasText, hasImage := sh.hasText(sh.part.Blocks)
	sh.close(hasText, hasImage || sawImage)
}

// hasText reports whether blocks, the blocks of the sheet or of a band
// of its rows, hold text, and whether they hold a picture. The tables of
// cells that show nothing (Options.Cells; sh.nothing of them, all among
// blocks) are not text: the sheet has text with Options.Cells where it
// has text without.
func (sh *sheet) hasText(blocks []gofastcore.Block) (text, image bool) {
	n := 0
	for i := range blocks {
		// A picture's alternative text kept with ImagesNone stands for
		// the picture, which was seen: it is not text of the part.
		if b := &blocks[i]; b.Kind == gofastcore.KindImage {
			image = true
		} else if !media.OfPicture(b) {
			n++
		}
	}
	return n > sh.nothing, image
}

// close completes the part of a sheet that has text or not, and a
// picture or not.
func (sh *sheet) close(hasText, hasImage bool) {
	part := &sh.part
	if !hasText && !part.Has(gofastcore.WarnPartFailed) {
		if hasImage {
			part.Warn(gofastcore.SeverityWarning, gofastcore.WarnPartImageOnly, "")
		} else {
			part.Warn(gofastcore.SeverityInfo, gofastcore.WarnPartNoText, "")
		}
	}
	if sh.noValue > 0 {
		part.Warn(gofastcore.SeverityInfo, gofastcore.WarnTableFormulaNoValue, strconv.Itoa(sh.noValue)+" formulas are stored without a result; their cells are empty")
	}
	if sh.g.Split > 0 {
		part.Warn(gofastcore.SeverityInfo, gofastcore.WarnTableRegionSplit, strconv.Itoa(sh.g.Split)+" areas too thinly filled to be tables were written a row at a time")
	}
	loss.Cleaned(part.Warn, sh.cleaned, "")
	if sh.unmapped > 0 {
		part.Warn(gofastcore.SeverityWarning, gofastcore.WarnTextUnmappedGlyphs, loss.Unmapped(sh.unmapped))
	}
	part.Finish()
}

// content reads a worksheet and everything that hangs on it into the
// part's blocks. It reports whether the sheet has pictures that were not
// asked for.
func (sh *sheet) content() (sawImage bool) {
	opened, err := sh.readOwn(false)
	sh.failed(err)
	sh.s.Release()   // its window is no longer needed
	sh.numbers = nil // nor is what the formats made of its numbers
	if !opened {
		return false
	}

	declared := sh.declared()
	blocks := sh.tablesOf(declared)
	tables := len(blocks)
	blocks = append(blocks, sh.comments()...)
	blocks = append(blocks, sh.choices()...)
	// The notes follow the tables of the cells that show something, as
	// without Options.Cells: a table of cells that show nothing is added
	// at its place and moves nothing else.
	grid.Follow(blocks[:sh.g.Shown], blocks[tables:])
	for _, target := range sh.drawings {
		var saw bool
		blocks, saw = sh.drawing(target, blocks)
		sawImage = sawImage || saw
	}
	if sh.legacy != "" {
		var saw bool
		blocks, saw = sh.vmlDrawing(sh.legacy, blocks)
		sawImage = sawImage || saw
	}
	blocks = append(blocks, sh.controlBlocks()...)
	pics, saw := sh.cellPictureBlocks()
	blocks = append(blocks, pics...)
	sawImage = sawImage || saw
	// The page headers before the cells, the footers after them.
	headers := sh.pageBlocks(gofastcore.KindHeader)
	sh.part.Blocks = append(headers, sh.arrange(blocks)...)
	sh.part.Blocks = append(sh.part.Blocks, sh.pageBlocks(gofastcore.KindFooter)...)
	// The tables hold the text now; the list of cells is not needed while
	// the other sheets are read.
	sh.g.Cells, sh.raw, sh.out = nil, nil, nil
	return sawImage
}

// chartContent reads a chart sheet: the drawing it holds, which has the
// chart, and anything drawn beside it.
func (sh *sheet) chartContent() (sawImage bool) {
	var blocks []grid.Placed
	for _, rel := range sh.list {
		if rel.External || !ns.IsRel(rel.Type, ns.RelDrawing) {
			continue
		}
		if len(blocks) > warn.MaxDrawings {
			sh.lost.Add(warn.CapDrawings, 1)
			continue
		}
		var saw bool
		first := len(blocks)
		blocks, saw = sh.drawing(rel.Target, blocks)
		sawImage = sawImage || saw
		// A chart sheet has no cells: its blocks have no place on one.
		// Their place is the drawing part of the sheet, which holds the
		// chart's frame and what is drawn beside it.
		for i := first; i < len(blocks); i++ {
			l := &blocks[i].Block.Loc
			if l.Range = ""; l.Path == "" && l.Length == 0 {
				l.Path = sh.wb.pkg.PartPath(rel.Target).Path
			}
		}
	}
	sh.part.Blocks = sh.arrange(blocks)
	return sawImage
}

// tablesOf turns the cells read so far into tables.
func (sh *sheet) tablesOf(declared []grid.Declared) []grid.Placed {
	sh.g.Order()
	sh.sortDetails()
	sh.blanksApart()
	sh.g.Given = sh.giveRead
	// Most sheets have no cell with an entry of its own.
	sh.g.Details = nil
	if len(sh.details) > 0 || sh.linkAt != nil || sh.links != nil {
		sh.g.Details = sh
	}
	tables := sh.g.Regions(declared)
	sh.nothing = len(tables) - sh.g.Shown
	if sh.g.TextStop {
		// The reading of the rows stopped at the text limit: what the
		// tables left of it, less than the next row takes, is for no
		// block after them, of this sheet or a later one.
		sh.g.Room.Exhaust()
	}
	return tables
}

// arrange puts blocks in the order of the cells they sit at; where two
// sit at one cell, tables first, then notes, then what floats over the
// sheet. A note on a cell of a table sits at the table's first cell
// (grid.Follow).
func (sh *sheet) arrange(blocks []grid.Placed) []gofastcore.Block {
	out := grid.Arrange(nil, blocks)
	for i := range blocks {
		// The tables the text limit fell in, in the order of their
		// blocks.
		if n := blocks[i].Cut; n > 0 {
			sh.tableCuts.Cut(n)
		}
		if n := blocks[i].Open; n > 0 {
			sh.tableCuts.Open(n)
		}
	}
	return out
}

// failed records why reading the sheet's own part stopped, if it did.
func (sh *sheet) failed(err error) {
	switch {
	case err == nil:
	case errors.Is(err, opc.ErrBudget):
		sh.budget = true
	case errors.Is(err, xmlscan.ErrDepth):
		sh.part.Warn(gofastcore.SeverityError, gofastcore.WarnLimitExceeded, "the sheet is cut off: "+clean.Label(err.Error()))
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
	default:
		sh.part.Warn(gofastcore.SeverityError, gofastcore.WarnPartFailed, "the sheet is cut off: "+clean.Label(err.Error()))
	}
}

// noteErr records a failure to read a part that supports the sheet.
func (sh *sheet) noteErr(name string, err error) {
	switch {
	case err == nil:
	case errors.Is(err, opc.ErrBudget):
		sh.budget = true
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
	case errors.Is(err, warn.ErrText):
		// The text of a shape went over what the document may hold.
		if sh.g.Cut == "" {
			sh.g.Cut = gofastcore.TextLimitMessage("")
		}
	default:
		sh.damaged = append(sh.damaged, name)
	}
}

// load reads a part that supports the sheet.
func (sh *sheet) load(name string, read func(*xmlscan.Scanner)) {
	if sh.budget || !sh.wb.pkg.Has(name) {
		return
	}
	var s xmlscan.Scanner
	c, err := sh.wb.pkg.Scan(name, &s, scanOptions)
	if err != nil {
		sh.noteErr(name, err)
		return
	}
	read(&s)
	for sh.wb.pkg.Again(c) {
		read(&s)
	}
	c.Close()
	sh.noteErr(name, s.Err())
}

// image describes the picture in the named part (media.Picture). Its bytes,
// if asked for, are read once; which of the blocks that show it carries
// them is settled when the sheets are put together.
//
// The error is opc.ErrBudget if the picture could not be read within the
// decompression budget.
func (wb *workbook) image(ctx context.Context, name string) (*media.Picture, error) {
	wb.mu.Lock()
	defer wb.mu.Unlock()
	img, ok := wb.images[name]
	var err error
	if !ok {
		img, err = media.Image(ctx, wb.pkg, name, wb.opts.Images)
		if err == nil {
			wb.images[name] = img // one that was cut short is read again
		}
	}
	return img, err
}
