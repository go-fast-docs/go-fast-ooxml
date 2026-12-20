package sml

import (
	"bytes"
	"slices"
	"strings"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/clean"
	"github.com/go-fast-docs/go-fast-core/numbering"
	"github.com/go-fast-docs/go-fast-core/picture"
	"github.com/go-fast-docs/go-fast-core/xmlscan"
	"github.com/go-fast-docs/go-fast-ooxml/internal/dml"
	"github.com/go-fast-docs/go-fast-ooxml/internal/media"
	"github.com/go-fast-docs/go-fast-ooxml/internal/ns"
	"github.com/go-fast-docs/go-fast-ooxml/internal/opc"
	"github.com/go-fast-docs/go-fast-ooxml/internal/outside"
	"github.com/go-fast-docs/go-fast-ooxml/internal/warn"
)

// What hangs on a sheet besides its cells: the tables it declares, the
// comments on its cells, and the shapes and pictures that float over it.

// declaredTable is a table the workbook declares: where it is and how
// many of its rows are headers.
type declaredTable struct {
	at         rect
	headerRows int
	totalRows  int
	name       string // the name Excel shows for it
	role       string // gofastcore.RolePivot for a pivot table; empty for a table
	// Its style, and which of the style's elements it shows.
	style                                              string
	firstColumn, lastColumn, rowStripes, columnStripes bool
}

// declared reads the sheet's table parts.
func (sh *sheet) declared() []declaredTable {
	var out []declaredTable
	for _, target := range sh.tables {
		if binary(sh.wb.pkg, target) {
			out = sh.binDeclared(target, out)
			continue
		}
		sh.load(target, func(s *xmlscan.Scanner) {
			for s.Next() != xmlscan.EOF {
				if s.Kind() != xmlscan.Start {
					continue
				}
				// Everything needed is on the root element.
				if !s.Is(ns.Sheet, "table") {
					return
				}
				ref, ok := s.Attr(xmlscan.NoSpace, "ref")
				if !ok {
					return
				}
				at, ok := parseRange(ref)
				if !ok {
					return
				}
				t := declaredTable{at: at, headerRows: 1}
				// The name the workbook shows; name is the one formulas
				// use, and is the same unless it was changed by hand.
				if v, ok := s.Attr(xmlscan.NoSpace, "displayName"); ok && len(v) > 0 {
					t.name = sh.lost.Name(string(v))
				} else if v, ok := s.Attr(xmlscan.NoSpace, "name"); ok {
					t.name = sh.lost.Name(string(v))
				}
				if n, ok := intAttr(s, "headerRowCount"); ok {
					t.headerRows = min(n, 1)
				}
				if n, ok := intAttr(s, "totalsRowCount"); ok && n > 0 {
					t.totalRows = min(n, 1)
				}
				// Its style is in a child element.
				depth := s.Depth()
				for s.Next() != xmlscan.EOF && s.Depth() >= depth {
					if s.Kind() != xmlscan.Start || s.Depth() != depth+1 || !s.Is(ns.Sheet, "tableStyleInfo") {
						continue
					}
					v, _ := s.Attr(xmlscan.NoSpace, "name")
					t.style = string(v)
					on := func(name string) bool { v, ok := s.Attr(xmlscan.NoSpace, name); return ok && isTrue(v) }
					t.firstColumn, t.lastColumn = on("showFirstColumn"), on("showLastColumn")
					t.rowStripes, t.columnStripes = on("showRowStripes"), on("showColumnStripes")
				}
				out = append(out, t)
				return
			}
		})
	}
	return sh.pivots(out)
}

// maxPivots bounds the pivot tables read from a sheet.
const maxPivots = warn.MaxPivotTables

