package sml

import (
	"cmp"
	"math"
	"slices"
	"sort"

	"github.com/go-fast-docs/go-fast-core"
)

// A sheet is a grid with no end, and what a person sees on it as "a
// table" is a block of filled cells with empty rows and columns around
// it. This file finds those blocks.
//
// A table the workbook declares is taken as declared. The cells left over
// are cut along empty rows, each piece along empty columns, and so on:
// a region is a rectangle with no empty row or column across it. The
// boundaries found this way are a reading of the layout, not something
// the file states, and such tables are marked as inferred.

// group is a set of cells in reading order: a run of the sheet's cells,
// or a list of their positions.
type group struct {
	lo, hi int
	list   []int32
}

func (g group) len() int {
	if g.list != nil {
		return len(g.list)
	}
	return g.hi - g.lo
}

func (g group) index(i int) int {
	if g.list != nil {
		return int(g.list[i])
	}
	return g.lo + i
}

func (g group) slice(from, to int) group {
	if g.list != nil {
		return group{list: g.list[from:to:to]}
	}
	return group{lo: g.lo + from, hi: g.lo + to}
}

// Limits on what a region may become.
const (
	// maxCuts is how many times a piece is cut again. Layouts people make
	// need two or three; the bound keeps a contrived one from costing
	// more than a fixed number of passes over the cells.
	maxCuts = 8
)

// placed is a block with the cell it sits at, by which the blocks of a
// sheet are put in order.
type placed struct {
	row, col int32
	// cut is the rows of a table that lost rows to the text limit; open
	// the rows read of a table the reading of the sheet stopped in, at
	// that limit. Zero for any other block.
	cut, open int
	// A table's last row and column: the cells it covers, from row, col.
	r1, c1 int32
	seq    int
	block  gofastcore.Block
}

// builder turns the cells of a sheet into table blocks, in two steps. The
// tables are found first, in an order of their own (find): the cells of
// each, and its rectangle. They are then written in the order of their
// places on the sheet, which is that of their blocks, each row by row
// from the text budget (write, table). So where the budget ends, the
// tables before that place are given whole, the one it ends in with its
// first rows, and those after it not at all.
type builder struct {
	sh    *sheet
	cells []cell // the cells being divided: the sheet's, or empty ones (alone)
	plans []plan
	empty []cell                  // the empty cells of the tables of cells that show nothing (alone)
	out   []placed                // the tables of cells that show something
	lone  []placed                // those of cells that show nothing
	owner []int32                 // for each cell, the table it went into plus one; kept only if the sheet has merged cells
	rects []rect                  // the rectangle of each table of out
	occ   []bool                  // scratch: which columns of a piece are occupied
	ids   []int32                 // scratch: the column group of each column
	full  bool                    // the text budget ran out: no more tables are written
	blank []gofastcore.CellDetail // scratch: the entries of cells that show nothing
}

// plan is a table found and not yet written.
type plan struct {
	g        group
	at       rect
	number   int32 // its place among the tables found, from 1
	declared int32 // the declared table it is, plus one; 0 for one that is inferred
	nothing  bool  // its cells show nothing (alone)
	split    bool  // the first of those sparse made of a region
}

// regions returns the sheet's cells as table blocks, those of cells that
// show something first (shown).
func (sh *sheet) regions(declared []declaredTable) []placed {
	b := &builder{sh: sh, cells: sh.cells}
	n := len(sh.cells)
	if len(sh.merges) > 0 {
		b.owner = make([]int32, n)
	}
	rest := group{lo: 0, hi: n}
	if len(declared) > 0 {
		taken := make([]bool, n)
		any := false
		// Tables do not overlap, so finding their cells is one pass over
		// the sheet in all. A file that declares many tables over the
		// same rows would make it many passes; past a few, the rest of
		// its tables are not taken as declared.
		effort := 8*n + 1<<16
		for k, t := range declared {
			// The cells inside the table's rectangle that no earlier
			// table has.
			lo := sort.Search(n, func(i int) bool { return sh.cells[i].row >= t.at.r0 })
			var list []int32
			if effort < 0 {
				break
			}
			for i := lo; i < n && sh.cells[i].row <= t.at.r1; i++ {
				effort--
				if c := &sh.cells[i]; c.col >= t.at.c0 && c.col <= t.at.c1 && !taken[i] {
					list = append(list, int32(i))
				}
			}
			if len(list) == 0 {
				continue
			}
			if b.find(group{list: list}, &t.at, int32(k)+1) {
				for _, i := range list {
					taken[i] = true
				}
				any = true
			}
		}
		if any {
			var list []int32
			for i := range taken {
				if !taken[i] {
					list = append(list, int32(i))
				}
			}
			rest = group{list: list}
			if list == nil {
				rest = group{}
			}
		}
	}

	b.infer(rest)
	if sh.blanks > 0 {
		b.alone()
	}
	b.write(declared)
	b.merges()
	sh.shown, sh.nothing = len(b.out), len(b.lone)
	b.out = append(b.out, b.lone...)
	if last := sh.lastKept - 1; sh.textStop && last >= 0 {
		// The reading of the rows stopped at the text limit: a table the
		// last row kept is in may go on in the rows that were not read.
		for i := range b.out {
			if p := &b.out[i]; p.cut == 0 && p.row <= last && p.r1 >= last {
				p.open = int(last-p.row) + 1
			}
		}
	}
	return b.out
}

