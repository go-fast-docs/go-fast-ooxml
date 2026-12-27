// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package xlsb

import (
	"encoding/binary"
	"math"
	"slices"
	"strings"

	"github.com/go-fast-docs/go-fast-core/clean"
	"github.com/go-fast-docs/go-fast-core/formula"
)

// A formula in a binary part is compiled: a list of tokens (Rgce) in
// reverse Polish order, operands before the operator that takes them,
// and a second list of bytes (RgbExtra) that some tokens take their data
// from. Formula turns it back into the text Excel shows, as an .xlsx
// file holds it, without the "=".

// Book is what a formula refers to outside itself: the workbook's defined
// names, its sheets, the table of sheet references that 3-D references
// index, and its tables.
type Book struct {
	Names  []string // in the workbook's order; a formula numbers them from 1
	Sheets []string
	Links  []Link
	XTI    []formula.XTI

	// Tables gives the workbook's tables by their number (idList). It is
	// called the first time a formula names a table's columns, from any
	// goroutine, and may be nil.
	Tables func() map[uint32]Table
	// Fields are the names of a pivot cache's fields that the formula of
	// one of its calculated fields refers to, in the order it numbers
	// them.
	Fields []string
}

// Link is one entry of the workbook's list of supporting links (SupBook):
// what the 3-D references and the names a formula takes through the links
// are to.
type Link struct {
	Kind formula.LinkKind
	// Book is the number a formula's text gives another workbook, as in
	// [1]Sheet1!A1: the link's place among the workbook's links to other
	// files, from 1.
	Book int
	// Sheets are the sheets of another workbook, and Cleaned what cleaning
	// counted in the name of each (KeepCounts).
	Sheets  []string
	Cleaned []clean.Counts
	// Names are the defined names of another workbook; or, for an add-in,
	// the functions of it that formulas call; or, for the sheet the
	// formula is on, the names it uses (BrtPlaceholderName). A formula
	// numbers them from 1.
	Names []ExternName
}

// ExternName is a name a formula takes through a link.
type ExternName struct {
	Name string
	// Sheet is the sheet of another workbook the name is local to, from 1
	// in the link's Sheets; 0 for a name of the whole workbook.
	Sheet int32
}

// Table is a table of the workbook (a list object): its name as formulas
// write it, and the names of its columns in order, with what cleaning
// counted in each (KeepCounts).
type Table struct {
	Name    string
	Columns []string
	Cleaned []clean.Counts
}

// KeepCounts keeps n, what cleaning counted in the name about to be added
// as the one with index i, in counts, which stays shorter than the names
// where nothing was counted in the last of them.
func KeepCounts(counts []clean.Counts, i int, n clean.Counts) []clean.Counts {
	if n == (clean.Counts{}) {
		return counts
	}
	return append(append(counts, make([]clean.Counts, i-len(counts))...), n)
}

// ExpOf reports whether the formula is only a reference to a shared or
// array formula, and to which.
func ExpOf(rgce, extra []byte) (formula.Exp, bool) {
	if len(rgce) != 5 || rgce[0] != 0x01 || len(extra) < 4 {
		return formula.Exp{}, false
	}
	return formula.Exp{Row: int32(binary.LittleEndian.Uint32(rgce[1:])), Col: int32(binary.LittleEndian.Uint32(extra))}, true
}

// Formula returns the text of a formula, and false if it holds anything
// this package cannot read back: a reference through a DDE or OLE link, a
// table or name the workbook does not have, a what-if table, or a
// function it does not know. Wrong text would be worse than none.
func Formula(rgce, extra []byte, book *Book, at formula.Place) (string, bool) {
	text, _, ok := FormulaCounts(rgce, extra, book, at)
	return text, ok
}

