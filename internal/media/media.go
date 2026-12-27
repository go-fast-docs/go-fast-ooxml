// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

// Package media reads what a document carries besides its text: pictures
// and embedded files. Word, Excel, PowerPoint and Visio packages hold both
// the same way.
package media

import (
	"bytes"
	"context"
	"errors"
	"image"
	_ "image/gif" // sizes of pictures are read from their headers
	_ "image/jpeg"
	_ "image/png"
	"io"
	"path"
	"slices"
	"strings"
	"sync"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/cfb"
	"github.com/go-fast-docs/go-fast-core/clean"
	"github.com/go-fast-docs/go-fast-core/metafile"
	"github.com/go-fast-docs/go-fast-core/oleobject"
	"github.com/go-fast-docs/go-fast-core/picture"
	"github.com/go-fast-docs/go-fast-ooxml/internal/ns"
	"github.com/go-fast-docs/go-fast-ooxml/internal/opc"
	"github.com/go-fast-docs/go-fast-ooxml/internal/warn"
)

// Picture is a picture as a package stores it. Format is the format its
// header is in, as go-fast-core's picture.Format has it ("png", "jpeg"),
// "" where the standard library can read none. Info is what a drawing of
// Windows (WMF, EMF) holds, nil for any other file.
type Picture struct {
	gofastcore.Image
	Format string
	Info   *metafile.Info
}

// IsDrawing reports whether a part is a drawing of Windows (WMF or EMF)
// by its name or its content type, which do not differ from what it is in
// any of the files looked at. A compressed one (WMZ, EMZ) is none.
func IsDrawing(pkg *opc.Package, name string) bool {
	switch strings.ToLower(path.Ext(name)) {
	case ".wmf", ".emf":
		return true
	}
	mime := strings.ToLower(pkg.ContentType(name))
	return strings.HasPrefix(mime, "image/") && (strings.HasSuffix(mime, "wmf") || strings.HasSuffix(mime, "emf"))
}

// Place makes b, a block that shows the picture, describe it as the
// document shows it, and returns the note with the text it draws, which
// follows b, and whether there is one: go-fast-core's metafile.Info.Place.
// b has no image with ImagesNone.
func (p *Picture) Place(marks *picture.Marks, b *gofastcore.Block, c picture.Cut, t picture.Turn) (note gofastcore.Block, ok bool) {
	if p.Info != nil {
		return p.Info.Place(marks, b, p.ID, c, t)
	}
	if b.Image != nil {
		marks.Place(b.Image, p.Format, c, t)
	}
	return note, false
}

// Image describes the picture in the named part: its name in the archive,
// its type, its size in pixels where the format is one the standard
// library can read a header of, and with ImagesData its bytes as stored.
// A drawing of Windows is read whole whatever mode is, for the text in it,
// which is held against the text budget that ctx carries (metafile.Read).
// The error is opc.ErrBudget if the decompression budget ran out, that of ctx
// if it is done, and nil otherwise: a picture that cannot be read is still
// named. What comes with an error is not all there is, and is not kept.
func Image(ctx context.Context, pkg *opc.Package, name string, mode gofastcore.ImageMode) (*Picture, error) {
	img := &Picture{Image: gofastcore.Image{ID: pkg.Label(pkg.Written(name)), MIME: pkg.Label(pkg.ContentType(name))}}
	if !pkg.Has(name) {
		return img, nil
	}
	rc, err := pkg.Open(name)
	if err != nil {
		return img, nil
	}
	defer rc.Close()
	if drawing := IsDrawing(pkg, name); drawing || mode == gofastcore.ImagesData {
		buf := memory.Get().(*bytes.Buffer)
		defer func() {
			if buf.Cap() <= maxKept {
				buf.Reset()
				memory.Put(buf)
			}
		}()
		size, from := max(pkg.Size(name), 0), &stopping{ctx, rc}
		buf.Grow(int(min(size, maxKept/2)) + bytes.MinRead)
		var err error
		if size > maxKept/2 {
			// The size is what the archive says. Once this much of it is
			// there, the room for the rest is made at once, and not twice
			// as much each time, which copies all of it each time.
			if _, err = io.CopyN(buf, from, maxKept/2); err == nil {
				buf.Grow(int(min(size, maxGrown)-maxKept/2) + bytes.MinRead)
			}
		}
		if err == nil {
			_, err = buf.ReadFrom(from)
		} else if err == io.EOF {
			err = nil // shorter than the archive says
		}
		if ended := ctx.Err(); ended != nil {
			return img, ended
		}
		if err != nil {
			return img, budget(err)
		}
		data := buf.Bytes()
		if drawing {
			if img.Info, err = metafile.Read(ctx, data); err != nil && ctx.Err() != nil {
				return img, ctx.Err()
			}
		}
		if mode == gofastcore.ImagesData {
			img.Data = bytes.Clone(data)
		}
		if cfg, format, err := image.DecodeConfig(bytes.NewReader(data)); err == nil {
			img.Width, img.Height, img.Format = cfg.Width, cfg.Height, picture.Format(format, cfg)
		}
		return img, nil
	}
	// Only the header is needed for the size.
	cfg, format, err := image.DecodeConfig(io.LimitReader(rc, 1<<20))
	if err == nil {
		img.Width, img.Height, img.Format = cfg.Width, cfg.Height, picture.Format(format, cfg)
		return img, nil
	}
	if pkg.Spent() {
		// The decoders give an error of their own for a header cut short.
		return img, opc.ErrBudget
	}
	return img, nil
}