// pivots adds the sheet's pivot tables to its declared tables. Each says
// which cells it fills; what they show is in the cells, written when the
// pivot table was last laid out, and is read from there as one table.
func (sh *sheet) pivots(out []declaredTable) []declaredTable {
	n := 0
	for _, rel := range sh.list {
		if rel.External || !ns.IsRel(rel.Type, ns.RelPivotTable) {
			continue
		}
		if n >= maxPivots {
			sh.lost.Add(warn.CapPivotTables, 1)
			continue
		}
		n++
		if binary(sh.wb.pkg, rel.Target) {
			out = sh.binPivot(rel.Target, out)
			continue
		}
		sh.load(rel.Target, func(s *xmlscan.Scanner) {
			t := declaredTable{role: gofastcore.RolePivot}
			for s.Next() != xmlscan.EOF {
				if s.Kind() != xmlscan.Start {
					continue
				}
				switch {
				case s.Is(ns.Sheet, "pivotTableDefinition"):
					if v, ok := s.Attr(xmlscan.NoSpace, "name"); ok {
						t.name = sh.lost.Name(string(v))
					}
				case s.Is(ns.Sheet, "location"):
					ref, _ := s.Attr(xmlscan.NoSpace, "ref")
					at, ok := parseRange(ref)
					if !ok {
						return
					}
					t.at = at
					// The rows above the first row of values are its
					// headers: the labels of the column fields.
					if n, ok := intAttr(s, "firstDataRow"); ok && n > 0 {
						t.headerRows = int(min(int64(n), int64(at.r1-at.r0+1)))
					}
					out = append(out, t)
					return
				}
			}
		})
	}
	return out
}

// readPersons reads the people who wrote threaded comments, by id.
func readPersons(s *xmlscan.Scanner, lost *warn.Lost) map[string]string {
	persons := map[string]string{}
	for s.Next() != xmlscan.EOF {
		if s.Kind() != xmlscan.Start || !s.Is(ns.Threaded, "person") {
			continue
		}
		if len(persons) >= maxAuthors {
			lost.Add(warn.CapCommentAuthorsSheet, 1)
			continue
		}
		id, ok1 := s.Attr(xmlscan.NoSpace, "id")
		name, ok2 := s.Attr(xmlscan.NoSpace, "displayName")
		if ok1 && ok2 && len(id) <= 64 {
			persons[string(id)] = lost.Name(string(name))
		}
	}
	return persons
}

const (
	maxAuthors  = warn.MaxSheetCommentAuthors
	maxComments = warn.MaxComments
)

