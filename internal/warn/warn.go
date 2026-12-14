// Package warn holds what the readers share in saying what a document
// lost: the library's fixed bounds and the limit.exceeded warnings that
// say what they left out, the gathering of warnings that would repeat
// (Names), the end of a reading at the text limit (ErrText), and the
// library's own code ooxml.table_flattened, documented where the public
// package declares it.
package warn

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/go-fast-docs/go-fast-core"
)

const (
	TableFlattened = "ooxml.table_flattened"
)

// ErrText is what a reader ends a scan with when the document has taken
// all the text it may hold (gofastcore.Limits.MaxTextBytes).
var ErrText = errors.New(gofastcore.TextLimitMessage(""))

// Unmapped is the message of gofastcore.WarnTextUnmappedGlyphs: n codes of
// a symbol font that have no character in Unicode.
func Unmapped(n int) string {
	return strconv.Itoa(n) + " characters of a symbol font that have no character in Unicode appear as U+FFFD"
}

// CharRefs is the message of gofastcore.WarnTextUnmappedGlyphs for n
// character references to no character XML allows, each read as U+FFFD.
func CharRefs(n int) string {
	if n == 1 {
		return "1 character reference names no character (&#0;, a surrogate or a number past U+10FFFF) and is read as U+FFFD"
	}
	return strconv.Itoa(n) + " character references name no character (&#0;, a surrogate or a number past U+10FFFF) and are read as U+FFFD"
}

// InvalidUTF8 is the message of gofastcore.WarnTextUnmappedGlyphs for n
// bytes of UTF-8 input that are not part of a character, each read as
// U+FFFD.
func InvalidUTF8(n int) string {
	if n == 1 {
		return "1 byte sequence is not valid UTF-8 and is read as U+FFFD"
	}
	return strconv.Itoa(n) + " byte sequences are not valid UTF-8 and are read as U+FFFD"
}

// TrackedChanges is the message of gofastcore.WarnTextTrackedChanges for
// a part with inserted insertions and deleted deletions, each count
// worded for one or for more.
func TrackedChanges(inserted, deleted int) string {
	return counted(inserted, "insertion", "insertions") + ", " +
		counted(deleted, "deletion", "deletions") +
		"; text is given with all changes accepted"
}

// counted is n followed by one when n is 1, by many otherwise.
func counted(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return strconv.Itoa(n) + " " + many
}

// RowFit takes a table's room from the text budget as its rows are read:
// gofastcore.BlockCost for the block with its first row,
// gofastcore.RowCost for each row, and gofastcore.CellCost for each cell
// of the grid, filled or not (the cells' text is taken as it is read). A
// table that is read whole has taken BlockCost, RowCost for each of its
// rows and CellCost for each of its rows times its columns, whatever the
// widths of its rows.
type RowFit struct {
	Budget *gofastcore.TextBudget
	// Taken is what was taken from Budget.
	Taken int64
	// Sparse, where not zero, bounds the cells the grid is charged for
	// at 16 times the cells read (Add's cells) plus Sparse: for a reader
	// that writes a grid larger than that as text, not as a table.
	Sparse     int64
	rows, cols int64
	cells      int64
}

// Add takes the room of one more row, of width columns and holding cells
// cells, and reports whether it was there. Where it was not, the budget
// is spent and the row is not counted: the table ends with the rows
// before it.
func (f *RowFit) Add(width, cells int) bool {
	rows, cols := f.rows+1, max(f.cols, int64(width))
	grid := rows * cols
	if n := f.cells + int64(cells); f.Sparse > 0 && grid > 16*n+f.Sparse {
		grid = 16*n + f.Sparse
	}
	cost := gofastcore.BlockCost + gofastcore.RowCost*rows + gofastcore.CellCost*grid - f.Taken
	if cost > 0 {
		if f.Budget != nil && (cost > f.Budget.Left() || cost > math.MaxInt32) {
			f.Budget.Exhaust()
			return false
		}
		if !f.Budget.Take(int(cost)) {
			return false
		}
		f.Taken += cost
	}
	f.rows, f.cols, f.cells = rows, cols, f.cells+int64(cells)
	return true
}

