// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package pml

import (
	"slices"
	"strings"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/clean"
	"github.com/go-fast-docs/go-fast-core/picture"
	"github.com/go-fast-docs/go-fast-core/xmlscan"
	"github.com/go-fast-docs/go-fast-ooxml/internal/dml"
	"github.com/go-fast-docs/go-fast-ooxml/internal/media"
	"github.com/go-fast-docs/go-fast-ooxml/internal/ns"
	"github.com/go-fast-docs/go-fast-ooxml/internal/opc"
	"github.com/go-fast-docs/go-fast-ooxml/internal/outside"
	"github.com/go-fast-docs/go-fast-ooxml/internal/warn"
)

// textInk is the colour of text that nothing gives a colour: the first
// text colour of the colour map.
var textInk, _ = dml.Scheme("tx1")

// bbox returns a shape's box as the model states it.
func bbox(sh *props) gofastcore.Rect {
	if !sh.boxed {
		return gofastcore.Rect{}
	}
	return gofastcore.Rect{X0: round(sh.box.X0), Y0: round(sh.box.Y0), X1: round(sh.box.X1), Y1: round(sh.box.Y1)}
}

// body reads the text of a shape (the txBody whose Start token is
// current) into blocks. It reports whether the text is the slide's
// title.
func (pg *page) body(sh *props) (title bool) {
	s, t := &pg.s, &pg.text
	if pg.role == roleNotes && sh.ph.has && (sh.ph.typ == phImage || sh.ph.typ == phNumber) {
		// On a notes page the text of every shape is read as notes, and
		// the page's own header and footer as those: not the frame of the
		// picture of the slide, nor the number, which PowerPoint fills
		// in when it prints.
		s.Skip()
		return false
	}
	// Nor the date PowerPoint fills in when it prints, which is a field
	// (a:fld) of the date placeholder: text typed there instead is the
	// author's, and is read as notes.
	t.NoFields = pg.role == roleNotes && sh.ph.has && sh.ph.typ == phDate
	defer func() { t.NoFields = false }()
	if (pg.role == roleNotesMaster || pg.role == roleHandout) && sh.ph.has && sh.ph.typ != phHeader && sh.ph.typ != phFooter {
		// Of a notes master or handout, the header and footer and its own
		// text; not the frames the pages fill in, nor the date and number.
		s.Skip()
		return false
	}

	// What the text inherits, nearest first: the colour its shape's
	// style gives text, the placeholders it takes after, the master's
	// style for its kind of text, the presentation's defaults.
	n := 0
	if sh.font.IsSet() {
		for i := range pg.fonts {
			pg.fonts[i].Run.Ink = dml.Fill{Paint: dml.PaintSolid, Color: sh.font}
		}
		pg.chain[n] = &pg.fonts
		n++
	}
	for in := sh.in; in != nil && n < 3; in = in.up {
		if in.list != nil {
			pg.chain[n] = in.list
			n++
		}
	}
	if pg.styles != nil {
		style := styleOther
		if sh.ph.has {
			style = sh.ph.typ.style()
		}
		if ls := pg.styles[style]; ls != nil {
			pg.chain[n] = ls
			n++
		}
	}
	if pg.p.defaults != nil {
		pg.chain[n] = pg.p.defaults
		n++
	}
	t.Palette, t.Chain = &pg.pal, pg.chain[:n]
	t.Base = dml.RunProps{}
	if !pg.role.paper() {
		t.Base.Ink = dml.Fill{Paint: dml.PaintSolid, Color: textInk}
	}
	t.Styles, t.Link, t.SlideNumber = pg.p.opts.Spans, pg.link, pg.number
	t.Target = pg.target
	t.Cost = gofastcore.BlockCost
	t.Positions = pg.anchors
	t.Read(s)
	t.Positions = false
	pg.programs += t.Programs
	t.Programs = 0
	// What the actions of its text do, after its blocks, whether or not
	// its text is given.
	notText := t.NotText
	t.NotText = 0
	defer pg.giveText(sh, t.Actions, notText)

	if len(t.Paras) == 0 || (sh.ph.has && (pg.role == roleLayout || pg.role == roleMaster)) {
		return false
	}
	reasons := sh.reasons
	kind, level, joined := gofastcore.KindParagraph, uint8(0), false
	if sh.ph.has {
		kind, level, joined = kindOf(sh.ph.typ)
	}
	switch pg.role {
	case roleNotes:
		kind, level, joined = gofastcore.KindNote, 0, false
		switch {
		case sh.ph.typ == phHeader:
			kind, pg.ownHF[0] = gofastcore.KindHeader, true
		case sh.ph.typ == phFooter:
			kind, pg.ownHF[1] = gofastcore.KindFooter, true
		}
	case roleNotesMaster, roleHandout:
		// The header, the footer, and text of the page's own: at the top
		// of the printed page or at the bottom.
		kind, level, joined = gofastcore.KindFooter, 0, false
		switch {
		case sh.ph.has && sh.ph.typ == phHeader:
			kind = gofastcore.KindHeader
		case sh.ph.has:
		case sh.boxed && pg.p.paperHeight > 0 && (sh.box.Y0+sh.box.Y1)/2 < pg.p.paperHeight/2:
			kind = gofastcore.KindHeader
		}
	case roleLayout, roleMaster:
		// Text of the layout or master itself: it is on every slide that
		// uses it, at the top or at the bottom.
		kind, level, joined = gofastcore.KindFooter, 0, false
		if h := pg.p.height; sh.boxed && h > 0 && (sh.box.Y0+sh.box.Y1)/2 < h/2 {
			kind = gofastcore.KindHeader
		}
	}
	loc := gofastcore.Location{}
	if !pg.role.paper() {
		loc.BBox = bbox(sh) // a printed page's places are not the slide's
	}

	if joined {
		b := gofastcore.Block{Kind: kind, Level: level, Loc: loc}
		if len(t.Paras) == 1 {
			p := &t.Paras[0]
			b.Text, b.Spans, b.Display = p.Text, p.Spans, p.Display
		} else {
			// A title of several paragraphs is one heading.
			for i := range t.Paras {
				p := &t.Paras[i]
				para := gofastcore.Block{Spans: p.Spans, Display: p.Display}
				pg.lines.Add("", p.Text, p.Spans, para.DisplayWhole())
			}
			b.Text, b.Spans, b.Display = pg.lines.Finish()
		}
		b.SetDisplayWhole(reasons)
		if pg.anchors {
			pg.texts = append(pg.texts, textAt{id: sh.id, block: len(pg.blocks), start: t.Paras[0].Start})
		}
		pg.blocks = append(pg.blocks, b)
		if level == 1 && pg.role == roleSlide && pg.title == "" {
			pg.title = strings.Join(clean.Fields(b.Text), " ")
			return true
		}
		return false
	}
	for i := range t.Paras {
		p := &t.Paras[i]
		b := gofastcore.Block{Kind: kind, Text: p.Text, Spans: p.Spans, Display: p.Display, Loc: loc}
		b.SetDisplayWhole(reasons)
		switch {
		case kind == gofastcore.KindNote:
			b.Attrs = map[string]string{gofastcore.AttrNoteType: gofastcore.NoteSpeaker}
		case kind == gofastcore.KindParagraph && p.Listed:
			b.Kind, b.Level, b.Ordered, b.Marker = gofastcore.KindListItem, uint8(p.Level+1), p.Ordered, p.Marker
			if p.Unknown != "" {
				// A number in a scheme not known, written in digits: the
				// presentation says how many (unit.Tally.Unknown). Only a
				// slide's own text is a list item with its label: the
				// text of a layout, a master, the notes and their masters
				// is of other kinds, which are given no label.
				pg.unknown.Add(p.Unknown, 1)
			}
		}
		if pg.anchors {
			pg.texts = append(pg.texts, textAt{id: sh.id, block: len(pg.blocks), start: p.Start})
		}
		pg.blocks = append(pg.blocks, b)
	}
	return false
}

