package sml

import (
	"sort"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/charset"
	"github.com/go-fast-docs/go-fast-core/clean"
	"github.com/go-fast-docs/go-fast-core/xmlscan"
	"github.com/go-fast-docs/go-fast-ooxml/internal/formula"
	"github.com/go-fast-docs/go-fast-ooxml/internal/ns"
	"github.com/go-fast-docs/go-fast-ooxml/internal/warn"
)

// What a cell holds besides what it shows (gofastcore.CellDetail): with
// Options.Cells its formula, and the type and stored value of what it
// holds; with Options.Spans where it links to.

// pos is the place of a cell on its sheet.
type pos struct{ row, col int32 }

// detail is what a cell holds besides its text, before its table is made.
// The details of a sheet are kept in the order of its cells, and found by
// their place.
type detail struct {
	at             pos
	formula, value string
	typ            gofastcore.CellType
	// blank marks the detail of a cell that shows nothing (a formula
	// whose result is the empty string or that has none, a number its
	// format shows as nothing): no cell has it. The table whose
	// rectangle takes in its place gives its entry, with no text.
	blank bool
	// table is the number of that table, 0 while none has it
	// (claimBlanks).
	table int32
	read  int32 // what cleaning counted in its formula (readCounted), or 0
}

// sharedFormula is the first cell of a shared formula: its formula, and
// where it is, from which the formulas of the other cells are moved.
type sharedFormula struct {
	text     string
	row, col int32
	cleaned  counts32 // what cleaning counted in it, in each cell that has it
}

// Bounds on what a sheet keeps of formulas.
const (
	maxFormula = warn.MaxFormula // Excel's own limit is 8,192 characters
	maxShared  = warn.MaxSharedFormulas
	maxLinks   = warn.MaxLinks
	// A link over a range of more cells than this is kept as a range
	// and looked up, not spread over its cells.
	linkSpread = 1 << 12
)

// formulaOf reads the formula of the cell at row, col (the f element
// whose Start token is current) as Excel shows it, without "=".
func (sh *sheet) formulaOf(s *xmlscan.Scanner, row, col int32) string {
	// Told apart now: the text is read below, and a view of the scanner
	// lasts only until the next token.
	t, _ := s.Attr(xmlscan.NoSpace, "t")
	isShared, isTable := string(t) == "shared", string(t) == "dataTable"
	si, shared := intAttr(s, "si")
	_, master := s.Attr(xmlscan.NoSpace, "ref")
	var r1, r2 string
	var twoD, rowInput bool
	if isTable {
		if v, ok := s.Attr(xmlscan.NoSpace, "r1"); ok {
			r1 = sh.lost.Label(string(v))
		}
		if v, ok := s.Attr(xmlscan.NoSpace, "r2"); ok {
			r2 = sh.lost.Label(string(v))
		}
		v, _ := s.Attr(xmlscan.NoSpace, "dt2D")
		twoD = isTrue(v)
		v, _ = s.Attr(xmlscan.NoSpace, "dtr")
		rowInput = isTrue(v)
	}
	sh.fbuf = s.AppendText(sh.fbuf[:0])
	text := sh.formulaCounted(verbatim(sh.fbuf, &sh.lost))
	switch {
	case isShared:
		if !shared {
			return text
		}
		if master && text != "" {
			if sh.shared == nil {
				sh.shared = map[int]sharedFormula{}
			}
			if len(sh.shared) < maxShared {
				sh.shared[si] = sharedFormula{text, row, col, sh.countsOf(sh.formulaRead)}
			} else {
				sh.lost.Add(warn.CapSharedFormulas, 1)
			}
			return text
		}
		if m, ok := sh.shared[si]; ok {
			sh.formulaRead = sh.readCounted(m.cleaned.counts())
			return formula.Shift(m.text, int(row-m.row), int(col-m.col))
		}
		return text
	case isTable:
		// A what-if table: Excel shows it as {=TABLE(row input, column
		// input)}.
		switch {
		case twoD:
			return "TABLE(" + r1 + "," + r2 + ")"
		case rowInput:
			return "TABLE(" + r1 + ",)"
		default:
			return "TABLE(," + r1 + ")"
		}
	}
	return text
}