// infer cuts the cells of g into tables, along empty rows and columns.
func (b *builder) infer(g group) {
	type item struct {
		g     group
		depth int
	}
	work := []item{{g, 0}}
	var pieces []group
	for len(work) > 0 {
		it := work[len(work)-1]
		work = work[:len(work)-1]
		if it.g.len() == 0 {
			continue
		}
		var changed bool
		pieces, changed = b.cut(it.g, pieces[:0])
		for _, p := range pieces {
			if changed && it.depth+1 < maxCuts {
				work = append(work, item{p, it.depth + 1})
			} else if !b.find(p, nil, 0) {
				b.sparse(p)
			}
		}
	}
}

// alone finds the tables of the cells that show nothing but have an entry
// (with Options.Cells: a formula whose result is empty or that has none, a
// number its format shows as nothing) and lie outside every table: tables
// of empty cells with those entries, found among themselves as the tables
// of the cells that show something are, so that what the cells hold is
// not lost and the other tables are as they would be without them.
func (b *builder) alone() {
	for i := range b.sh.details {
		if d := &b.sh.details[i]; d.blank && d.table == 0 {
			b.empty = append(b.empty, cell{row: d.at.row, col: d.at.col})
		}
	}
	if len(b.empty) == 0 {
		return
	}
	// The entries are in the order of their places: so are these cells.
	b.cells = b.empty
	b.infer(group{lo: 0, hi: len(b.empty)})
}

// find finds the table of a group of cells, to be written in its turn
// (write). at is the rectangle of a declared table, and declared its
// number, from 1; nil takes the rectangle the cells span. It reports
// false, having found none, if the rectangle is so much larger than the
// cells in it that filling it would cost memory out of proportion.
//
// The entries of the cells that show nothing in the rectangle are the
// table's, but for those of a table found before it.
func (b *builder) find(g group, at *rect, declared int32) bool {
	cells := b.cells
	n := g.len()
	var r rect
	if at != nil {
		r = *at
	} else {
		r = rect{r0: cells[g.index(0)].row, r1: cells[g.index(n-1)].row, c0: maxCols, c1: -1}
		for i := 0; i < n; i++ {
			c := cells[g.index(i)].col
			r.c0, r.c1 = min(r.c0, c), max(r.c1, c)
		}
	}
	rows, cols := int64(r.r1-r.r0+1), int64(r.c1-r.c0+1)
	if rows*cols > 16*int64(n)+4096 {
		return false
	}
	number := int32(len(b.plans) + 1)
	b.plans = append(b.plans, plan{g: g, at: r, number: number, declared: declared, nothing: b.empty != nil})
	b.sh.claimBlanks(r, number)
	return true
}

// write writes the tables found, in the order of their places: by first
// row and then by first column, as their blocks are put in order
// (arrange). Of two at one place, the one found first comes first.
func (b *builder) write(declared []declaredTable) {
	slices.SortFunc(b.plans, func(x, y plan) int {
		if x.at.r0 != y.at.r0 {
			return cmp.Compare(x.at.r0, y.at.r0)
		}
		if x.at.c0 != y.at.c0 {
			return cmp.Compare(x.at.c0, y.at.c0)
		}
		return cmp.Compare(x.number, y.number)
	})
	for i := range b.plans {
		if b.table(&b.plans[i], declared); b.full {
			break // the cells of the others stay out: the sheet is cut off
		}
	}
}