// said counts what a picture says, its alternative text or its address,
// against the text the document may hold, and reports whether there was
// room; if not, the reading of the page ends.
func (pg *page) said(n int) bool {
	if !pg.text.Budget.Take(n) {
		pg.s.Abort(warn.ErrText)
		return false
	}
	pg.text.Taken += int64(n)
	return true
}

// pic reads a picture (p:pic), the look of the embedded file that is the
// member object unless that is "", shown as an icon if icon says so.
func (pg *page) pic(g *group, object string, icon bool) {
	s := &pg.s
	var sh props
	defer pg.giveActions(&sh)
	// A master's blocks have their place in the part: the bytes of the
	// shape's element (inPart), before what its actions do.
	shapeFirst := len(pg.blocks)
	from := pg.shapeFrom()
	defer pg.inPart(shapeFirst, from)
	depth := s.Depth()
	for s.Next() != xmlscan.EOF && s.Depth() >= depth {
		if s.Kind() != xmlscan.Start {
			continue
		}
		switch {
		case s.Is(ns.Pres, "nvPicPr"):
			pg.nonVisual(&sh, true)
		case s.Is(ns.Pres, "spPr"):
			pg.shapeProps(&sh)
		case s.Is(ns.Pres, "blipFill"):
			// Read as its content comes.
		case s.Is(ns.Draw, "blip"):
			embed, ok := s.Attr(ns.Rel, "embed")
			link, linked := s.Attr(ns.Rel, "link")
			pg.places.Use(pg.rels, embed, link)
			id := embed
			if !ok {
				id, ok = link, linked
			}
			if ok && !sh.hasBlip {
				sh.blip, sh.hasBlip = string(id), true
			}
		case s.Is(ns.Draw, "srcRect"):
			sh.cut = dml.ReadCut(s)
		default:
			s.Skip()
		}
	}
	pg.place(&sh, g)
	if pg.role.notes() {
		// Speaker notes are text: what else a notes page or the notes
		// master holds is counted, not read.
		switch {
		case sh.media:
			pg.count(unreadNotesMedia)
		case sh.hasBlip:
			pg.count(unreadNotesPicture)
		}
		return
	}
	if pg.role.paper() {
		return
	}
	if sh.media {
		pg.count(warn.UnreadMedia)
	}
	first := len(pg.blocks)
	// A picture on a slide, or one a layout or master puts on every slide
	// that shows it; not the empty frame of a placeholder there.
	shown := pg.role == roleSlide || !sh.ph.has
	if rel, found := pg.rels[sh.blip]; sh.hasBlip && found && shown && !pg.picture(&sh, g, rel, media.AltDescr, object, icon) {
		return
	}
	if pg.role == roleSlide {
		pg.add(&sh, first, false)
	}
}