// verbatim makes formula text fit for the output: of bounded length, and
// cleaned as code is by the conventions every text of the series follows
// (clean.Verbatim: valid UTF-8, no control characters but line breaks
// and tabs, a code point from U+0080 to U+009F read as the windows-1252
// character of its value); nothing else is changed, and nothing is
// trimmed. What cleaning counted is returned, to be counted where the
// formula is given.
//
// The bound is on what is given. The text is cut to it where a character
// starts, so that the cut makes no character U+FFFD and counts none as
// not UTF-8; and cleaning can make text longer than it was read (a code
// point from U+0080 to U+009F, two bytes, read as a windows-1252
// character of three), so what is past the bound after cleaning is cut
// too (warn.CleanBounded), and what cleaning did is counted of the text
// given. A formula cut is counted once.
func verbatim(b []byte, lost *warn.Lost) (string, clean.Counts) {
	cut := len(b) > maxFormula
	if cut {
		b = charset.CutUTF8(b, maxFormula)
	}
	s, n, over := warn.CleanBounded(b, clean.Verbatim, maxFormula)
	if cut || over > 0 {
		lost.Add(warn.CapFormula, 1)
	}
	return s, n
}

// formulaCounted returns f, the formula of the cell being read, and keeps
// what cleaning counted in it as sh.formulaRead, for its detail.
func (sh *sheet) formulaCounted(f string, n clean.Counts) string {
	sh.formulaRead = sh.readCounted(n)
	if f == "" {
		sh.giveRead(sh.formulaRead) // nothing is left of it: no block gives it
	}
	return f
}

// keepDetail records what a cell just added holds besides its text, if
// there is anything: its formula, and the type of what it holds with the
// value where the text does not show it in full. What it keeps is counted
// in sh.pending.
func (sh *sheet) keepDetail(c *cell, typ byte, raw []byte, f string, date bool) {
	d := detail{at: pos{c.row, c.col}, formula: f}
	if f != "" {
		d.read = sh.formulaRead
	}
	switch typ {
	case 'n':
		d.typ = gofastcore.CellNumber
		if date {
			d.typ = gofastcore.CellDate
		}
		if v := clean.TrimSpaceBytes(raw); string(v) != c.text {
			d.value = sh.lost.Label(string(v))
		}
	case 'd':
		d.typ = gofastcore.CellDate
		if v := clean.TrimSpaceBytes(raw); string(v) != c.text {
			d.value = sh.lost.Label(string(v))
		}
	case 'b':
		d.typ = gofastcore.CellBool
	case 'e':
		d.typ = gofastcore.CellError
	case 0:
		// A formula stored without a result: no value, so no type.
		if f == "" {
			return
		}
	default:
		if f == "" {
			return // text, as shown
		}
		d.typ = gofastcore.CellText
	}
	if n := len(sh.details); n > 0 && !before(sh.details[n-1].at, d.at) {
		sh.detailsUnsorted = true
	}
	sh.details = append(sh.details, d)
	sh.rowDetails++
	// What the cell's entry will take from the text budget when its
	// table is made (detailBytes), counted now with its text: a formula
	// shared by many cells is a new string for each, and reading stops
	// once there could be no room for them (rowDone).
	sh.pending += int64(gofastcore.DetailCost + len(d.formula) + len(d.value))
}

// keepBlankDetail records, with Options.Cells, what a cell that shows
// nothing holds: its formula, and the type and value of what it stores;
// typ is 0 for a formula stored without a result. The cell is not among
// the cells (blankDetails); its row is charged for it as for a cell
// (rowDone).
func (sh *sheet) keepBlankDetail(row, col int32, typ byte, raw []byte, f string, date bool) {
	n := len(sh.details)
	sh.keepDetail(&cell{row: row, col: col}, typ, raw, f, date)
	if len(sh.details) > n {
		sh.details[n].blank = true
		sh.blanks++
		sh.rowBlanks++
	}
}