// FormulaCounts is Formula, with what cleaning counted in the names the
// text gives that were cleaned when they were read: those of the sheets of
// other workbooks (Link.Cleaned) and of tables' columns (Table.Cleaned).
// An .xlsx file has them in the formula's text, where each is counted
// with it.
func FormulaCounts(rgce, extra []byte, book *Book, at formula.Place) (string, clean.Counts, bool) {
	p := parser{Tokens: formula.Tokens{B: rgce, Extra: extra}, book: book, at: at}
	text, ok := p.run()
	return text, p.cleaned, ok
}

type parser struct {
	formula.Tokens
	book    *Book
	at      formula.Place
	cleaned clean.Counts // of the names the text gives (FormulaCounts)
}

func (p *parser) xu32() uint32 { return binary.LittleEndian.Uint32(p.TakeExtra(4)) }

// named adds what cleaning counted in the names of a list with the given
// indexes, first and last.
func (p *parser) named(counts []clean.Counts, first, last int) {
	if first < len(counts) {
		p.cleaned.Add(counts[first])
	}
	if last != first && last < len(counts) {
		p.cleaned.Add(counts[last])
	}
}

func (p *parser) run() (string, bool) {
	for len(p.B) > 0 && !p.Bad {
		t := p.U8()
		if t < 0x20 {
			p.base(t)
		} else if t < 0x80 {
			p.classified(t)
		} else {
			p.Bad = true
		}
	}
	return p.Text()
}

// base reads a token below 0x20.
func (p *parser) base(t byte) {
	if p.Common(t, formula.Number) {
		return
	}
	switch t {
	case 0x17: // a string
		n := int(p.U16())
		s := string(formula.AppendUTF16(nil, p.Take(2*n)))
		p.Push(formula.String(s))
	case 0x18: // a token whose next byte says what it is
		switch p.U8() {
		case 0x19:
			p.list()
		case 0x1D: // a field of a pivot cache, in a calculated field's formula
			i := p.U32()
			if uint64(i) >= uint64(len(p.book.Fields)) || p.book.Fields[i] == "" {
				p.Bad = true
				return
			}
			name := p.book.Fields[i]
			if formula.Quoted(name) {
				name = "'" + strings.ReplaceAll(name, "'", "''") + "'"
			}
			p.Push(name)
		default:
			p.Bad = true
		}
	default:
		// A shared or array formula's reference, which ExpOf reads; a
		// what-if table; a table's column by name.
		p.Bad = true
	}
}

func (p *parser) classified(t byte) {
	switch t & 0x1F {
	case 0x00:
		p.array()
	case 0x01: // a function with a fixed number of arguments
		p.Call(false, named)
	case 0x02: // a function with a number of arguments
		p.Call(true, named)
	case 0x03: // a defined name
		p.Push(p.name(int64(p.U32())))
	case 0x04:
		row, col := p.loc()
		p.Push(p.cell(row, col, false))
	case 0x05:
		r0, r1, c0, c1 := p.area()
		p.Push(p.rangeText(r0, r1, c0, c1, false))
	case 0x06: // what an area refers to, worked out ahead (PtgMemArea)
		p.Take(6)
		n := int(int32(p.xu32()))
		p.TakeExtra(16 * n)
	case 0x07, 0x08:
		p.Take(6)
	case 0x09, 0x0E, 0x0F:
		p.Take(2)
	case 0x0A:
		p.Take(6)
		p.Push("#REF!")
	case 0x0B:
		p.Take(12)
		p.Push("#REF!")
	case 0x0C:
		row, col := p.loc()
		p.Push(p.cell(row, col, true))
	case 0x0D:
		r0, r1, c0, c1 := p.area()
		p.Push(p.rangeText(r0, r1, c0, c1, true))
	case 0x19: // a name of another book, or of this one through its links
		_, l := p.link(int(p.U16()))
		i := int64(p.U32())
		if l == nil {
			return
		}
		if l.Kind == formula.LinkSelf {
			p.Push(p.name(i))
			return
		}
		if l.Kind == formula.LinkOther || i < 1 || i > int64(len(l.Names)) || l.Names[i-1].Name == "" {
			p.Bad = true
			return
		}
		n := l.Names[i-1]
		switch {
		case l.Kind != formula.LinkBook:
			// A name the sheet uses, or an add-in's function: as it is.
			p.Push(n.Name)
		case n.Sheet == 0:
			p.Push(formula.BookPrefix(l.Book, nil) + "!" + n.Name)
		case n.Sheet > 0 && int(n.Sheet) <= len(l.Sheets):
			p.named(l.Cleaned, int(n.Sheet)-1, int(n.Sheet)-1)
			p.Push(formula.BookPrefix(l.Book, l.Sheets[n.Sheet-1:n.Sheet]) + "!" + n.Name)
		default:
			p.Bad = true
		}
	case 0x1A:
		sheets := p.sheets()
		row, col := p.loc()
		p.Push(sheets + p.cell(row, col, false))
	case 0x1B:
		sheets := p.sheets()
		r0, r1, c0, c1 := p.area()
		p.Push(sheets + p.rangeText(r0, r1, c0, c1, false))
	case 0x1C:
		sheets := p.sheets()
		p.Take(6)
		p.Push(sheets + "#REF!")
	case 0x1D:
		sheets := p.sheets()
		p.Take(12)
		p.Push(sheets + "#REF!")
	default:
		p.Bad = true
	}
}