// picture gives the block of the picture that a shape shows, whose
// alternative text is from the attribute of the name attribute, and the
// note with the text it draws. object is the member of the embedded file
// whose look it is, "" for any other picture, and icon says that the page
// shows it as an icon, whose label no file has. It reports whether the text
// the document may hold has room for it; if not, the reading of the page
// ends.
func (pg *page) picture(sh *props, g *group, rel opc.Rel, attribute, object string, icon bool) bool {
	first := len(pg.blocks)
	none := pg.p.opts.Images == gofastcore.ImagesNone
	var b gofastcore.Block // what stands for the picture; with ImagesNone there can be nothing
	var found *media.Picture
	if !rel.External && (!none || media.IsDrawing(pg.p.pkg, rel.Target)) {
		var err error
		found, err = pg.p.image(pg.ctx, rel.Target)
		pg.fail(rel.Target, err, false)
	}
	switch {
	case none:
		// No image block. The picture's alternative text (descr) is
		// text its author wrote: it is kept as a note where the image
		// block would stand (media.AltNote); a picture with none
		// gives nothing.
		pg.sawImage = true
		if media.HasAlt(sh.alt) {
			if !pg.said(gofastcore.BlockCost + len(sh.alt)) {
				return false
			}
			b = media.AltNote(sh.alt, attribute)
		}
	case !pg.said(gofastcore.BlockCost + len(sh.alt) + len(sh.href)):
		// Where the picture links to counts as a link's address does.
		return false
	case rel.External:
		// A picture that is not in the file: named, not fetched. Its
		// address counts as a link's does.
		if !pg.said(len(rel.Target)) {
			return false
		}
		b = gofastcore.Block{Kind: gofastcore.KindImage, Text: sh.alt, Image: &gofastcore.Image{Href: sh.href},
			Attrs: map[string]string{"href": rel.Target}}
	default:
		img := found.Image
		img.Href = sh.href
		b = gofastcore.Block{Kind: gofastcore.KindImage, Text: sh.alt, Image: &img}
	}
	// The note that stands for the picture with ImagesNone has the
	// picture's place and its display reasons.
	b.Loc.BBox = bbox(sh)
	b.Display = sh.reasons
	var text gofastcore.Block
	drawn := false
	if found != nil {
		var turn picture.Turn
		if sh.xfrm.Set {
			turn = sh.xfrm.Local().Then(g.m).Turn()
		}
		text, drawn = found.Place(&pg.p.marks, &b, sh.cut, turn)
		pg.drawn.Add(found.ID, found.Info)
	}
	// What a slide embeds is handed on, and what a layout does is not.
	if object != "" && pg.role == roleSlide {
		if b.Image != nil {
			if b.Attrs == nil {
				b.Attrs = map[string]string{}
			}
			b.Attrs[media.ObjectAttr], pg.linked = object, true
		}
		drawn = drawn && (icon || found.Info.Icon || !pg.p.objects.Reads(pg.p.pkg, pg.p.opts, object))
	}
	if b.Image != nil || b.Attrs != nil {
		pg.blocks = append(pg.blocks, b)
	}
	if drawn {
		pg.blocks = append(pg.blocks, text)
	}
	if len(pg.blocks) > first {
		pg.text.Cleaned.Add(sh.cleaned)
	}
	return true
}