// comments reads the comments on the sheet's cells as note blocks. A
// workbook has two kinds: notes, and threaded comments with replies. A
// threaded comment is also stored as a note that tells older programs
// they cannot show it; that stand-in is left out.
func (sh *sheet) comments() []placed {
	var out []placed
	threaded := map[int64]bool{}
	plain := false // the comments being read are records, whose text is not escaped
	add := func(row, col int32, raw []byte, author, date string) {
		if len(out) >= maxComments {
			sh.lost.Add(warn.CapComments, 1)
			return
		}
		clean := cellText
		if plain {
			clean = plainText
		}
		text, n := clean(sh.out[:0], raw)
		sh.out = text
		text = bytes.TrimSpace(text) // cleaned: a comment is a block, with no space at its ends
		if len(text) == 0 {
			sh.cleaned.Add(n) // nothing is left of it: no block gives it
			return
		}
		if !sh.room.Take(gofastcore.BlockCost + len(text)) {
			if sh.cut == "" {
				sh.cut = gofastcore.TextLimitMessage("")
			}
			return
		}
		sh.cleaned.Add(n)
		b := gofastcore.Block{Kind: gofastcore.KindNote, Text: string(text), Attrs: map[string]string{gofastcore.AttrNoteType: gofastcore.NoteComment}}
		if author != "" {
			b.Attrs[gofastcore.AttrAuthor] = author
		}
		if date != "" {
			b.Attrs[gofastcore.AttrDate] = date
		}
		b.Loc.Range = cellName(row, col)
		out = append(out, placed{row: row, col: col, block: b})
	}
	plain = true
	for _, n := range sh.ssNotes {
		add(n.row, n.col, []byte(n.text), n.author, "")
	}
	plain = false
	for _, rel := range sh.list {
		if rel.External || !ns.IsRel(rel.Type, ns.RelThreadedComment) {
			continue
		}
		sh.load(rel.Target, func(s *xmlscan.Scanner) {
			for s.Next() != xmlscan.EOF {
				if s.Kind() != xmlscan.Start || !s.Is(ns.Threaded, "threadedComment") {
					continue
				}
				ref, _ := s.Attr(xmlscan.NoSpace, "ref")
				col, row, ok := parseRef(ref)
				author, date := "", ""
				if v, has := s.Attr(xmlscan.NoSpace, "personId"); has {
					author = sh.wb.persons[string(v)]
				}
				if v, has := s.Attr(xmlscan.NoSpace, "dT"); has {
					date = sh.lost.Label(string(v))
				}
				raw := sh.raw[:0]
				depth := s.Depth()
				for s.Next() != xmlscan.EOF && s.Depth() >= depth {
					if s.Kind() == xmlscan.Start && s.Is(ns.Threaded, "text") {
						raw = s.AppendText(raw)
					}
				}
				sh.raw = raw
				if ok {
					threaded[int64(row)<<32|int64(col)] = true
					add(row, col, raw, author, date)
				}
			}
		})
	}
	for _, rel := range sh.list {
		if rel.External || !ns.IsRel(rel.Type, ns.RelComments) {
			continue
		}
		if binary(sh.wb.pkg, rel.Target) {
			plain = true
			sh.binComments(rel.Target, add, threaded)
			plain = false
			continue
		}
		sh.load(rel.Target, func(s *xmlscan.Scanner) {
			var authors []string
			for s.Next() != xmlscan.EOF {
				if s.Kind() != xmlscan.Start || s.Depth() != 3 {
					continue
				}
				switch {
				case s.Is(ns.Sheet, "author"):
					sh.raw = s.AppendText(sh.raw[:0])
					if len(authors) < maxAuthors {
						authors = append(authors, sh.lost.Name(string(sh.raw)))
					} else {
						sh.lost.Add(warn.CapCommentAuthorsSheet, 1)
					}
				case s.Is(ns.Sheet, "comment"):
					ref, _ := s.Attr(xmlscan.NoSpace, "ref")
					col, row, ok := parseRef(ref)
					author := ""
					if i, has := intAttr(s, "authorId"); has && i < len(authors) {
						author = authors[i]
					}
					raw := sh.raw[:0]
					depth := s.Depth()
					for s.Next() != xmlscan.EOF && s.Depth() >= depth {
						if s.Kind() == xmlscan.Start && s.Is(ns.Sheet, "text") {
							raw = readRichText(s, raw)
						}
					}
					sh.raw = raw
					if ok && !threaded[int64(row)<<32|int64(col)] {
						add(row, col, raw, author, "")
					}
				default:
					s.Skip()
				}
			}
		})
	}
	return out
}