func (p *parser) name(i int64) string {
	if i < 1 || i > int64(len(p.book.Names)) || p.book.Names[i-1] == "" {
		p.Bad = true
		return ""
	}
	return p.book.Names[i-1]
}

// loc reads a cell's place (RgceLoc): its row, and its column with two
// flags saying whether each is relative.
func (p *parser) loc() (row, col formula.Ref) {
	r := int32(p.U32())
	c := p.U16()
	return formula.NewRef(r&0xFFFFF, c&0x8000 != 0), formula.NewRef(int32(c&0x3FFF), c&0x4000 != 0)
}

func (p *parser) area() (r0, r1, c0, c1 formula.Ref) {
	a, b := int32(p.U32()), int32(p.U32())
	c, d := p.U16(), p.U16()
	return formula.NewRef(a&0xFFFFF, c&0x8000 != 0), formula.NewRef(b&0xFFFFF, d&0x8000 != 0),
		formula.NewRef(int32(c&0x3FFF), c&0x4000 != 0), formula.NewRef(int32(d&0x3FFF), d&0x4000 != 0)
}

// resolve turns a reference of a shared formula or a name, whose relative
// parts are offsets from where it is used, into a place on the sheet.
func (p *parser) resolve(row, col formula.Ref) (formula.Ref, formula.Ref) {
	if row.Relative {
		off := row.N
		if off > 0x7FFFF {
			off -= 0x100000
		}
		row.N = formula.Wrap(p.at.Row+off, maxRows)
	}
	if col.Relative {
		off := col.N
		if off > 0x1FFF {
			off -= 0x4000
		}
		col.N = formula.Wrap(p.at.Col+off, maxCols)
	}
	return row, col
}

func (p *parser) cell(row, col formula.Ref, offset bool) string {
	if offset {
		row, col = p.resolve(row, col)
	}
	var b [24]byte
	return string(formula.AppendCell(b[:0], row, col))
}

func (p *parser) rangeText(r0, r1, c0, c1 formula.Ref, offset bool) string {
	if offset {
		r0, c0 = p.resolve(r0, c0)
		r1, c1 = p.resolve(r1, c1)
	}
	var b [40]byte
	return string(formula.AppendRange(b[:0], r0, r1, c0, c1, maxRows, maxCols))
}

// The size of a sheet, at whose edges a relative reference wraps round.
const (
	maxRows = 1 << 20
	maxCols = 1 << 14
)

// named gives the name a formula shows for a function called by name: as
// it is.
func named(name string) string { return name }