// memory is what pictures are decompressed into, used again by the next.
// No more than maxKept bytes of one are kept for it.
var memory = sync.Pool{New: func() any { return new(bytes.Buffer) }}

const maxKept = 4 << 20

// maxGrown bounds the room made for one picture because of the size the
// archive gives for it. A larger one is read as well, its room made as it
// comes.
const maxGrown = 64 << 20

// stopping is r until ctx is done.
type stopping struct {
	ctx context.Context
	r   io.Reader
}

func (s *stopping) Read(b []byte) (int, error) {
	if err := s.ctx.Err(); err != nil {
		return 0, err
	}
	return s.r.Read(b)
}

func budget(err error) error {
	if errors.Is(err, opc.ErrBudget) {
		return opc.ErrBudget
	}
	return nil
}

// listed is an embedded file that is named and not read, because a limit
// was reached before it. The child extractor is not called for it: there
// is nothing to give it.
func listed(name, mime string, size int64) *gofastcore.Document {
	doc := gofastcore.New("")
	doc.Source.Name, doc.Source.MIME, doc.Source.Size = name, mime, size
	doc.Warn(gofastcore.SeverityWarning, gofastcore.WarnChildNotExtracted, "a limit was reached before this file could be read")
	return doc
}

// Embedded hands the files a part embeds (another document, an OLE
// object) to the caller's child extractor and returns the results. seen
// records the parts already handed over, so that a file embedded from two
// places is given once. With no child extractor, or with read false, each
// is listed without being read. An OLE object (an oleObject*.bin part, a
// compound file) is unwrapped by go-fast-core's oleobject: the file it
// holds is handed on, with its own name and media type; an equation
// (Equation Editor, MathType) is not a file, and is counted in equations
// (input.unread_content). An ActiveX control (a relationship to its part
// in an activeX folder) is handed on as the binary of its state that its
// part names, as an OLE object is, as go-fast-rtf hands on the object of
// \objocx. The error is opc.ErrBudget if the budget ran out while
// reading one.
//
// A document lists no more than warn.MaxObjects embedded files, over all
// its parts: have is how many it has already, and past counts the files
// left out for it, which are neither listed nor read (warn.CapObjects).
func Embedded(ctx context.Context, pkg *opc.Package, opts *gofastcore.Options, rels []opc.Rel, seen map[string]bool, read bool, have int) (out []*gofastcore.Document, damaged []string, equations, past int, err error) {
	var failure error
	rels, budgetErr := controls(pkg, rels, &damaged)
	if budgetErr {
		failure = opc.ErrBudget
	}
	for _, rel := range rels {
		// Each document handed on stands in the package as its member
		// (Source.Origin; the caller gives the part that embeds it).
		add := func(d *gofastcore.Document) {
			if path := gofastcore.PathEscape(pkg.Written(rel.Target)); d != nil && d.Source.Origin == nil && gofastcore.PathOK(path) {
				d.Source.Origin = &gofastcore.ChildPlace{Loc: gofastcore.Location{Path: path}} // as the file names it, a control character escaped
			}
			out = append(out, d)
		}
		if rel.External || !ns.IsRel(rel.Type, ns.RelOLEObject, ns.RelPackage, ns.RelAltChunk, ns.RelActiveXBinary) {
			continue
		}
		if seen[rel.Target] || !pkg.Has(rel.Target) {
			continue
		}
		seen[rel.Target] = true
		if have+len(out) >= warn.MaxObjects {
			past++
			continue
		}
		name, mime, size := pkg.Label(path.Base(pkg.Written(rel.Target))), pkg.Label(pkg.ContentType(rel.Target)), pkg.Size(rel.Target)
		// An OLE object is read to be unwrapped even with nobody to
		// read the file it holds: what it is, and its name, are known so.
		object := ns.IsRel(rel.Type, ns.RelOLEObject, ns.RelActiveXBinary)
		if opts.Child == nil && (!object || !read || failure != nil) {
			// Listed, not read: there is nobody to read it.
			add(opts.ExtractChild(ctx, name, mime, nil, size))
			continue
		}
		if !read || failure != nil {
			add(listed(name, mime, size))
			continue
		}
		rc, err := pkg.Open(rel.Target)
		if err != nil {
			damaged = append(damaged, rel.Target)
			continue
		}
		var data []byte
		if object && opts.Child == nil {
			// Nobody reads the file: it is named, typed and measured from
			// as little of the object as that needs (olename.go).
			l := &lazyAt{r: rc}
			limit := func(read int64) int64 { return pkg.Remaining() - (size - read) }
			if n, m, sz, equation, ok := nameObject(l, name, mime, size, limit); ok {
				rc.Close()
				if equation {
					equations++
				} else {
					add(opts.ExtractChild(ctx, n, m, nil, sz))
				}
				continue
			}
			data, err = l.all() // not sure without the whole object
		} else {
			data, err = io.ReadAll(rc)
		}
		rc.Close()
		if err != nil {
			if errors.Is(err, opc.ErrBudget) {
				failure = opc.ErrBudget
				add(listed(name, mime, size))
				continue
			}
			damaged = append(damaged, rel.Target)
		}
		if object {
			var equation, over bool
			name, mime, data, equation, over = unwrap(name, mime, data, pkg.Remaining())
			if over {
				failure = opc.ErrBudget
				add(listed(name, mime, size))
				continue
			}
			if equation {
				equations++
				continue
			}
			if opts.Child == nil {
				add(opts.ExtractChild(ctx, name, mime, nil, int64(len(data))))
				continue
			}
		}
		// The limit on decompressed bytes is the document's and its
		// embedded files' together. The package has counted what the
		// document read so far; the budget the child draws on is brought
		// to that, and what the child used is then charged to the
		// package.
		decoded := gofastcore.DecodeBudgetFrom(ctx)
		decoded.Settle(pkg.Budget())
		// data was read for this object alone (io.ReadAll, lazyAt's
		// buffer, or what unwrap took out of it), so the child is given
		// it, not a copy.
		had := decoded.Left()
		child := opts.ExtractChild(ctx, name, mime, gofastcore.OwnedBytes(data), int64(len(data)))
		add(child)
		left := decoded.Left()
		pkg.Charge(had - max(left, 0)) // beside what a part read meanwhile took
		if left < 0 || left == 0 && SaysLimit(child) {
			// The child asked for more than there was: the limit, which is
			// the document's, is reached for what follows too.
			pkg.Charge(max(pkg.Budget(), 0) + 1)
			failure = opc.ErrBudget
		}
	}
	return out, damaged, equations, past, failure
}