// cut divides a group along its empty rows, and each piece along its
// empty columns. changed reports whether there was anything to divide.
func (b *builder) cut(g group, out []group) (pieces []group, changed bool) {
	cells := b.cells
	n := g.len()
	start := 0
	for i := 1; i <= n; i++ {
		if i < n && cells[g.index(i)].row-cells[g.index(i-1)].row <= 1 {
			continue
		}
		// g[start:i] is a band of rows with no empty row across it.
		band := g.slice(start, i)
		if start > 0 || i < n {
			changed = true
		}
		start = i
		lo, hi := int32(maxCols), int32(-1)
		for j := 0; j < band.len(); j++ {
			c := cells[band.index(j)].col
			lo, hi = min(lo, c), max(hi, c)
		}
		width := int(hi - lo + 1)
		if cap(b.occ) < width {
			// Room for twice the band, not the widest sheet there is:
			// most bands are a few columns wide.
			room := min(max(2*width, 64), maxCols)
			b.occ = make([]bool, room)
			b.ids = make([]int32, room)
		}
		occ, ids := b.occ[:width], b.ids[:width]
		clear(occ)
		for j := 0; j < band.len(); j++ {
			occ[cells[band.index(j)].col-lo] = true
		}
		groups := int32(0)
		for c := range occ {
			if occ[c] {
				if c == 0 || !occ[c-1] {
					groups++
				}
				ids[c] = groups - 1
			}
		}
		if groups == 1 {
			out = append(out, band)
			continue
		}
		// Side by side: the band's cells are dealt out to the column
		// groups, keeping their order.
		changed = true
		counts := make([]int, groups+1)
		for j := 0; j < band.len(); j++ {
			counts[ids[cells[band.index(j)].col-lo]+1]++
		}
		for k := 1; k <= int(groups); k++ {
			counts[k] += counts[k-1]
		}
		list := make([]int32, band.len())
		next := append([]int(nil), counts[:groups]...)
		for j := 0; j < band.len(); j++ {
			i := band.index(j)
			k := ids[cells[i].col-lo]
			list[next[k]] = int32(i)
			next[k]++
		}
		for k := 0; k < int(groups); k++ {
			out = append(out, group{list: list[counts[k]:counts[k+1]:counts[k+1]]})
		}
	}
	return out, changed
}

