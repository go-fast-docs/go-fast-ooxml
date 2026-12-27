// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package media

import (
	"bytes"
	"math"
	"strconv"

	"github.com/go-fast-docs/go-fast-core/clean"
	"github.com/go-fast-docs/go-fast-core/picture"
	"github.com/go-fast-docs/go-fast-core/xmlscan"
	"github.com/go-fast-docs/go-fast-ooxml/internal/ns"
	"github.com/go-fast-docs/go-fast-ooxml/internal/opc"
)

// VMLPicture is a picture that a shape of a VML drawing shows. A sheet and
// a slide have such a drawing beside their own (a relationship to a
// vmlDrawing part), in which Office keeps what embedded objects, controls
// and signature lines look like. In a file that Office 2007 wrote nothing
// else names those pictures; later versions name that of an object or a
// control a second time, beside it.
type VMLPicture struct {
	// ID and Shape are the names the shape goes by (id, o:spid): an object
	// names its shape by the second, or where there is none by the first.
	ID, Shape string
	Rel       opc.Rel // the picture
	// Alt is the shape's alternative text, or the title of its picture,
	// and Attribute the name of the attribute it is from.
	Alt, Attribute string
	Cleaned        clean.Counts // what cleaning counted in Alt
	Cut            picture.Cut
	Hidden         bool
	// Row and Col are the cell of a sheet it begins at, from 0, where
	// Anchored says that the shape, or the outermost group it is in, states
	// one (x:Anchor).
	Row, Col int
	Anchored bool
	// Box is where it is on a slide, in points: left, top, width and height,
	// as the style of a shape in no group states them (Boxed).
	Box   [4]float64
	Boxed bool
}

// maxHeld is how many pictures of a group wait for its place; what a group
// has past them states none.
const maxHeld = 1 << 14

// VMLPictures gives each picture of the VML drawing s is at the start of
// whose relationship is in rels, in the order of the drawing. A note on a
// cell is a shape too, and is none of these. The pictures in a group are given
// at its end, as it may state its place after them.
func VMLPictures(s *xmlscan.Scanner, rels map[string]opc.Rel, give func(*VMLPicture)) {
	var cur VMLPicture
	at, hidden := 0, 0 // the depths of the shape that is open, and of the outermost group that is hidden
	found, note := false, false
	group := 0        // the depth of the outermost group
	var in VMLPicture // that group's place
	var held []VMLPicture
	end := func() {
		switch {
		case at == 0 || !found || note:
		case group > 0 && len(held) < maxHeld:
			held = append(held, cur)
		default:
			give(&cur)
		}
		at = 0
	}
	endGroup := func() {
		for i := range held {
			p := &held[i]
			if !p.Anchored {
				p.Row, p.Col, p.Anchored = in.Row, in.Col, in.Anchored
			}
			give(p)
		}
		group, held = 0, held[:0]
	}
	for s.Next() != xmlscan.EOF {
		if s.Kind() == xmlscan.End {
			if s.Depth() < at {
				end()
			}
			if s.Depth() < hidden {
				hidden = 0
			}
			if s.Depth() < group {
				endGroup()
			}
			continue
		}
		if s.Kind() != xmlscan.Start {
			continue
		}
		switch {
		case s.Is(ns.VML, "group"):
			if group == 0 {
				end()
				group, in = s.Depth(), VMLPicture{}
			}
			if v, ok := s.Attr(xmlscan.NoSpace, "style"); ok && hidden == 0 && VMLHidden(v) {
				hidden = s.Depth()
			}
		case s.Is(ns.VML, "shape"), s.Is(ns.VML, "rect"), s.Is(ns.VML, "roundrect"), s.Is(ns.VML, "oval"):
			end()
			at, found, note, cur = s.Depth(), false, false, VMLPicture{Hidden: hidden > 0}
			id, _ := s.Attr(xmlscan.NoSpace, "id")
			shape, _ := s.Attr(ns.Office, "spid")
			cur.ID, cur.Shape = string(id), string(shape)
			if v, ok := s.Attr(xmlscan.NoSpace, "alt"); ok {
				cur.Alt, cur.Cleaned = clean.StringCounts(v, clean.Prose)
				cur.Attribute = AltVML
			}
			if v, ok := s.Attr(xmlscan.NoSpace, "style"); ok {
				cur.Hidden = cur.Hidden || VMLHidden(v)
				if group == 0 {
					cur.Box, cur.Boxed = vmlBox(v)
				}
			}
		case at > 0 && s.Is(ns.VML, "imagedata"):
			id, ok := s.Attr(ns.Office, "relid")
			if !ok {
				id, _ = s.Attr(ns.Rel, "id")
			}
			if cur.Rel, found = rels[string(id)]; !found {
				continue
			}
			cur.Cut = VMLCut(s)
			if v, ok := s.Attr(ns.Office, "title"); ok && cur.Alt == "" {
				cur.Alt, cur.Cleaned = clean.StringCounts(v, clean.Prose)
				cur.Attribute = AltVMLTitle
			}
		case at > 0 && s.Is(ns.Excel2003, "ClientData"):
			v, _ := s.Attr(xmlscan.NoSpace, "ObjectType")
			note = string(v) == "Note"
		case (at > 0 || group > 0) && s.Is(ns.Excel2003, "Anchor"):
			// The column it begins in and how far in, the row, and the same
			// of its end.
			depth := s.Depth()
			if f := bytes.Split(s.AppendText(nil), []byte(",")); len(f) >= 3 {
				col, err1 := strconv.Atoi(string(clean.TrimSpaceBytes(f[0])))
				row, err2 := strconv.Atoi(string(clean.TrimSpaceBytes(f[2])))
				if err1 == nil && err2 == nil && col >= 0 && row >= 0 {
					of := &cur
					if at == 0 {
						if depth != group+2 {
							continue // of a group in the group
						}
						of = &in
					}
					of.Row, of.Col, of.Anchored = row, col, true
				}
			}
		}
	}
	end()
	endGroup()
}