// drawing reads a drawing part: the text of its shapes as paragraphs, and
// its pictures. Each block sits at the cell its shape is anchored to. It
// reports whether there are pictures that were not asked for.
func (sh *sheet) drawing(target string, out []placed) ([]placed, bool) {
	rels, err := sh.wb.pkg.Rels(target)
	sh.noteErr(opc.RelsName(target), err)
	byID := make(map[string]opc.Rel, len(rels))
	for _, rel := range rels {
		byID[rel.ID] = rel
	}
	sawImage := false
	pal := dml.Palette{Theme: sh.wb.theme, Map: dml.DefaultMap}
	// Where a link on the text of a shape leads: an address outside the
	// file, cleaned when the relationships were read.
	link := func(id []byte) string {
		if rel, ok := byID[string(id)]; ok && rel.External {
			return rel.Target
		}
		return ""
	}
	// What an action that starts a program, opens a file or runs a macro
	// starts or opens, inside the file or outside.
	sh.shapes.Target = func(id []byte) string { return byID[string(id)].Target }
	// The places of the drawing that refer outside the file.
	var places outside.Places
	defer func() { sh.external += places.Total(byID) }()
	sh.load(target, func(s *xmlscan.Scanner) {
		var row, col int32 // the cell the current anchor starts at
		var alt, name string
		var altRead clean.Counts // what cleaning counted in alt
		// Where the current shape links to (a:hlinkClick of its
		// properties), if media.Links: a picture's Image.Href.
		var href string
		var nameOver int64
		var unseen bool // the current shape is marked hidden
		// The picture given last, until what is cut off it is known
		// (a:srcRect, which follows its blip), and the depth of both.
		var shown look
		var shownAt int
		place := func(c picture.Cut) {
			out = sh.place(out, shown, c)
			shown = look{}
		}
		// What the current shape's actions that start a program, open a
		// file or run a macro do (dml.ActionLines), given after its
		// blocks, at its cell, when the next shape begins or the drawing
		// ends.
		var actions dml.ActionLines
		var actRow, actCol int32
		acted := false
		giveAction := func() {
			switch {
			case len(actions) > 0:
				b := actions.Block()
				b.Loc.Range = cellName(actRow, actCol)
				out = append(out, placed{row: actRow, col: actCol, block: b})
			case acted:
				// None of them names what it runs as text.
				sh.count(warn.UnreadActions, 1)
			}
			actions, acted = nil, false
		}
		defer giveAction()
		var ink dml.Color // the colour its style gives its text
		choice := -1      // blocks there were when the current choice of alternatives began
		// A fallback read after its choice holds the same pictures:
		// they are counted once (outside.Places.Again).
		mark, held, holding := 0, outside.Hold{}, false
		for s.Next() != xmlscan.EOF {
			if s.Kind() == xmlscan.End && holding && s.Is(ns.MC, "Fallback") {
				places.Restore(held)
				holding = false
			}
			if s.Kind() != xmlscan.Start {
				continue
			}
			switch {
			case s.Is(ns.MC, "Choice"):
				choice, mark = len(out), places.Mark()
			case s.Is(ns.MC, "Fallback"):
				// The other form of what the choice before it holds: read
				// only if nothing was read there.
				switch {
				case choice >= 0 && len(out) > choice:
					s.Skip()
				case choice >= 0 && !holding:
					held, holding = places.Again(mark), true
				}
				choice = -1
			case s.Is(ns.SheetDraw, "from"):
				depth := s.Depth()
				for s.Next() != xmlscan.EOF && s.Depth() >= depth {
					if s.Kind() != xmlscan.Start {
						continue
					}
					switch {
					case s.Is(ns.SheetDraw, "col"):
						sh.raw = s.AppendText(sh.raw[:0])
						if n, ok := atoi(sh.raw); ok {
							col = int32(min(n, maxCols-1))
						}
					case s.Is(ns.SheetDraw, "row"):
						sh.raw = s.AppendText(sh.raw[:0])
						if n, ok := atoi(sh.raw); ok {
							row = int32(min(n, maxRows-1))
						}
					}
				}
			case s.Is(ns.SheetDraw, "grpSp"):
				giveAction()
			case s.Is(ns.SheetDraw, "sp"), s.Is(ns.SheetDraw, "pic"), s.Is(ns.SheetDraw, "graphicFrame"):
				giveAction()
				alt, name, nameOver, unseen, ink, href, altRead = "", "", 0, false, dml.Color{}, "", clean.Counts{}
			case s.Is(ns.SheetDraw, "cNvPr"):
				if v, ok := s.Attr(xmlscan.NoSpace, "descr"); ok && len(v) > 0 {
					alt, altRead = clean.StringCounts(v, clean.Prose)
				}
				if v, ok := s.Attr(xmlscan.NoSpace, "hidden"); ok {
					unseen = isTrue(v)
				}
				if v, ok := s.Attr(xmlscan.NoSpace, "name"); ok {
					name, nameOver = clean.Name(string(v)), warn.Over(string(v))
				}
			case s.Is(ns.Draw, "hlinkClick"), s.Is(ns.Draw, "hlinkHover"):
				// What clicking the shape opens: an address, or a place
				// in the workbook ("#Sheet2!A1"), which Excel too writes
				// as a relationship outside the file. An action that
				// starts a program, opens a file or runs a macro is not a
				// link: it is active content, and what it does is given
				// as text.
				act, _ := s.Attr(xmlscan.NoSpace, "action")
				id, hasID := s.Attr(ns.Rel, "id")
				if dml.StartsProgram(act) {
					if !acted {
						sh.actions++
						acted = true
					}
					sh.cleaned.Add(actions.Add(act, sh.shapes.Target(id)))
					actRow, actCol = row, col
					continue
				}
				if hasID && s.Is(ns.Draw, "hlinkClick") && href == "" && media.Links(sh.wb.opts) {
					href = link(id)
				}
			case s.Is(ns.Draw2010, "compatExt"):
				// The stand-in Excel writes for a form control kept in the
				// legacy drawing (spid), which is what is shown: the
				// stand-in is marked hidden whether the control is or not.
				unseen = false
			case s.Is(ns.Draw, "fontRef"):
				ink = dml.ReadColor(s)
			case s.Is(ns.SheetDraw, "txBody"):
				out = sh.textBody(s, out, &pal, row, col, ink, unseen, link)
			case s.Is(ns.Draw, "srcRect"):
				if shown.found != nil && s.Depth() == shownAt {
					place(dml.ReadCut(s))
				}
			case s.Is(ns.Draw, "blip"):
				place(picture.Cut{}) // the one before it is not cropped
				embed, ok := s.Attr(ns.Rel, "embed")
				link, linked := s.Attr(ns.Rel, "link")
				places.Use(byID, embed, link)
				id := embed
				if !ok {
					id, ok = link, linked
				}
				rel, found := byID[string(id)]
				if !ok || !found {
					continue
				}
				if sh.wb.opts.Images == gofastcore.ImagesNone {
					sawImage = true
				}
				var room bool
				out, shown, room = sh.picture(out, rel, alt, media.AltDescr, altRead, href, unseen, row, col)
				if shownAt = s.Depth(); !room {
					s.Abort(warn.ErrText)
				}
			case s.Is(ns.Chart, "chart"), s.Is(ns.ChartEx, "chart"):
				id, _ := s.Attr(ns.Rel, "id")
				rel, found := byID[string(id)]
				if !found || rel.External || !ns.IsRel(rel.Type, ns.RelChart, ns.RelChartEx) || !sh.wb.pkg.Has(rel.Target) {
					sh.damaged = append(sh.damaged, "the chart "+clean.Label(string(id))+" of "+target)
					continue
				}
				var cut bool
				before := len(out)
				out, cut = sh.chart(rel.Target, out, row, col, name, unseen)
				if len(out) > before {
					sh.lost.NameOver(nameOver) // the chart takes the drawing's name
				}
				if cut {
					s.Abort(warn.ErrText)
				}
			case s.Is(ns.Diagram, "relIds"):
				id, _ := s.Attr(ns.Rel, "dm")
				rel, found := byID[string(id)]
				if !found || rel.External || !ns.IsRel(rel.Type, ns.RelDiagram) || !sh.wb.pkg.Has(rel.Target) {
					sh.damaged = append(sh.damaged, "the diagram "+clean.Label(string(id))+" of "+target)
					continue
				}
				var cut bool
				out, cut = sh.diagram(rel.Target, byID, &pal, out, row, col, unseen)
				if cut {
					s.Abort(warn.ErrText)
				}
			}
		}
		place(picture.Cut{})
	})
	return out, sawImage
}

