// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package sml

import (
	"bytes"
	"sort"
	"strings"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/clean"
	"github.com/go-fast-docs/go-fast-core/grid"
	"github.com/go-fast-docs/go-fast-core/xmlscan"
	"github.com/go-fast-docs/go-fast-ooxml/internal/warn"
)

// choiceList is a drop-down list a sheet declares for some of its cells: a
// data validation of type list.
type choiceList struct {
	ranges  []grid.Rect
	source  string       // the list as written: "\"a,b,c\"", or a reference or formula
	arrow   bool         // the drop-down arrow is shown
	cleaned clean.Counts // what cleaning counted in names the source gives (a binary workbook), beside its text
}

const (
	maxChoiceLists = warn.MaxChoiceLists
	// The ranges of all the lists of a sheet: a list can be for thousands
	// of ranges, as a sheet copied down many times has.
	maxChoiceRanges = warn.MaxChoiceRanges
)

// validationMessage is the text a validation shows: its input message
// when a cell it is for is selected (promptTitle, prompt) and its error
// message when what is typed is refused (errorTitle, error).
type validationMessage struct {
	ranges  []grid.Rect
	texts   [4]string       // in the order of validationAttrs
	cleaned [4]clean.Counts // what cleaning counted in each
}

// validationAttrs are the attributes of a validation that hold text.
var validationAttrs = [...]string{"promptTitle", "prompt", "errorTitle", "error"}

// readValidation reads a dataValidation element, or one of the newer
// kind in extLst, whose list and ranges are elements rather than
// attributes: the text of its messages, of any kind of validation; and
// a list's values: the other kinds of validation offer nothing to choose
// from.
func (sh *sheet) readValidation(s *xmlscan.Scanner) {
	var msg validationMessage
	said := false
	for i, name := range validationAttrs {
		if v, ok := s.Attr(xmlscan.NoSpace, name); ok && len(v) > 0 {
			text, n := trimmedText(nil, v)
			if msg.texts[i], msg.cleaned[i] = clean.TrimSpace(string(text)), n; msg.texts[i] == "" {
				sh.cleaned.Add(n) // nothing is left of it: no block gives it
			}
			said = said || msg.texts[i] != ""
		}
	}
	if said {
		if len(sh.messages) >= maxChoiceLists {
			sh.lost.Add(warn.CapValidationMessages, 1)
			said = false
		} else if b, ok := s.Attr(xmlscan.NoSpace, "sqref"); ok {
			msg.ranges = sh.appendRanges(nil, b)
		}
	}
	typ, _ := s.Attr(xmlscan.NoSpace, "type")
	if string(typ) != "list" {
		if said {
			// The newer kind keeps its ranges in an element.
			depth := s.Depth()
			for s.Next() != xmlscan.EOF && s.Depth() >= depth {
				if s.Kind() == xmlscan.Start && string(s.Local()) == "sqref" {
					sh.raw = s.AppendText(sh.raw[:0])
					msg.ranges = sh.appendRanges(msg.ranges, sh.raw)
				}
			}
			if len(msg.ranges) > 0 {
				sh.messages = append(sh.messages, msg)
			}
		} else {
			s.Skip()
		}
		return
	}
	if said {
		defer func() {
			if len(msg.ranges) > 0 {
				sh.messages = append(sh.messages, msg)
			}
		}()
	}
	if len(sh.lists) >= maxChoiceLists {
		sh.lost.Add(warn.CapChoiceLists, 1)
		s.Skip()
		return
	}
	// showDropDown="1" means, against its name, that the arrow is hidden.
	v := choiceList{arrow: true}
	if b, ok := s.Attr(xmlscan.NoSpace, "showDropDown"); ok && isTrue(b) {
		v.arrow = false
	}
	if b, ok := s.Attr(xmlscan.NoSpace, "sqref"); ok {
		v.ranges = sh.appendRanges(v.ranges, b)
	}
	depth := s.Depth()
	for s.Next() != xmlscan.EOF && s.Depth() >= depth {
		if s.Kind() != xmlscan.Start {
			continue
		}
		switch string(s.Local()) {
		case "formula1":
			// The older kind holds the text here; the newer an xm:f.
			sh.raw = s.AppendText(sh.raw[:0])
			if f := clean.TrimSpaceBytes(sh.raw); len(f) > 0 {
				v.source = string(f)
			}
		case "f":
			sh.raw = s.AppendText(sh.raw[:0])
			v.source = string(clean.TrimSpaceBytes(sh.raw))
		case "sqref":
			sh.raw = s.AppendText(sh.raw[:0])
			v.ranges = sh.appendRanges(v.ranges, sh.raw)
			if said {
				msg.ranges = sh.appendRanges(msg.ranges, sh.raw)
			}
		}
	}
	if v.source != "" && len(v.ranges) > 0 {
		sh.lists = append(sh.lists, v)
	}
}