// vmlPicture returns the picture that the shape of a name shows in the
// VML drawing of the page, nil where there is none. PowerPoint wrote what
// an embedded object looks like there alone until 2010, and what a control
// does still; each names its shape (spid), by the name or by the number at
// the end of it.
func (pg *page) vmlPicture(shape string) *media.VMLPicture {
	if shape[0] >= '0' && shape[0] <= '9' {
		shape = "_x0000_s" + shape
	}
	if pg.vml == nil {
		pg.vml = []vmlShapes{}
		var drawings []string
		for _, rel := range pg.rels {
			if !rel.External && ns.IsRel(rel.Type, ns.RelVMLDrawing) {
				drawings = append(drawings, rel.Target)
			}
		}
		slices.Sort(drawings)
		for _, name := range slices.Compact(drawings) {
			v, err := pg.p.vmlShapes(name)
			pg.fail(opc.RelsName(name), err, false)
			pg.vml = append(pg.vml, v)
		}
	}
	for _, v := range pg.vml {
		if p := v[shape]; p != nil {
			return p
		}
	}
	return nil
}

// look gives the picture that the shape of a name in the VML drawing of the
// page shows: what the object or the control sh looks like. member is the
// embedded file it is, if it is one, shown as an icon if icon says so.
func (pg *page) look(sh *props, g *group, shape, member string, icon bool) {
	p := pg.vmlPicture(shape)
	if p == nil {
		return
	}
	if outside.Counts(p.Rel) {
		pg.external++
	}
	sh.alt, sh.cleaned, sh.cut = p.Alt, p.Cleaned, p.Cut
	if p.Hidden {
		sh.reasons |= gofastcore.DisplayHidden
	}
	if !sh.boxed && p.Boxed {
		x, y := p.Box[0], p.Box[1]
		sh.box, sh.boxed = dml.Rect{X0: x, Y0: y, X1: x + p.Box[2], Y1: y + p.Box[3]}, true
	}
	first := len(pg.blocks)
	if pg.picture(sh, g, p.Rel, p.Attribute, member, icon) && pg.role == roleSlide {
		pg.add(sh, first, false)
	}
}

// controls reads the ActiveX controls of the page (p:controls), which
// follow its shapes, for what each looks like: the picture in it, or the
// one of its shape in the VML drawing. The fallback of alternate content
// holds the same controls again, and is read where the choice gives
// nothing.
func (pg *page) controls() {
	s := &pg.s
	if pg.role.notes() || pg.role.paper() {
		s.Skip()
		return
	}
	g := group{m: dml.Identity, top: true}
	choice, mark := -1, 0
	depth := s.Depth()
	for pg.next() != xmlscan.EOF && s.Depth() >= depth {
		if s.Kind() != xmlscan.Start {
			continue
		}
		switch {
		case s.Is(ns.Pres, "control"):
			pg.unit++
			pg.control(&g)
		case s.Is(ns.MC, "Choice"):
			choice, mark = pg.yield(), pg.places.Mark()
		case s.Is(ns.MC, "Fallback"):
			if choice >= 0 && pg.yield() > choice {
				s.Skip()
			} else if choice >= 0 {
				held := pg.places.Again(mark)
				for inside := s.Depth(); pg.next() != xmlscan.EOF && s.Depth() >= inside; {
					if s.Kind() == xmlscan.Start && s.Is(ns.Pres, "control") {
						pg.unit++
						pg.control(&g)
					}
				}
				pg.places.Restore(held)
			}
			choice = -1
		}
	}
}