// look is a picture of a drawing whose block is given, until what is cut
// off it is known.
type look struct {
	found    *media.Picture // nil where nothing is left to do
	at       int            // where the blocks go on after it
	row, col int32
	unseen   bool
	object   string // the member of the embedded file it shows, "" for none
	icon     bool   // as an icon
}

// picture adds the block of a picture of a drawing at a cell: alt is its
// alternative text, from the attribute of the name attribute, and cleaned
// what cleaning counted in it. The look returned is for place. room is
// false where the text the document may hold is spent, and nothing is
// added.
func (sh *sheet) picture(out []placed, rel opc.Rel, alt, attribute string, cleaned clean.Counts, href string, unseen bool, row, col int32) (_ []placed, l look, room bool) {
	none := sh.wb.opts.Images == gofastcore.ImagesNone
	l = look{row: row, col: col, unseen: unseen}
	if !rel.External && (!none || media.IsDrawing(sh.wb.pkg, rel.Target)) {
		var err error
		l.found, err = sh.wb.image(sh.ctx, rel.Target)
		sh.noteErr(rel.Target, err)
	}
	var b gofastcore.Block
	switch {
	case none && !media.HasAlt(alt):
		// No image block, and no alternative text to keep.
		sh.cleaned.Add(cleaned) // nothing is left of it: no block gives it
		l.at = len(out)
		return out, l, true
	case none:
		// No image block. The picture's alternative text (descr) is
		// text its author wrote: it is kept as a note where the image
		// block would stand (media.AltNote).
		if !sh.room.Take(gofastcore.BlockCost + len(alt)) {
			return out, look{}, false
		}
		// It carries the display reason the image block would carry.
		b = media.AltNote(alt, attribute)
	default:
		// What a picture says counts as text does: its alternative text,
		// where it links to and, if the picture is not in the file, its
		// address, which like a link's may be given any number of times.
		said := gofastcore.BlockCost + len(alt) + len(href)
		if rel.External {
			said += len(rel.Target)
		}
		if !sh.room.Take(said) {
			return out, look{}, false
		}
		b = gofastcore.Block{Kind: gofastcore.KindImage, Text: alt}
		if rel.External {
			// A picture that is not in the file: named, not fetched.
			b.Image, b.Attrs = &gofastcore.Image{}, map[string]string{"href": rel.Target}
		} else {
			img := l.found.Image
			b.Image = &img
		}
		b.Image.Href = href
	}
	sh.cleaned.Add(cleaned)
	if unseen {
		b.SetDisplayWhole(gofastcore.DisplayHidden)
	}
	b.Loc.Range = placeName(row, col)
	out = append(out, placed{row: row, col: col, block: b})
	l.at = len(out)
	return out, l, true
}