// claimBlanks makes the entries of the cells that show nothing in r that
// are no table's yet those of the table with the given number, from 1.
// The details are sorted.
func (sh *sheet) claimBlanks(r rect, table int32) {
	if sh.blanks == 0 {
		return
	}
	for i := sh.detailFrom(r); i < len(sh.details) && sh.details[i].at.row <= r.r1; i++ {
		if d := &sh.details[i]; d.blank && d.table == 0 && d.at.col >= r.c0 && d.at.col <= r.c1 {
			d.table = table
		}
	}
}

// detailFrom is the first of the details at or after the first cell of r.
func (sh *sheet) detailFrom(r rect) int {
	from := pos{r.r0, r.c0}
	return sort.Search(len(sh.details), func(i int) bool { return !before(sh.details[i].at, from) })
}

// blankDetails appends to dst the entries in the rows and columns of r of
// the cells that show nothing and are of the table with the given number,
// in order, placed from r's first cell, and returns what they take from
// the text budget. give says that a block gives them: they are counted
// then. The details are sorted.
func (sh *sheet) blankDetails(dst []gofastcore.CellDetail, r rect, table int32, give bool) ([]gofastcore.CellDetail, int64) {
	if sh.blanks == 0 {
		return dst, 0
	}
	var bytes int64
	for i := sh.detailFrom(r); i < len(sh.details) && sh.details[i].at.row <= r.r1; i++ {
		d := &sh.details[i]
		if !d.blank || d.table != table || d.at.col < r.c0 || d.at.col > r.c1 {
			continue
		}
		if give {
			sh.giveRead(d.read)
		}
		e, _, _ := sh.cellDetail(&cell{row: d.at.row, col: d.at.col}, int(d.at.row-r.r0), int(d.at.col-r.c0)) // with its link
		dst = append(dst, e)
		bytes += int64(gofastcore.DetailCost + len(e.Href) + len(e.Formula) + len(e.Value))
	}
	return dst, bytes
}

func before(a, b pos) bool { return a.row < b.row || a.row == b.row && a.col < b.col }

// sortDetails puts the details in the order of the cells, as order does
// the cells, keeping the first of a cell given twice: the first of a
// cell that shows something, where one of them shows nothing.
func (sh *sheet) sortDetails() {
	if !sh.detailsUnsorted {
		return
	}
	sort.SliceStable(sh.details, func(i, j int) bool { return before(sh.details[i].at, sh.details[j].at) })
	kept := sh.details[:0]
	for i := range sh.details {
		d := sh.details[i]
		if n := len(kept); n > 0 && kept[n-1].at == d.at {
			if kept[n-1].blank {
				sh.blanks--
				if !d.blank {
					kept[n-1] = d
				}
			} else if d.blank {
				sh.blanks--
			}
			continue
		}
		kept = append(kept, d)
	}
	sh.details, sh.detailsUnsorted = kept, false
}

// blanksApart drops the detail of a cell that shows nothing where a cell
// that shows something is at the same place, in a file that gives a cell
// twice: the cell that shows something is the one read, as without
// Options.Cells, with its own entry if it has one, and a place has one
// entry at most. The cells and the details are sorted.
func (sh *sheet) blanksApart() {
	if sh.blanks == 0 || len(sh.cells) == 0 {
		return
	}
	kept := sh.details[:0]
	j := 0
	for i := range sh.details {
		d := sh.details[i]
		if d.blank {
			for j < len(sh.cells) && before(pos{sh.cells[j].row, sh.cells[j].col}, d.at) {
				j++
			}
			if j < len(sh.cells) && sh.cells[j].row == d.at.row && sh.cells[j].col == d.at.col {
				sh.blanks--
				continue
			}
		}
		kept = append(kept, d)
	}
	sh.details = kept
}