// appendRanges adds the ranges of a list such as "A1:B9 D4", split at
// white space of text not yet cleaned (clean.IsSpace: a U+0085 is text).
func (sh *sheet) appendRanges(dst []grid.Rect, sqref []byte) []grid.Rect {
	for _, ref := range bytes.FieldsFunc(sqref, clean.IsSpace) {
		if sh.listRanges >= maxChoiceRanges {
			sh.lost.Add(warn.CapChoiceRanges, 1)
			continue
		}
		if r, ok := parseRange(ref); ok {
			dst = append(dst, r)
			sh.listRanges++
		}
	}
	return dst
}

// choices returns the sheet's drop-down lists as note blocks, each at the
// first cell it is for. A list written out in the file ("a,b,c") gives its
// values, one per line; one taken from cells or worked out by a formula
// gives the formula, since those values are in the text where the cells
// are. A list whose arrow the file hides, or whose cells are all in
// hidden rows or columns, is declared hidden. A validation's messages
// are attribute notes at its cells, declared hidden where those cells
// all are.
func (sh *sheet) choices() []grid.Placed {
	var out []grid.Placed
	var cols []grid.Span
	if len(sh.lists) > 0 {
		cols = mergedSpans(sh.g.HiddenCols)
	}
	for i := range sh.lists {
		v := &sh.lists[i]
		text, n := listText(sh.out[:0], v.source)
		n.Add(v.cleaned)
		sh.out = text
		if len(text) == 0 {
			sh.cleaned.Add(n) // nothing is left of it: no block gives it
			continue
		}
		var where strings.Builder
		for k, r := range v.ranges {
			if k > 0 {
				where.WriteByte(' ')
			}
			if r.R0 == r.R1 && r.C0 == r.C1 {
				where.WriteString(grid.CellName(r.R0, r.C0))
			} else {
				where.WriteString(grid.RangeName(r))
			}
		}
		if !sh.g.Room.Take(gofastcore.BlockCost + len(text) + where.Len()) {
			if sh.g.Cut == "" {
				sh.g.Cut = gofastcore.TextLimitMessage("")
			}
			break
		}
		sh.cleaned.Add(n)
		b := gofastcore.Block{Kind: gofastcore.KindNote, Text: string(text), Attrs: map[string]string{gofastcore.AttrNoteType: gofastcore.NoteChoices}}
		b.Loc.Range = where.String()
		if !v.arrow || sh.allHidden(v.ranges, cols) {
			b.SetDisplayWhole(gofastcore.DisplayHidden)
		}
		first := v.ranges[0]
		for _, r := range v.ranges[1:] {
			if r.R0 < first.R0 || r.R0 == first.R0 && r.C0 < first.C0 {
				first = r
			}
		}
		out = append(out, grid.Placed{Row: first.R0, Col: first.C0, Block: b})
	}
	sh.lists = nil
	// The messages of validations: an attribute note for each text, at
	// the cells it is for, its attribute's name in Attrs["attribute"].
	// It carries what the file declares for those cells, as the list of
	// a validation does: declared hidden where they are all in hidden
	// rows or columns.
	if len(sh.messages) > 0 && cols == nil {
		cols = mergedSpans(sh.g.HiddenCols)
	}
	for _, m := range sh.messages {
		where := rangesName(m.ranges)
		first := firstOf(m.ranges)
		unseen := sh.allHidden(m.ranges, cols)
		for i, text := range m.texts {
			if text == "" {
				continue
			}
			if !sh.g.Room.Take(gofastcore.BlockCost + len(text) + len(where)) {
				if sh.g.Cut == "" {
					sh.g.Cut = gofastcore.TextLimitMessage("")
				}
				sh.messages = nil
				return out
			}
			sh.cleaned.Add(m.cleaned[i])
			b := gofastcore.Block{Kind: gofastcore.KindNote, Text: text,
				Attrs: map[string]string{gofastcore.AttrNoteType: gofastcore.NoteAttribute, "attribute": validationAttrs[i]}}
			b.Loc.Range = where
			if unseen {
				b.SetDisplayWhole(gofastcore.DisplayHidden)
			}
			out = append(out, grid.Placed{Row: first.R0, Col: first.C0, Block: b})
		}
	}
	sh.messages = nil
	return out
}