// place makes the block of a picture describe it as the sheet shows it,
// without what c cuts off, and puts the text it draws, if it draws any and
// is not the look of a file that is read, after it.
func (sh *sheet) place(out []placed, l look, c picture.Cut) []placed {
	if l.found == nil {
		return out
	}
	// With ImagesNone there can be no block of the picture.
	b := &gofastcore.Block{}
	if sh.wb.opts.Images != gofastcore.ImagesNone {
		b = &out[l.at-1].block
		if l.object != "" {
			b.Attrs, sh.linked = map[string]string{media.ObjectAttr: l.object}, true
		}
	} else {
		b.Loc.Range = placeName(l.row, l.col)
		if l.unseen {
			b.Display = gofastcore.DisplayHidden
		}
	}
	text, drawn := l.found.Place(&sh.wb.marks, b, c, 0)
	sh.drawn.Add(l.found.ID, l.found.Info)
	if drawn && (l.object == "" || l.icon || l.found.Info.Icon || !sh.wb.objects.Reads(sh.wb.pkg, sh.wb.opts, l.object)) {
		out = slices.Insert(out, l.at, placed{row: l.row, col: l.col, block: text})
	}
	return out
}

// vmlDrawing reads the sheet's VML drawing for the pictures in it: what an
// embedded object, a control or a signature line looks like on the sheet,
// which no other part names but for a copy of the name at the object. The
// notes on cells, which are in it too, are read from their own part. It
// reports whether there are pictures that were not asked for.
func (sh *sheet) vmlDrawing(target string, out []placed) ([]placed, bool) {
	rels, err := media.VMLRels(sh.wb.pkg, target)
	sh.noteErr(opc.RelsName(target), err)
	if rels == nil {
		return out, false
	}
	var places outside.Places
	saw := false
	sh.load(target, func(s *xmlscan.Scanner) {
		media.VMLPictures(s, rels, func(p *media.VMLPicture) {
			places.Use(rels, []byte(p.Rel.ID))
			saw = saw || sh.wb.opts.Images == gofastcore.ImagesNone
			row, col := int32(min(p.Row, maxRows-1)), int32(min(p.Col, maxCols-1))
			if !p.Anchored {
				row, col = maxRows, 0 // the drawing says no cell: after all that has one
			}
			var l look
			var room bool
			if out, l, room = sh.picture(out, p.Rel, p.Alt, p.Attribute, p.Cleaned, "", p.Hidden, row, col); !room {
				s.Abort(warn.ErrText)
			}
			// The number of the object's shape is the end of its name,
			// _x0000_s1025.
			name := p.Shape
			if name == "" {
				name = p.ID
			}
			of := sh.looks[name[strings.LastIndexByte(name, 's')+1:]]
			l.object, l.icon = of.object, of.icon
			out = sh.place(out, l, p.Cut)
		})
	})
	sh.external += places.Total(rels)
	return out, saw
}