// sheets reads the sheets a 3-D reference is to, written as its prefix:
// "Sheet1!", "'My sheet'!", "Sheet1:Sheet3!".
func (p *parser) sheets() string {
	x, l := p.link(int(p.U16()))
	if l == nil {
		return ""
	}
	switch l.Kind {
	case formula.LinkSame:
		return ""
	case formula.LinkSelf:
		n := int32(len(p.book.Sheets))
		if x.First < 0 || x.First >= n || x.Last < 0 || x.Last >= n {
			return "#REF!" // a sheet that has been deleted
		}
		return formula.Quote("", formula.SheetSpan(p.book.Sheets, x)) + "!"
	case formula.LinkBook:
		// Another workbook's sheets, by the number of the link: [1]Data!,
		// '[1]My sheet'!, [1]Jan:Mar!.
		n := int32(len(l.Sheets))
		if x.First < 0 || x.First >= n || x.Last < x.First || x.Last >= n {
			p.Bad = true // a sheet it cannot name
			return ""
		}
		p.named(l.Cleaned, int(x.First), int(x.Last))
		return formula.BookPrefix(l.Book, formula.SheetSpan(l.Sheets, x)) + "!"
	}
	p.Bad = true
	return ""
}

// link reads the reference to the table of sheet references that a 3-D
// reference or a name through the links starts with: the entry, and the
// link it is through. The link is nil if there is none.
func (p *parser) link(i int) (formula.XTI, *Link) {
	x, n, ok := formula.Through(p.book.XTI, len(p.book.Links), i)
	if !ok {
		p.Bad = true
		return x, nil
	}
	return x, &p.book.Links[n]
}

// The rows a reference to a table is to (PtgRowType), as its text names
// them; the data rows alone are named by naming none.
var tableRows = map[uint16][]string{
	0x00: nil,
	0x01: {"#All"},
	0x02: {"#Headers"},
	0x04: {"#Data"},
	0x06: {"#Headers", "#Data"},
	0x08: {"#Totals"},
	0x0C: {"#Data", "#Totals"},
	0x10: {"#This Row"},
}

// list reads a reference to a table's rows and columns by their names
// (PtgList): Sales[Amount], Sales[[#Headers],[Amount]], Sales[#All],
// Sales[[Q1]:[Q4]]. A table of another workbook is named in the extra
// bytes, with its columns: [1]!Sales[Amount].
func (p *parser) list() {
	ixti := int(p.U16())
	flags := p.U16()
	id := p.U32()
	c0, c1 := int(p.U16()), int(p.U16())
	if p.Bad {
		return
	}
	if flags&0x1000 != 0 { // invalid: the table or its columns are gone
		p.Push("#REF!")
		return
	}
	var name string
	var cols []string
	rowType := flags >> 2 & 0x1F
	if flags&0x2000 != 0 {
		// Another workbook's table (PtgExtraList).
		_, l := p.link(ixti)
		has := p.TakeExtra(1)[0]
		rowType = binary.LittleEndian.Uint16(p.TakeExtra(2)) & 0x1F
		name = p.extraString()
		if has != 0 {
			p.TakeExtra(2)
			n := int(p.TakeExtra(1)[0])
			if n != 1 && n != 2 {
				p.Bad = true
				return
			}
			for range n {
				p.TakeExtra(3) // whether another follows; reserved
				cols = append(cols, p.extraString())
			}
		}
		if l == nil || l.Kind != formula.LinkBook || name == "" {
			p.Bad = true
			return
		}
		name = formula.BookPrefix(l.Book, nil) + "!" + name
	} else {
		var t Table
		ok := false
		if p.book.Tables != nil {
			t, ok = p.book.Tables()[id]
		}
		if !ok || t.Name == "" {
			p.Bad = true
			return
		}
		name = t.Name
		switch flags & 3 {
		case 0:
		case 1:
			c1 = c0
			fallthrough
		case 2:
			if c0 > c1 || c1 >= len(t.Columns) {
				p.Bad = true
				return
			}
			p.named(t.Cleaned, int(c0), int(c1))
			cols = []string{t.Columns[c0]}
			if c1 != c0 {
				cols = append(cols, t.Columns[c1])
			}
		default:
			p.Bad = true
			return
		}
	}
	rows, ok := tableRows[rowType]
	if !ok || p.Bad {
		p.Bad = true
		return
	}
	if slices.Contains(cols, "") {
		p.Bad = true
		return
	}
	p.Push(name + tableSpec(rows, cols, flags&0x80 != 0, flags&0x100 != 0))
}