// SaysLimit reports whether a document or one of its parts says that a
// limit cut it.
func SaysLimit(doc *gofastcore.Document) bool {
	says := func(w gofastcore.Warning) bool { return w.Code == gofastcore.WarnLimitExceeded }
	return slices.ContainsFunc(doc.Warnings, says) ||
		slices.ContainsFunc(doc.Parts, func(p gofastcore.Part) bool { return slices.ContainsFunc(p.Warnings, says) })
}

// unwrap takes the file out of an OLE object, named name with the media
// type mime as a part (oleObject1.bin): the file the object packager
// wrapped, with the name it was given; an Office Open XML file in a
// Package stream or what the program wrote in a CONTENTS stream, with
// no media type, as their bytes say what they are; a Word, Excel or
// PowerPoint 97-2003 document, which is the compound file itself, named
// with its extension and media type. An equation is reported, and is no
// file. An object that is not a compound file, or that cannot be
// unwrapped, is handed on as it is; over says that it holds more than
// limit bytes.
func unwrap(name, mime string, data []byte, limit int64) (_, _ string, _ []byte, equation, over bool) {
	if !bytes.HasPrefix(data, cfbSignature) {
		return name, mime, data, false, false
	}
	f, err := cfb.Open(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return name, mime, data, false, false
	}
	label := strings.TrimSuffix(name, path.Ext(name))
	o := oleobject.Inspect(f, label)
	inner, file, _, err := o.Read(f, limit)
	switch {
	case errors.Is(err, oleobject.ErrEquation):
		return name, mime, nil, true, false
	case errors.Is(err, cfb.ErrLimit):
		return name, mime, data, false, true
	case errors.Is(err, oleobject.ErrWhole):
		if o.Kind == oleobject.Storage {
			return name, mime, data, false, false // a program's own storage: as it is
		}
		return o.Name, o.MIME, data, false, false
	case err != nil && len(file) == 0:
		return name, mime, data, false, false
	}
	return inner, o.MIME, file, false, false
}