// VMLRels returns the relationships of the VML drawing in the named part
// by their IDs, nil where it shows no picture: the drawing need then not be
// read. Most hold the notes on cells alone.
func VMLRels(pkg *opc.Package, name string) (map[string]opc.Rel, error) {
	if !pkg.Has(opc.RelsName(name)) {
		return nil, nil
	}
	list, err := pkg.Rels(name)
	var rels map[string]opc.Rel
	for _, rel := range list {
		if !ns.IsRel(rel.Type, ns.RelImage) {
			continue
		}
		if rels == nil {
			rels = make(map[string]opc.Rel, len(list))
		}
		rels[rel.ID] = rel
	}
	return rels, err
}

// VMLHidden reports whether the style attribute of a legacy drawing shape
// says it is not shown (visibility:hidden).
func VMLHidden(style []byte) bool {
	hidden := false
	vmlStyle(style, func(name, value []byte) {
		hidden = hidden || bytes.EqualFold(name, []byte("visibility")) && bytes.EqualFold(value, []byte("hidden"))
	})
	return hidden
}

// vmlBox returns the box that a style attribute states, in points, and
// whether it states all four of its numbers in units of length.
func vmlBox(style []byte) (box [4]float64, ok bool) {
	n := 0
	vmlStyle(style, func(name, value []byte) {
		for i, side := range [4]string{"left", "top", "width", "height"} {
			if !bytes.EqualFold(name, []byte(side)) {
				continue
			}
			for _, u := range [5]struct {
				name   string
				points float64
			}{{"pt", 1}, {"in", 72}, {"cm", 72 / 2.54}, {"mm", 72 / 25.4}, {"", 1}} {
				number, found := bytes.CutSuffix(value, []byte(u.name))
				if !found {
					continue
				}
				f, err := strconv.ParseFloat(string(number), 64)
				if err == nil && (u.name != "" || f == 0) && math.Abs(f) < 1e6 {
					box[i] = f * u.points
					n |= 1 << i
				}
				break
			}
		}
	})
	return box, n == 15
}

// vmlStyle gives the name and the value of each declaration of a style
// attribute.
func vmlStyle(style []byte, give func(name, value []byte)) {
	for len(style) > 0 {
		decl := style
		if i := bytes.IndexByte(style, ';'); i >= 0 {
			decl, style = style[:i], style[i+1:]
		} else {
			style = nil
		}
		if name, value, ok := bytes.Cut(decl, []byte(":")); ok {
			give(clean.TrimSpaceBytes(name), clean.TrimSpaceBytes(value))
		}
	}
}

// VMLCut reads what the v:imagedata whose Start token is current cuts off
// its picture: at each side a part of its width or height, as a fraction
// ("0.25"), in 65536ths ("16384f") or as a percentage.
func VMLCut(s *xmlscan.Scanner) picture.Cut {
	part := func(side string) float64 {
		v, ok := s.Attr(xmlscan.NoSpace, side)
		if !ok {
			return 0
		}
		v, of := clean.TrimSpaceBytes(v), 1.0
		if n := len(v); n > 0 && v[n-1] == 'f' {
			v, of = v[:n-1], 65536
		} else if n > 0 && v[n-1] == '%' {
			v, of = v[:n-1], 100
		}
		f, err := strconv.ParseFloat(string(v), 64)
		if err != nil {
			return 0
		}
		return f / of
	}
	return picture.Cut{Left: part("cropleft"), Top: part("croptop"), Right: part("cropright"), Bottom: part("cropbottom")}
}