// control reads the control whose Start token is current.
func (pg *page) control(g *group) {
	s := &pg.s
	id, _ := s.Attr(ns.Rel, "id")
	pg.places.Use(pg.rels, id)
	v, _ := s.Attr(xmlscan.NoSpace, "spid")
	shape, looks := string(v), false
	for depth := s.Depth(); pg.next() != xmlscan.EOF && s.Depth() >= depth; {
		if s.Kind() == xmlscan.Start && s.Is(ns.Pres, "pic") {
			pg.pic(g, "", false)
			looks = true
		}
	}
	if !looks && shape != "" {
		var sh props
		pg.look(&sh, g, shape, "", false)
	}
}

// frame reads a graphic frame (p:graphicFrame): a table, a chart, a
// diagram or an embedded object.
func (pg *page) frame(g *group) {
	s := &pg.s
	var sh props
	defer pg.giveActions(&sh)
	// A master's blocks have their place in the part: the bytes of the
	// shape's element (inPart), before what its actions do.
	shapeFirst := len(pg.blocks)
	from := pg.shapeFrom()
	defer pg.inPart(shapeFirst, from)
	choice := -1
	object := false // it holds an OLE object
	member := ""    // the embedded file it is
	icon := false   // the slide shows it as an icon
	shape := ""     // the name of its shape in the VML drawing
	looks := false  // what it looks like is given with it
	// A fallback read after its choice holds the same object again: it
	// is counted once (outside.Places.Again).
	mark, held, holding := 0, outside.Hold{}, false
	depth := s.Depth()
	for pg.next() != xmlscan.EOF && s.Depth() >= depth {
		if s.Kind() != xmlscan.Start {
			continue
		}
		switch {
		case s.Is(ns.Pres, "nvGraphicFramePr"):
			pg.nonVisual(&sh, false)
		case s.Is(ns.Pres, "xfrm"):
			sh.xfrm = dml.ReadXfrm(s)
		case s.Is(ns.Draw, "tbl"):
			pg.place(&sh, g)
			if pg.role != roleSlide && pg.role != roleNotes && !pg.ownOfSheet(&sh) {
				s.Skip()
				continue
			}
			at := len(pg.blocks)
			pg.table(&sh)
			if len(pg.blocks) > at {
				if pg.role == roleNotes {
					pg.blocks[at].Loc = gofastcore.Location{} // a printed page's places are not the slide's
				}
				pg.add(&sh, at, false)
			}
		case s.Is(ns.Chart, "chart"), s.Is(ns.ChartEx, "chart"):
			pg.chart(&sh, g)
		case s.Is(ns.Diagram, "relIds"):
			pg.diagram(&sh, g)
		case s.Is(ns.Pres, "oleObj"):
			// An object, embedded or linked to a file outside: one
			// place if it is linked. What it looks like follows.
			id, _ := s.Attr(ns.Rel, "id")
			pg.places.Use(pg.rels, id)
			object = true
			if rel, ok := pg.rels[string(id)]; ok && !rel.External {
				member = rel.Target
			}
			if v, ok := s.Attr(xmlscan.NoSpace, "spid"); ok {
				shape = string(v)
			}
			v, _ := s.Attr(xmlscan.NoSpace, "showAsIcon")
			icon = isTrue(v)
		case s.Is(ns.Pres, "pic") && pg.role.notes():
			s.Skip() // what an object looks like: the object is counted
		case s.Is(ns.Pres, "pic"):
			pg.pic(g, member, icon) // what an embedded object looks like on the slide
			looks = true
		case s.Is(ns.MC, "Choice"):
			choice, mark = pg.yield(), pg.places.Mark()
		case s.Is(ns.MC, "Fallback"):
			switch {
			case choice >= 0 && pg.yield() > choice:
				s.Skip()
			case choice >= 0 && !holding:
				held, holding = pg.places.Again(mark), true
			}
			choice = -1
		}
		// Anything else holds one of these.
	}
	if holding {
		pg.places.Restore(held)
	}
	pg.place(&sh, g)
	if object && pg.role.notes() {
		pg.count(unreadNotesObject) // once, in whichever forms it is given
	}
	if !object || looks || shape == "" || pg.role.paper() {
		return
	}
	pg.look(&sh, g, shape, member, icon)
}