// table writes a table found as one table block, however large: a table
// is never cut by size into pieces (go-fast is not a chunker; core README,
// Series conventions). What bounds it are the bounds of the workbook
// (Extractor.MaxCells, the rows and columns of a sheet) and the text the
// document may hold, which cut it off with limit.exceeded. One that is
// not declared is marked as inferred.
func (b *builder) table(p *plan, declared []declaredTable) {
	g, r := p.g, p.at
	cells := b.sh.cells
	if p.nothing {
		cells = b.empty
	}
	n := g.len()
	rows, cols := int64(r.r1-r.r0+1), int64(r.c1-r.c0+1)
	// A sheet with no formulas, types or links kept has no cell detail
	// to look for.
	detailed := (len(b.sh.details) > 0 || b.sh.linkAt != nil || b.sh.links != nil) && !p.nothing
	// What the block takes from the text budget: BlockCost, then row by
	// row RowCost, CellCost for each of its cells, filled or not, the
	// text of its cells, and DetailCost and the strings of each cell's
	// detail (detailBytes, blankDetails). Where there is no room for all
	// of its rows, the rows that fit are kept and the sheet is cut off
	// there.
	fit, details := int64(0), 0
	if b.sh.room.Take(gofastcore.BlockCost) {
		for j := 0; fit < rows; fit++ {
			row := r.r0 + int32(fit)
			cost := gofastcore.RowCost + gofastcore.CellCost*cols
			for ; j < n && cells[g.index(j)].row <= row; j++ {
				if c := &cells[g.index(j)]; c.row == row && c.col >= r.c0 && c.col <= r.c1 {
					cost += int64(len(c.text))
					if detailed {
						if n, ok := b.sh.detailBytes(c); ok {
							cost += n
							details++
						}
					}
				}
			}
			if b.sh.blanks > 0 {
				// The entries of the row's cells that show nothing.
				var n int64
				b.blank, n = b.sh.blankDetails(b.blank[:0], rect{r0: row, r1: row, c0: r.c0, c1: r.c1}, p.number, false)
				cost += n
				details += len(b.blank)
			}
			if !b.sh.room.Take(int(min(cost, math.MaxInt32))) {
				break
			}
		}
	}
	if fit < rows {
		b.full = true
		if b.sh.cut == "" {
			b.sh.cut = gofastcore.TextLimitMessage("")
		}
		if fit == 0 {
			return
		}
		rows = fit
	}
	part := rect{r0: r.r0, r1: r.r0 + int32(rows) - 1, c0: r.c0, c1: r.c1}
	flat := make([]string, rows*cols)
	t := &gofastcore.Table{Rows: make([][]string, rows)}
	if details > 0 {
		t.Cells = make([]gofastcore.CellDetail, 0, details)
	}
	for i := range t.Rows {
		t.Rows[i] = flat[int64(i)*cols : int64(i+1)*cols : int64(i+1)*cols]
	}
	id := int32(0)
	if !p.nothing {
		b.rects = append(b.rects, part)
		id = int32(len(b.rects))
	}
	var marks hiddenMarks
	for next := 0; next < n; next++ {
		i := g.index(next)
		c := &cells[i]
		if c.row > part.r1 {
			break
		}
		if c.col < part.c0 || c.col > part.c1 {
			continue
		}
		t.Rows[c.row-part.r0][c.col-part.c0] = c.text
		b.sh.giveRead(c.read)
		if detailed {
			if d, read, ok := b.sh.cellDetail(c, int(c.row-part.r0), int(c.col-part.c0)); ok {
				t.Cells = append(t.Cells, d)
				b.sh.giveRead(read)
			}
		}
		if b.owner != nil && id != 0 {
			b.owner[i] = id
		}
		if c.hidden != 0 {
			marks.add(t, int(c.row-part.r0), int(c.col-part.c0), c.hidden)
		}
	}
	if n := len(t.Cells); b.sh.blanks > 0 {
		// The cells that show nothing among those of the table: each
		// has its entry, its text empty.
		t.Cells, _ = b.sh.blankDetails(t.Cells, part, p.number, true)
		if len(t.Cells) > n && n > 0 {
			sort.Slice(t.Cells, func(i, j int) bool {
				a, c := t.Cells[i], t.Cells[j]
				return a.Row < c.Row || a.Row == c.Row && a.Col < c.Col
			})
		}
	}
	block := gofastcore.Block{Kind: gofastcore.KindTable, Table: t}
	block.Loc.Range = rangeName(part)
	if p.declared != 0 {
		d := &declared[p.declared-1]
		t.HeaderRows = int(min(int64(d.headerRows), rows))
		if d.name != "" || d.role != "" {
			block.Attrs = map[string]string{}
			if d.name != "" {
				block.Attrs[gofastcore.AttrName] = d.name
			}
			if d.role != "" {
				block.Attrs[gofastcore.AttrRole] = d.role
			}
		}
	} else {
		block.Origin = gofastcore.OriginInferred
	}
	b.hide(&block, part)
	if p.split {
		b.sh.split++
	}
	at := placed{row: part.r0, col: part.c0, r1: part.r1, c1: part.c1, block: block}
	if b.full {
		at.cut = int(rows)
	}
	if p.nothing {
		b.lone = append(b.lone, at)
	} else {
		b.out = append(b.out, at)
	}
}

// sparse finds the tables of a group that is too thinly filled to be a
// grid: each run of cells side by side in a row is a table of one row.
func (b *builder) sparse(g group) {
	cells := b.cells
	first := len(b.plans)
	start := 0
	for i := 1; i <= g.len(); i++ {
		if i < g.len() {
			a, c := &cells[g.index(i-1)], &cells[g.index(i)]
			if a.row == c.row && c.col == a.col+1 {
				continue
			}
		}
		b.find(g.slice(start, i), nil, 0)
		start = i
	}
	b.plans[first].split = true
}

// hiddenMarks collects the cells of a table whose text the file declares
// not shown (a format that shows nothing, a hidden row or column) as
// regions.
// Cells side by side with the same reasons make one region as the table
// is filled; settleMarks then joins identical regions in rows one under
// another, so that a hidden column of a million cells is one region.
type hiddenMarks struct {
	last    int // the region the last marked cell went into, or 0 if none
	row     int
	col     int
	reasons gofastcore.Display
}