// rangesName writes ranges as a sheet does: a cell by its name, a range
// as two, separated by spaces.
func rangesName(ranges []grid.Rect) string {
	var where strings.Builder
	for k, r := range ranges {
		if k > 0 {
			where.WriteByte(' ')
		}
		if r.R0 == r.R1 && r.C0 == r.C1 {
			where.WriteString(grid.CellName(r.R0, r.C0))
		} else {
			where.WriteString(grid.RangeName(r))
		}
	}
	return where.String()
}

// firstOf returns the range that begins first, row by row.
func firstOf(ranges []grid.Rect) grid.Rect {
	first := ranges[0]
	for _, r := range ranges[1:] {
		if r.R0 < first.R0 || r.R0 == first.R0 && r.C0 < first.C0 {
			first = r
		}
	}
	return first
}

// listText writes the values of a list. The file writes a list of values
// as a string between quotes, the values separated by commas, a quote
// inside doubled; the commas cannot be escaped. Anything else is a
// reference or a formula, written with its "=".
func listText(dst []byte, source string) ([]byte, clean.Counts) {
	var counts clean.Counts
	if len(source) < 2 || source[0] != '"' || source[len(source)-1] != '"' || strings.Contains(strings.ReplaceAll(source[1:len(source)-1], `""`, ""), `"`) {
		dst = append(dst, '=')
		start := len(dst)
		dst, counts = trimmedText(dst, []byte(source))
		if len(dst) == start {
			return dst[:0], counts
		}
		return dst, counts
	}
	inner := strings.ReplaceAll(source[1:len(source)-1], `""`, `"`)
	start := len(dst)
	for value := range strings.SplitSeq(inner, ",") {
		at := len(dst)
		if at > start {
			dst = append(dst, '\n')
		}
		mark := len(dst)
		var n clean.Counts
		dst, n = trimmedText(dst, []byte(value))
		counts.Add(n)
		// A value is one line: the file cannot hold a line break in a
		// value of a list, and one that did would read as two values.
		for j := mark; j < len(dst); j++ {
			if dst[j] == '\n' || dst[j] == '\t' {
				dst[j] = ' '
			}
		}
		if len(dst) == mark {
			dst = dst[:at] // an empty value offers nothing
		}
	}
	return dst, counts
}

// allHidden reports whether every cell of the ranges is in a hidden row or
// a hidden column. cols is the hidden columns, merged and in order.
func (sh *sheet) allHidden(ranges []grid.Rect, cols []grid.Span) bool {
	for _, r := range ranges {
		if !rowsHidden(sh.g.HiddenRows, r.R0, r.R1) && !colsHidden(cols, r.C0, r.C1) {
			return false
		}
	}
	return true
}

// rowsHidden reports whether rows lo to hi are all in rows, which is in
// order with no row twice.
func rowsHidden(rows []int32, lo, hi int32) bool {
	i := sort.Search(len(rows), func(i int) bool { return rows[i] >= lo })
	j := i + int(hi-lo)
	return j < len(rows) && rows[i] == lo && rows[j] == hi
}

// colsHidden reports whether columns lo to hi are all in one of spans,
// which are in order and do not touch.
func colsHidden(spans []grid.Span, lo, hi int32) bool {
	i := sort.Search(len(spans), func(i int) bool { return spans[i].Hi >= lo })
	return i < len(spans) && spans[i].Lo <= lo && spans[i].Hi >= hi
}

// mergedSpans returns the spans in order, those that overlap or touch
// made one.
func mergedSpans(spans []grid.Span) []grid.Span {
	out := append([]grid.Span(nil), spans...)
	sort.Slice(out, func(i, j int) bool { return out[i].Lo < out[j].Lo })
	n := 0
	for _, s := range out {
		if n > 0 && s.Lo <= out[n-1].Hi+1 {
			out[n-1].Hi = max(out[n-1].Hi, s.Hi)
			continue
		}
		out[n] = s
		n++
	}
	return out[:n]
}