// controls returns rels with, in place of each relationship to an ActiveX
// control's part, the relationships of that part to the binary of the
// control's state. A part whose relationships cannot be read is added to
// damaged; budget is set if the budget ran out while reading them.
func controls(pkg *opc.Package, rels []opc.Rel, damaged *[]string) (out []opc.Rel, budget bool) {
	found := false
	for _, rel := range rels {
		if !rel.External && ns.IsRel(rel.Type, ns.RelControl) {
			found = true
			break
		}
	}
	if !found {
		return rels, false
	}
	out = make([]opc.Rel, 0, len(rels))
	for _, rel := range rels {
		if rel.External || !ns.IsRel(rel.Type, ns.RelControl) {
			out = append(out, rel)
			continue
		}
		if !pkg.Has(rel.Target) {
			continue
		}
		own, err := pkg.Rels(rel.Target)
		switch {
		case errors.Is(err, opc.ErrBudget):
			budget = true
		case err != nil:
			*damaged = append(*damaged, opc.RelsName(rel.Target))
		}
		for _, r := range own {
			if ns.IsRel(r.Type, ns.RelActiveXBinary) {
				out = append(out, r)
			}
		}
	}
	return out, budget
}

// cfbSignature begins a compound file.
var cfbSignature = []byte{0xD0, 0xCF, 0x11, 0xE0, 0xA1, 0xB1, 0x1A, 0xE1}

// Links reports whether a picture that is itself a link gives where it
// links to (Image.Href). It does whatever Options.Spans says, as
// go-fast-rtf gives it: Image.Href is a field of the image, not a span,
// and Spans asks for "inline formatting and links in Block.Spans". The
// readers of all four formats ask here, so that the rule is decided in
// this one place: to give it only with Spans, return opts.Spans.
func Links(opts *gofastcore.Options) bool { return true }

// The names the formats give a picture's alternative text, which an
// AltNote carries in Attrs["attribute"]: the format's own name of the
// attribute, or of the value, the text was read from.
const (
	// AltDescr is descr, the alternative text of a drawing's properties:
	// wp:docPr in a Word document, p:cNvPr on a slide, xdr:cNvPr in a
	// sheet's drawing.
	AltDescr = "descr"
	// AltTitle is title, the title Word keeps beside the description in
	// wp:docPr, read where there is no description.
	AltTitle = "title"
	// AltVML is alt, the alternative text of a VML shape (v:shape and
	// its like), and AltVMLTitle o:title, that of its picture
	// (v:imagedata), in the drawings Word wrote before 2007 and still
	// writes for older readers.
	AltVML      = "alt"
	AltVMLTitle = "o:title"
	// AltRichValue is Text, the key of the value that holds the
	// alternative text of a picture placed in a cell of a sheet, among
	// the keys of its rich value (xl/richData).
	AltRichValue = "Text"
)

// AltNote returns what is kept of a picture with Options.ImagesNone: its
// alternative text, text its author wrote, as a note of type attribute
// with the format's own name for the text in Attrs["attribute"] (one of
// the names above), as go-fast-core's documentation has it (The model, note
// types; Options). The caller puts it where the image block would stand,
// with the location the image block would have and the display reasons
// the image block would carry (a picture declared hidden, one in hidden
// text), and gives none for a picture with no alternative text (HasAlt).
// Nothing else of the picture is carried over: not where it links to,
// its name or its size. As every attribute note it has no display reason
// of its own and carries those the file declares for its element
// (go-fast-core's documentation, note types): it stands for the picture, and
// says of it what the image block would say.
func AltNote(alt, attribute string) gofastcore.Block {
	return gofastcore.Block{Kind: gofastcore.KindNote, Text: alt,
		Attrs: map[string]string{gofastcore.AttrNoteType: gofastcore.NoteAttribute, "attribute": attribute}}
}

// HasAlt reports whether a picture's alternative text is text to keep
// with Options.ImagesNone: one that is empty or all white space gives no
// note.
func HasAlt(alt string) bool { return clean.TrimSpace(alt) != "" }

// OfPicture reports whether b is a note of what a picture says: its
// alternative text (AltNote), or the text that a drawing of Windows draws.
// A part that holds pictures and nothing else is part.image_only whatever
// Options.Images is, so the readers do not count it as the part's text.
// No other attribute note of the library has one of these names (a
// signature line's are o:suggestedsigner and its like, a validation's
// prompt, error and their titles).
func OfPicture(b *gofastcore.Block) bool {
	if b.Kind != gofastcore.KindNote {
		return false
	}
	switch b.Attrs[gofastcore.AttrNoteType] {
	case gofastcore.NotePictureText:
		return true
	case gofastcore.NoteAttribute:
	default:
		return false
	}
	switch b.Attrs["attribute"] {
	case AltDescr, AltTitle, AltVML, AltVMLTitle, AltRichValue:
		return true
	}
	return false
}