func (m *hiddenMarks) add(t *gofastcore.Table, row, col int, reasons gofastcore.Display) {
	if m.last > 0 && m.row == row && m.col+1 == col && m.reasons == reasons {
		t.Display[m.last-1].ColSpan++
		m.col = col
		return
	}
	t.Display = append(t.Display, gofastcore.DisplayCells{Row: row, Col: col, RowSpan: 1, ColSpan: 1, Display: reasons})
	m.last, m.row, m.col, m.reasons = len(t.Display), row, col, reasons
}

// settleMarks joins each region to an identical one that ends on the row
// above. The regions arrive in row order and, within a row, in column
// order.
func settleMarks(t *gofastcore.Table) {
	if len(t.Display) < 2 {
		return
	}
	out := t.Display[:0]
	var open, next []int // regions of out that end on the row above, and on this row; by column
	for i := 0; i < len(t.Display); {
		row := t.Display[i].Row
		j := i
		for j < len(t.Display) && t.Display[j].Row == row {
			j++
		}
		k := 0
		next = next[:0]
		for _, h := range t.Display[i:j] {
			for k < len(open) && out[open[k]].Col < h.Col {
				k++
			}
			if k < len(open) {
				if o := &out[open[k]]; o.Col == h.Col && o.ColSpan == h.ColSpan && o.Display == h.Display && o.Row+o.RowSpan == row {
					o.RowSpan++
					next = append(next, open[k])
					continue
				}
			}
			out = append(out, h)
			next = append(next, len(out)-1)
		}
		open, next = next, open
		i = j
	}
	t.Display = out
}

// hide marks the parts of a table that the sheet hides: hidden rows and
// columns. Cells that hide their own text were marked as it was filled.
func (b *builder) hide(block *gofastcore.Block, at rect) {
	t := block.Table
	settleMarks(t)
	rows, cols := int(at.r1-at.r0+1), int(at.c1-at.c0+1)
	hr := b.sh.hiddenRows
	i := sort.Search(len(hr), func(i int) bool { return hr[i] >= at.r0 })
	for i < len(hr) && hr[i] <= at.r1 {
		j := i
		for j+1 < len(hr) && hr[j+1] == hr[j]+1 && hr[j+1] <= at.r1 {
			j++
		}
		t.Display = append(t.Display, gofastcore.DisplayCells{Row: int(hr[i] - at.r0), Col: 0, RowSpan: j - i + 1, ColSpan: cols, Display: gofastcore.DisplayHidden})
		i = j + 1
	}
	hc := b.sh.hiddenCols
	for k := sort.Search(len(hc), func(k int) bool { return hc[k].hi >= at.c0 }); k < len(hc) && hc[k].lo <= at.c1; k++ {
		lo, hi := max(hc[k].lo, at.c0), min(hc[k].hi, at.c1)
		t.Display = append(t.Display, gofastcore.DisplayCells{Row: 0, Col: int(lo - at.c0), RowSpan: rows, ColSpan: int(hi - lo + 1), Display: gofastcore.DisplayHidden})
	}
	for _, h := range t.Display {
		block.Display |= h.Display
	}
}

// merges gives each merged range to the table that holds its first cell.
// A merge with nothing in its first cell shows nothing and is left out.
func (b *builder) merges() {
	cells := b.sh.cells
	for _, m := range b.sh.merges {
		i := sort.Search(len(cells), func(i int) bool {
			c := &cells[i]
			return c.row > m.r0 || c.row == m.r0 && c.col >= m.c0
		})
		if i >= len(cells) || cells[i].row != m.r0 || cells[i].col != m.c0 || b.owner[i] == 0 {
			continue
		}
		at := b.rects[b.owner[i]-1]
		// The part of the merge inside the table.
		r1, c1 := min(m.r1, at.r1), min(m.c1, at.c1)
		if r1 == m.r0 && c1 == m.c0 {
			continue
		}
		t := b.out[b.owner[i]-1].block.Table
		t.Merges = append(t.Merges, gofastcore.Merge{Row: int(m.r0 - at.r0), Col: int(m.c0 - at.c0), RowSpan: int(r1 - m.r0 + 1), ColSpan: int(c1 - m.c0 + 1)})
	}
}