// MaxTableCuts is how many tables a limit.exceeded warning names the
// rows of, as in go-fast-xml.
const MaxTableCuts = 8

// TableCuts gathers the tables the text budget ended in, for the
// limit.exceeded warning of their part, worded as go-fast-xml words it.
// A table known to have lost a row (the row being read when the budget
// ended, or rows it could not take) "is cut off after its row N". Of a
// table whose rows read are all there, it is only known that reading
// stopped before the rows of the file ended: it "has its rows up to row
// N". N counts the rows of the block, header rows with them. The tables
// are added in the order of their blocks.
type TableCuts struct {
	cut, open   []string
	nCut, nOpen int
}

// Cut adds a table that is cut off after its row rows.
func (c *TableCuts) Cut(rows int) {
	if c.nCut++; len(c.cut) < MaxTableCuts {
		c.cut = append(c.cut, strconv.Itoa(rows))
	}
}

// Open adds a table that has its rows up to row rows, reading having
// stopped there.
func (c *TableCuts) Open(rows int) {
	if c.nOpen++; len(c.open) < MaxTableCuts {
		c.open = append(c.open, strconv.Itoa(rows))
	}
}

// Message is what follows "the limit on text (Limits.MaxTextBytes) was
// reached; " in the warning: the tables, then tail, which says what is
// cut off ("the document is cut off there").
func (c *TableCuts) Message(tail string) string {
	first := func(named, all int) string {
		if all > named {
			return fmt.Sprintf(" (the first %d)", named)
		}
		return ""
	}
	var b strings.Builder
	switch n := c.nCut; {
	case n == 1:
		fmt.Fprintf(&b, "the table is cut off after its row %s; ", c.cut[0])
	case n > 1:
		fmt.Fprintf(&b, "%d tables are cut off: after their rows %s, in the order of their blocks%s; ", n, strings.Join(c.cut, ", "), first(len(c.cut), n))
	}
	switch n := c.nOpen; {
	case n == 1:
		fmt.Fprintf(&b, "reading stopped inside a table, which has its rows up to row %s; rows after it, if the file has any, are not read; ", c.open[0])
	case n > 1:
		fmt.Fprintf(&b, "reading stopped inside %d tables, which have their rows up to rows %s, in the order of their blocks%s; rows after those, if the file has any, are not read; ", n, strings.Join(c.open, ", "), first(len(c.open), n))
	}
	b.WriteString(tail)
	return b.String()
}

// FitRows returns how many of rows rows of cols cells a table block can
// have and stay within what budget has left, taking
// gofastcore.BlockCost for the block, gofastcore.RowCost for each row
// and gofastcore.CellCost for each cell (the cells' text was taken as it
// was read), and takes it. A result
// below rows means the table is cut there; 0 means not even its block
// fits, and nothing is taken.
func FitRows(budget *gofastcore.TextBudget, rows, cols int) int {
	if cols <= 0 || rows <= 0 {
		return rows
	}
	if budget == nil {
		return rows
	}
	row := gofastcore.RowCost + int64(gofastcore.CellCost)*int64(cols)
	left := budget.Left() - gofastcore.BlockCost
	if left < row {
		return 0
	}
	fit := min(int64(rows), left/row, (math.MaxInt32-gofastcore.BlockCost)/row)
	budget.Take(int(RowsCost(int(fit), cols)))
	return int(fit)
}

// RowsCost is what FitRows takes for a table of rows rows of cols cells:
// gofastcore.BlockCost, gofastcore.RowCost for each row and
// gofastcore.CellCost for each cell.
func RowsCost(rows, cols int) int64 {
	return gofastcore.BlockCost + int64(rows)*(gofastcore.RowCost+int64(gofastcore.CellCost)*int64(cols))
}