// textBody reads the text of a shape (the element whose Start token is
// current): one block for each of its paragraphs that has text. Text the
// file declares drawn with no ink is marked so; all of it is hidden if the
// shape is.
func (sh *sheet) textBody(s *xmlscan.Scanner, out []placed, pal *dml.Palette, row, col int32, ink dml.Color, unseen bool, link func([]byte) string) []placed {
	t := &sh.shapes
	t.Palette, t.Chain, t.Base = pal, nil, dml.RunProps{}
	if ink.IsSet() {
		t.Base.Ink = dml.Fill{Paint: dml.PaintSolid, Color: ink}
	}
	t.Styles, t.Link, t.SlideNumber = sh.wb.opts.Spans, link, ""
	t.Read(s)
	sh.cleaned.Add(t.Cleaned)
	sh.unmapped += t.Unmapped
	sh.actions += t.Programs
	sh.count(warn.UnreadActions, t.NotText)
	t.Cleaned, t.Unmapped, t.Programs, t.NotText = clean.Counts{}, 0, 0, 0
	for i := range t.Paras {
		p := &t.Paras[i]
		b := gofastcore.Block{Kind: gofastcore.KindParagraph, Text: p.Text, Spans: p.Spans, Display: p.Display}
		if p.Listed {
			b.Kind, b.Level, b.Ordered, b.Marker = gofastcore.KindListItem, uint8(p.Level+1), p.Ordered, p.Marker
			if p.Unknown != "" {
				// A number in a scheme not known, written in digits: the
				// workbook says how many (Tally.Unknown).
				if sh.unknown == nil {
					sh.unknown = new(numbering.UnknownFormats)
				}
				sh.unknown.Add(p.Unknown, 1)
			}
		}
		if unseen {
			// All of it, whatever is true of parts.
			b.SetDisplayWhole(gofastcore.DisplayHidden)
		}
		b.Loc.Range = cellName(row, col)
		out = append(out, placed{row: row, col: col, block: b})
	}
	// What the actions of its text do, after its paragraphs.
	for _, b := range t.Actions {
		b.Loc = gofastcore.Location{Range: cellName(row, col)} // the cell, not the drawing's bytes
		out = append(out, placed{row: row, col: col, block: b})
	}
	return out
}