// extraString reads a string of the extra bytes: a 16-bit count of UTF-16
// code units, then the units.
func (p *parser) extraString() string {
	n := int(binary.LittleEndian.Uint16(p.TakeExtra(2)))
	return string(formula.AppendUTF16(nil, p.TakeExtra(2*n)))
}

// tableSpec writes what follows a table's name in a reference to it: the
// rows, by their special names, and the columns, one or a range. One
// thing alone needs one pair of brackets, unless it is a column whose name
// has a character that means something in a formula.
func tableSpec(rows, cols []string, bracketSpace, commaSpace bool) string {
	var items []string
	for _, r := range rows {
		items = append(items, "["+r+"]")
	}
	switch len(cols) {
	case 1:
		if len(items) == 0 {
			c := escapeColumn(cols[0])
			if strings.ContainsAny(cols[0], "\t\n\r,:.[]#'\"{}$^&*+=->/</@\\!()%?`;~_") {
				return "[[" + c + "]]"
			}
			return "[" + c + "]"
		}
		items = append(items, "["+escapeColumn(cols[0])+"]")
	case 2:
		items = append(items, "["+escapeColumn(cols[0])+"]:["+escapeColumn(cols[1])+"]")
	}
	if len(items) == 0 {
		return "[]"
	}
	if len(items) == 1 && len(rows) == 1 {
		return items[0]
	}
	sep := ","
	if commaSpace {
		sep = ", "
	}
	inner := strings.Join(items, sep)
	if bracketSpace {
		return "[ " + inner + " ]"
	}
	return "[" + inner + "]"
}

// escapeColumn writes a column's name as a reference holds it, with a
// single quote before each bracket, number sign and single quote.
func escapeColumn(name string) string {
	if !strings.ContainsAny(name, "[]#'") {
		return name
	}
	var b strings.Builder
	for _, r := range name {
		if r == '[' || r == ']' || r == '#' || r == '\'' {
			b.WriteByte('\'')
		}
		b.WriteRune(r)
	}
	return b.String()
}

// array reads an array of constants ({1,2;3,4}), whose values are in the
// extra bytes.
func (p *parser) array() {
	p.Take(14)
	rows, cols := int(int32(p.xu32())), int(int32(p.xu32()))
	if rows <= 0 || cols <= 0 || rows*cols > 1<<16 {
		p.Bad = true
		return
	}
	var b strings.Builder
	b.WriteByte('{')
	for r := 0; r < rows && !p.Bad; r++ {
		if r > 0 {
			b.WriteByte(';')
		}
		for c := 0; c < cols && !p.Bad; c++ {
			if c > 0 {
				b.WriteByte(',')
			}
			switch p.TakeExtra(1)[0] {
			case 0:
				b.WriteString(formula.Number(math.Float64frombits(binary.LittleEndian.Uint64(p.TakeExtra(8)))))
			case 1:
				n := int(binary.LittleEndian.Uint16(p.TakeExtra(2)))
				s := string(formula.AppendUTF16(nil, p.TakeExtra(2*n)))
				b.WriteString(formula.String(s))
			case 2:
				if p.TakeExtra(1)[0] != 0 {
					b.WriteString("TRUE")
				} else {
					b.WriteString("FALSE")
				}
			case 4:
				b.WriteString(formula.ErrorText(p.TakeExtra(1)[0]))
				p.TakeExtra(3)
			default:
				p.Bad = true
			}
			if b.Len() > formula.MaxLen {
				p.Bad = true
			}
		}
	}
	b.WriteByte('}')
	p.Push(b.String())
}