// detailOf returns the detail of the cell at p, or nil.
func (sh *sheet) detailOf(p pos) *detail {
	i := sort.Search(len(sh.details), func(i int) bool { return !before(sh.details[i].at, p) })
	if i < len(sh.details) && sh.details[i].at == p {
		return &sh.details[i]
	}
	return nil
}

// link is a hyperlink of a range of cells.
type link struct {
	at   rect
	href string
}

// readLinks reads hyperlinks: where each range of cells links to, an
// address outside the file or a place in the workbook.
func (sh *sheet) readLinks(s *xmlscan.Scanner) {
	depth := s.Depth()
	for s.Next() != xmlscan.EOF && s.Depth() >= depth {
		if s.Kind() != xmlscan.Start || !s.Is(ns.Sheet, "hyperlink") {
			continue
		}
		if len(sh.links)+len(sh.linkAt) >= maxLinks {
			sh.lost.Add(warn.CapLinks, 1)
			continue
		}
		ref, ok := s.Attr(xmlscan.NoSpace, "ref")
		if !ok {
			continue
		}
		at, ok := parseRange(ref)
		if !ok {
			continue
		}
		href := ""
		if id, ok := s.Attr(ns.Rel, "id"); ok {
			if rel, found := sh.rels[string(id)]; found && rel.External {
				href = rel.Target // cleaned when the relationships were read
			}
		}
		if v, ok := s.Attr(xmlscan.NoSpace, "location"); ok && href == "" && len(v) > 0 {
			href = "#" + sh.lost.Address(string(v))
		}
		sh.addLink(at, href)
	}
}

// addLink records that the cells of at link to href.
func (sh *sheet) addLink(at rect, href string) {
	if href == "" {
		return
	}
	if n := int64(at.r1-at.r0+1) * int64(at.c1-at.c0+1); n > linkSpread {
		sh.links = append(sh.links, link{at, href})
		return
	}
	if sh.linkAt == nil {
		sh.linkAt = map[pos]string{}
	}
	// A cell given two links has the later: the one a file adds after
	// another is the one it means.
	for r := at.r0; r <= at.r1; r++ {
		for c := at.c0; c <= at.c1; c++ {
			sh.linkAt[pos{r, c}] = href
		}
	}
}

// hrefOf returns where the cell at row, col links to, or "".
func (sh *sheet) hrefOf(row, col int32) string {
	if h, ok := sh.linkAt[pos{row, col}]; ok {
		return h
	}
	for i := len(sh.links) - 1; i >= 0; i-- {
		if l := &sh.links[i]; row >= l.at.r0 && row <= l.at.r1 && col >= l.at.c0 && col <= l.at.c1 {
			return l.href
		}
	}
	return ""
}

// cellDetail returns the entry of Table.Cells for the cell c, placed at
// r, c of its table, what cleaning counted in its formula (giveRead), and
// whether it has an entry.
func (sh *sheet) cellDetail(c *cell, r, col int) (out gofastcore.CellDetail, read int32, ok bool) {
	out = gofastcore.CellDetail{Row: r, Col: col}
	if sh.wb.opts.Spans && (sh.linkAt != nil || sh.links != nil) {
		out.Href = sh.hrefOf(c.row, c.col)
	}
	if d := sh.detailOf(pos{c.row, c.col}); d != nil {
		out.Formula, out.Type, out.Value, read = d.formula, d.typ, d.value, d.read
	}
	return out, read, out.Href != "" || out.Formula != "" || out.Type != gofastcore.CellUnset
}

// detailBytes is what the entry of a cell takes from the text budget
// (gofastcore.DetailCost and its strings), and whether it has one.
func (sh *sheet) detailBytes(c *cell) (int64, bool) {
	if len(sh.details) == 0 && sh.linkAt == nil && sh.links == nil {
		return 0, false
	}
	d, _, ok := sh.cellDetail(c, 0, 0)
	if !ok {
		return 0, false
	}
	return int64(gofastcore.DetailCost + len(d.Href) + len(d.Formula) + len(d.Value)), true
}
