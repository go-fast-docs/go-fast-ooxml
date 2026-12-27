// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastooxml_test

import (
	"bytes"
	"context"
	"fmt"
	"runtime"
	"strings"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
	gofastooxml "github.com/go-fast-docs/go-fast-ooxml"
	. "github.com/go-fast-docs/go-fast-ooxml/internal/ooxmltest"
)

// With Options.Cells, a cell that shows nothing keeps what it holds: a
// number its format shows as nothing keeps its type and value, a formula
// whose result is the empty string its formula and type, and a formula
// stored without a result its formula. In a table, the cell's entry is
// the table's, its text empty (B4); the cells outside every table make
// tables among themselves, by the rule that makes the others (B1:D1). The
// tables of cells that show something keep their shape, and without
// Options.Cells nothing changes. In .xlsx, .xlsb and SpreadsheetML 2003.
func TestExcelCellDetailsOfCellsThatShowNothing(t *testing.T) {
	const blankZero = `0;-0;;@`
	xlsx := Xlsx(Sheet{Name: "S", Data: xlRow(1, xlStr("A1", "a"), `<c r="B1" s="1"><v>0</v></c>`, `<c r="C1" t="str"><f>""</f><v></v></c>`,
		`<c r="D1"><f>NOW()</f></c>`, xlStr("E1", "e")) +
		xlRow(3, xlStr("A3", "x"), xlStr("B3", "y")) + xlRow(4, xlStr("A4", "z"), `<c r="B4" t="str"><f>""</f><v></v></c>`)}).
		WithSheetStyles(xlStyles(map[int]string{164: blankZero}, nil, nil, `numFmtId="0"`, `numFmtId="164"`)).Bytes()
	xlsb := Xlsb(&XlsbStyles{Formats: map[uint16]string{164: blankZero}, XFs: [][2]uint16{{0, 0}, {164, 0}}}, nil, nil,
		XlsbSheet{Name: "S", Data: Join(
			Row(0, 0, 300),
			Cell(XCellSt, 0, 0, WStr("a")),
			Cell(XCellReal, 1, 1, F64(0)),
			Cell(XFmlaString, 2, 0, WStr(""), Fmla(ptgStr(""), nil)),
			Cell(XCellSt, 4, 0, WStr("e")),
			Row(2, 0, 300),
			Cell(XCellSt, 0, 0, WStr("x")),
			Cell(XCellSt, 1, 0, WStr("y")),
			Row(3, 0, 300),
			Cell(XCellSt, 0, 0, WStr("z")),
			Cell(XFmlaString, 1, 0, WStr(""), Fmla(ptgStr(""), nil)),
		)}).Bytes()
	ss := ssBook(`<Styles><Style ss:ID="z"><NumberFormat ss:Format="` + blankZero + `"/></Style></Styles>
 <Worksheet ss:Name="S"><Table><Row><Cell><Data ss:Type="String">a</Data></Cell><Cell ss:StyleID="z"><Data ss:Type="Number">0</Data></Cell>` +
		`<Cell ss:Formula="=&quot;&quot;"><Data ss:Type="String"></Data></Cell><Cell ss:Formula="=NOW()"/><Cell><Data ss:Type="String">e</Data></Cell></Row>` +
		`<Row ss:Index="3"><Cell><Data ss:Type="String">x</Data></Cell><Cell><Data ss:Type="String">y</Data></Cell></Row>` +
		`<Row><Cell><Data ss:Type="String">z</Data></Cell><Cell ss:Formula="=&quot;&quot;"><Data ss:Type="String"></Data></Cell></Row></Table></Worksheet>`)
	var (
		a, e = `A1:A1 [["a"]]`, `E1:E1 [["e"]]`
		x    = `A3:B4 [["x" "y"] ["z" ""]]`
		b1   = ` B1 formula="" type=number value="0"`
		c1   = ` C1 formula="\"\"" type=text value=""`
		d1   = `D1 [["" "" ""]] D1 formula="NOW()" type= value=""`
		bd   = `B1:D1 [["" "" ""]]`
		bc   = `B1:C1 [["" ""]]`
		b4   = `A3:B4 [["x" "y"] ["z" ""]] B4 formula="\"\"" type=text value=""`
	)
	for _, c := range []struct {
		name string
		data []byte
		want []string
	}{
		{"xlsx", xlsx, []string{a, bd + b1, bd + c1, "B1:" + d1, e, b4}},
		// A binary formula always has a result: no D1.
		{"xlsb", xlsb, []string{a, bc + b1, bc + c1, e, b4}},
		{"SpreadsheetML 2003", ss, []string{a, bd + b1, bd + c1, "B1:" + d1, e, b4}},
	} {
		for _, cells := range []bool{true, false} {
			doc, err := extract(t, c.data, &gofastcore.Options{Cells: cells})
			if err != nil {
				t.Fatalf("%s: %v", c.name, err)
			}
			CheckDocument(t, doc)
			var got []string
			for _, b := range doc.AllBlocks() {
				if b.Table == nil {
					continue
				}
				table := fmt.Sprintf("%s %q", b.Loc.Range, b.Table.Rows)
				if len(b.Table.Cells) == 0 {
					got = append(got, table)
				}
				for _, d := range b.Table.Cells {
					got = append(got, fmt.Sprintf("%s %s formula=%q type=%s value=%q", table, cellName(b.Loc.Range, d.Row, d.Col), d.Formula, d.Type, d.Value))
				}
			}
			want := c.want
			if !cells {
				want = []string{a, e, x}
			}
			if strings.Join(got, "\n") != strings.Join(want, "\n") {
				t.Errorf("%s, Cells %v:\n%s\nwant\n%s", c.name, cells, strings.Join(got, "\n"), strings.Join(want, "\n"))
			}
		}
	}
}

// A cell that shows nothing, as each format writes it: a formula whose
// result is the empty string.
func xlNothing(ref string) string { return `<c r="` + ref + `" t="str"><f>""</f><v></v></c>` }

func xbNothing(col int32) []byte {
	return Cell(XFmlaString, col, 0, WStr(""), Fmla(ptgStr(""), nil))
}

// ssNothing is such a cell in the column index, from 1.
func ssNothing(index int) string {
	return fmt.Sprintf(`<Cell ss:Index="%d" ss:Formula="=&quot;&quot;"><Data ss:Type="String"></Data></Cell>`, index)
}

func ssText(index int, text string) string {
	return fmt.Sprintf(`<Cell ss:Index="%d"><Data ss:Type="String">%s</Data></Cell>`, index, text)
}

// tablesWithEntries lists the tables of a document: range, what the file
// declares of its display, rows, the regions declared not displayed, and
// the entries of its cells.
func tablesWithEntries(doc *gofastcore.Document) []string {
	var got []string
	for _, b := range doc.AllBlocks() {
		if b.Table != nil {
			got = append(got, fmt.Sprintf("%s %s %q %+v %+v", b.Loc.Range, b.Display, b.Table.Rows, b.Table.Display, b.Table.Cells))
		}
	}
	return got
}

// A cell that shows nothing and a cell with text at one place (a file
// that gives a cell twice, in either order): the cell with text is
// given, as without Options.Cells, and the place has one entry at most.
// Two cells that show nothing at one place give the entry of the first;
// a number and such a cell, the number's.
func TestExcelCellThatShowsNothingAndTextAtOnePlace(t *testing.T) {
	const text = `  [["a" "b"]] [] []`
	num := `<c r="A1" s="1"><v>5</v></c>`
	zero := `<c r="A1" s="2"><v>0</v></c>`
	styles := xlStyles(map[int]string{164: `0.00`, 165: `0;-0;;@`}, nil, nil, `numFmtId="0"`, `numFmtId="164"`, `numFmtId="165"`)
	for _, c := range []struct {
		name string
		data []byte
		want string
	}{
		{"xlsx, shows nothing, text", Xlsx(Sheet{Name: "S", Data: xlRow(1, xlNothing("A1"), xlStr("A1", "a"), xlStr("B1", "b"))}).Bytes(), "A1:B1" + text},
		{"xlsx, text, shows nothing", Xlsx(Sheet{Name: "S", Data: xlRow(1, xlStr("A1", "a"), xlNothing("A1"), xlStr("B1", "b"))}).Bytes(), "A1:B1" + text},
		{"xlsx, text, shows nothing in a later row element", Xlsx(Sheet{Name: "S", Data: xlRow(1, xlStr("A1", "a"), xlStr("B1", "b")) + xlRow(1, xlNothing("A1"))}).Bytes(), "A1:B1" + text},
		{"xlsx, a formula with no result, text", Xlsx(Sheet{Name: "S", Data: xlRow(1, xlStr("A1", "a"), xlStr("B1", "b"), `<c r="A1"><f>1+1</f></c>`)}).Bytes(), "A1:B1" + text},
		{"xlsx, nothing twice", Xlsx(Sheet{Name: "S", Data: xlRow(1, zero, xlNothing("A1"), xlStr("B1", "b"))}).WithSheetStyles(styles).Bytes(),
			`A1:A1  [[""]] [] [{Row:0 Col:0 Href: Formula: Type:number Value:0}]` + "\n" + `B1:B1  [["b"]] [] []`},
		{"xlsx, number, shows nothing", Xlsx(Sheet{Name: "S", Data: xlRow(1, num, xlNothing("A1"), xlStr("B1", "b"))}).WithSheetStyles(styles).Bytes(),
			`A1:B1  [["5.00" "b"]] [] [{Row:0 Col:0 Href: Formula: Type:number Value:5}]`},
		{"xlsx, shows nothing, number", Xlsx(Sheet{Name: "S", Data: xlRow(1, xlNothing("A1"), num, xlStr("B1", "b"))}).WithSheetStyles(styles).Bytes(),
			`A1:B1  [["5.00" "b"]] [] [{Row:0 Col:0 Href: Formula: Type:number Value:5}]`},
		{"xlsb, shows nothing, text", Xlsb(nil, nil, nil, XlsbSheet{Name: "S", Data: Join(Row(0, 0, 300), xbNothing(0), Cell(XCellSt, 0, 0, WStr("a")), Cell(XCellSt, 1, 0, WStr("b")))}).Bytes(), "A1:B1" + text},
		{"xlsb, text, shows nothing", Xlsb(nil, nil, nil, XlsbSheet{Name: "S", Data: Join(Row(0, 0, 300), Cell(XCellSt, 0, 0, WStr("a")), xbNothing(0), Cell(XCellSt, 1, 0, WStr("b")))}).Bytes(), "A1:B1" + text},
		{"SpreadsheetML 2003, shows nothing, text", ssBook(`<Worksheet ss:Name="S"><Table><Row>` + ssNothing(1) + ssText(1, "a") + ssText(2, "b") + `</Row></Table></Worksheet>`), "A1:B1" + text},
		{"SpreadsheetML 2003, text, shows nothing", ssBook(`<Worksheet ss:Name="S"><Table><Row>` + ssText(1, "a") + ssNothing(1) + ssText(2, "b") + `</Row></Table></Worksheet>`), "A1:B1" + text},
	} {
		doc, err := extract(t, c.data, &gofastcore.Options{Cells: true})
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		CheckDocument(t, doc)
		if got := strings.Join(tablesWithEntries(doc), "\n"); got != c.want {
			t.Errorf("%s:\n%s\nwant\n%s", c.name, got, c.want)
		}
	}
}

// nothingBooks gives, in each format, a sheet of n rows from the first,
// each with a cell that shows nothing in column B, and before it in
// column A a cell with text if withText.
func nothingBooks(n int, withText bool) map[string][]byte {
	var xl, ss strings.Builder
	var xb []byte
	for r := 1; r <= n; r++ {
		a, sa := "", ""
		xb = append(xb, Row(int32(r-1), 0, 300)...)
		if withText {
			a, sa = xlStr(fmt.Sprintf("A%d", r), "a"), ssText(1, "a")
			xb = append(xb, Cell(XCellSt, 0, 0, WStr("a"))...)
		}
		xl.WriteString(xlRow(r, a, xlNothing(fmt.Sprintf("B%d", r))))
		xb = append(xb, xbNothing(1)...)
		ss.WriteString(`<Row>` + sa + ssNothing(2) + `</Row>`)
	}
	return map[string][]byte{
		"xlsx":               Xlsx(Sheet{Name: "S", Data: xl.String()}).Bytes(),
		"xlsb":               Xlsb(nil, nil, nil, XlsbSheet{Name: "S", Data: xb}).Bytes(),
		"SpreadsheetML 2003": ssBook(`<Worksheet ss:Name="S"><Table>` + ss.String() + `</Table></Worksheet>`),
	}
}

// A cell that shows nothing and keeps an entry (Options.Cells) is
// charged to Extractor.MaxCells as a cell is: a sheet of such cells is
// cut off at the limit, and limit.exceeded says so. A sheet cut off
// gives no entry past the cut: with a cell of text and such a cell in
// each row, the rows that fit are whole.
func TestExcelCellsThatShowNothingCountAsCells(t *testing.T) {
	read := func(name string, data []byte) []string {
		t.Helper()
		e := &gofastooxml.Extractor{MaxCells: 10}
		doc, err := e.Extract(context.Background(), bytes.NewReader(data), int64(len(data)), &gofastcore.Options{Cells: true})
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		CheckDocument(t, doc)
		if !warnedWith(doc, gofastcore.WarnLimitExceeded, "the limit on the number of cells (Extractor.MaxCells) was reached") {
			t.Errorf("%s: no limit.exceeded for the cells", name)
		}
		var got []string
		for _, b := range doc.AllBlocks() {
			if b.Table != nil {
				got = append(got, fmt.Sprintf("%s rows=%d entries=%d", b.Loc.Range, len(b.Table.Rows), len(b.Table.Cells)))
			}
		}
		return got
	}
	for name, data := range nothingBooks(50, false) {
		if got, want := strings.Join(read(name, data), "; "), "B1:B10 rows=10 entries=10"; got != want {
			t.Errorf("%s, cells that show nothing only: %s; want %s", name, got, want)
		}
	}
	for name, data := range nothingBooks(50, true) {
		if got, want := strings.Join(read(name, data), "; "), "A1:A5 rows=5 entries=0; B1:B5 rows=5 entries=5"; got != want {
			t.Errorf("%s, text and a cell that shows nothing: %s; want %s", name, got, want)
		}
	}
}

// Reading stops at the limits where the cells show nothing, as where
// they show something: a sheet of 200,000 formulas stored without a
// result is not kept past Extractor.MaxCells or the text budget, so with
// Options.Cells the reader allocates about what it does without, not an
// entry for each cell of the file.
func TestExcelCellsThatShowNothingAreNotKeptPastTheLimits(t *testing.T) {
	var sb strings.Builder
	const n = 200_000
	for r := 1; r <= n; r++ {
		fmt.Fprintf(&sb, `<row r="%d"><c r="A%d"><f>1</f></c></row>`, r, r)
	}
	data := Xlsx(Sheet{Name: "S", Data: sb.String()}).Bytes()
	allocated := func(e *gofastooxml.Extractor, opts *gofastcore.Options) (uint64, *gofastcore.Document) {
		t.Helper()
		var before, after runtime.MemStats
		runtime.GC()
		runtime.ReadMemStats(&before)
		doc, err := e.Extract(context.Background(), bytes.NewReader(data), int64(len(data)), opts)
		runtime.ReadMemStats(&after)
		if err != nil {
			t.Fatal(err)
		}
		return after.TotalAlloc - before.TotalAlloc, doc
	}
	for _, c := range []struct {
		name  string
		e     *gofastooxml.Extractor
		limit gofastcore.Limits
		most  int // entries
		says  string
	}{
		{"MaxCells", &gofastooxml.Extractor{MaxCells: 1000}, gofastcore.Limits{}, 1000, "the limit on the number of cells (Extractor.MaxCells) was reached"},
		{"MaxTextBytes", &gofastooxml.Extractor{MaxCells: -1}, gofastcore.Limits{MaxTextBytes: 64 << 10}, (64 << 10) / (gofastcore.CellCost + gofastcore.DetailCost), "Limits.MaxTextBytes"},
	} {
		without, _ := allocated(c.e, &gofastcore.Options{Workers: 1, Limits: c.limit})
		with, doc := allocated(c.e, &gofastcore.Options{Workers: 1, Cells: true, Limits: c.limit})
		entries := 0
		for _, b := range doc.AllBlocks() {
			if b.Table != nil {
				entries += len(b.Table.Cells)
			}
		}
		if entries == 0 || entries > c.most {
			t.Errorf("%s: %d entries, want some and at most %d", c.name, entries, c.most)
		}
		if !warnedWith(doc, gofastcore.WarnLimitExceeded, c.says) {
			t.Errorf("%s: no limit.exceeded for it", c.name)
		}
		// Kept past the limits, the entries of the file's cells are
		// tens of MiB.
		if with > without+8<<20 {
			t.Errorf("%s: with Options.Cells %d KiB were allocated, without %d KiB", c.name, with>>10, without>>10)
		}
	}
}

// A cell that shows nothing given as a table of its own is declared
// hidden in a hidden row or a hidden column, as any table's cells are,
// and takes from the text budget: past it, the sheet is cut off and
// limit.exceeded says so.
func TestExcelLoneCellThatShowsNothing(t *testing.T) {
	const (
		entry  = ` [{Row:0 Col:0 Href: Formula:"" Type:text Value:}]`
		shown  = `B4:B4  [[""]] []` + entry
		hidden = `B4:B4 hidden [[""]] [{Row:0 Col:0 RowSpan:1 ColSpan:1 Display:hidden}]` + entry
	)
	xb := func(rowFlags uint16, before []byte) []byte {
		return Xlsb(nil, nil, nil, XlsbSheet{Name: "S", Before: before, Data: Join(Row(3, rowFlags, 300), xbNothing(1))}).Bytes()
	}
	ss := func(column, row string) []byte {
		return ssBook(`<Worksheet ss:Name="S"><Table>` + column + `<Row ss:Index="4"` + row + `>` + ssNothing(2) + `</Row></Table></Worksheet>`)
	}
	var plain []byte
	for _, c := range []struct {
		name string
		data []byte
		want string
	}{
		{"xlsx", Xlsx(Sheet{Name: "S", Data: xlRow(4, xlNothing("B4"))}).Bytes(), shown},
		{"xlsx, hidden row", Xlsx(Sheet{Name: "S", Data: `<row r="4" hidden="1">` + xlNothing("B4") + `</row>`}).Bytes(), hidden},
		{"xlsx, hidden column", Xlsx(Sheet{Name: "S", Before: `<cols><col min="2" max="2" hidden="1"/></cols>`, Data: xlRow(4, xlNothing("B4"))}).Bytes(), hidden},
		{"xlsb", xb(0, nil), shown},
		{"xlsb, hidden row", xb(0x1000, nil), hidden},
		{"xlsb, hidden column", xb(0, Join(Rec(390), Rec(XColInfo, I32(1), I32(1), I32(0), I32(0), U16(1), U8(0)), Rec(391))), hidden},
		{"SpreadsheetML 2003", ss("", ""), shown},
		{"SpreadsheetML 2003, hidden row", ss("", ` ss:Hidden="1"`), hidden},
		{"SpreadsheetML 2003, hidden column", ss(`<Column ss:Index="2" ss:Hidden="1"/>`, ""), hidden},
	} {
		if plain == nil {
			plain = c.data
		}
		doc, err := extract(t, c.data, &gofastcore.Options{Cells: true})
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		CheckDocument(t, doc)
		if got := strings.Join(tablesWithEntries(doc), "\n"); got != c.want {
			t.Errorf("%s:\n%s\nwant\n%s", c.name, got, c.want)
		}
	}
	doc, err := extract(t, plain, &gofastcore.Options{Cells: true, Limits: gofastcore.Limits{MaxTextBytes: 1}})
	if err != nil {
		t.Fatal(err)
	}
	if got := tablesWithEntries(doc); len(got) > 0 {
		t.Errorf("a table past the budget: %s", got)
	}
	if !warnedWith(doc, gofastcore.WarnLimitExceeded, "Limits.MaxTextBytes") {
		t.Errorf("no limit.exceeded for the text")
	}
}

// Options.Cells moves nothing: the blocks a sheet has without it stand
// in the same order with it, and the tables of cells that show nothing
// are added among them, each at its place. A note on a cell that no
// table of cells that show something holds stays at its cell, though a
// table of cells that show nothing holds it (A6, in A5:A6).
func TestExcelCellsThatShowNothingMoveNothing(t *testing.T) {
	xlsx := Xlsx(Sheet{Name: "S", Data: xlRow(5, xlNothing("A5"), xlStr("C5", "c")) + xlRow(6, xlNothing("A6"))})
	xlsx.Rel(firstSheet, relBase+"comments", "../comments1.xml")
	xlsx.Add("xl/comments1.xml", ctComments, `<comments xmlns="`+NSSheet+`"><authors><author>Ada</author></authors><commentList>`+
		`<comment ref="A6" authorId="0"><text><t>a note</t></text></comment></commentList></comments>`)
	xlsb := Xlsb(nil, nil, nil, XlsbSheet{Name: "S", Data: Join(Row(4, 0, 300), xbNothing(0), Cell(XCellSt, 2, 0, WStr("c")), Row(5, 0, 300), xbNothing(0))}).
		XlsbComments("xl/worksheets/sheet1.bin", [4]string{"5", "0", "Ada", "a note"})
	ss := ssBook(`<Worksheet ss:Name="S"><Table><Row ss:Index="5">` + ssNothing(1) + ssText(3, "c") + `</Row>` +
		`<Row><Cell ss:Formula="=&quot;&quot;"><Data ss:Type="String"></Data><Comment ss:Author="Ada"><ss:Data>a note</ss:Data></Comment></Cell></Row></Table></Worksheet>`)
	for _, c := range []struct {
		name string
		data []byte
	}{{"xlsx", xlsx.Bytes()}, {"xlsb", xlsb.Bytes()}, {"SpreadsheetML 2003", ss}} {
		list := func(cells bool) (both, added []string) {
			doc, err := extract(t, c.data, &gofastcore.Options{Cells: cells})
			if err != nil {
				t.Fatalf("%s: %v", c.name, err)
			}
			CheckDocument(t, doc)
			for _, b := range doc.AllBlocks() {
				if b.Table != nil && len(b.Table.Cells) > 0 {
					added = append(added, fmt.Sprintf("%s %q %d", b.Loc.Range, b.Table.Rows, len(b.Table.Cells)))
					continue
				}
				s := fmt.Sprintf("%s %s %q", b.Kind, b.Loc.Range, b.Text)
				if b.Table != nil {
					s += fmt.Sprintf(" %q", b.Table.Rows)
				}
				both = append(both, s)
			}
			return both, added
		}
		without, _ := list(false)
		with, added := list(true)
		if want := `table C5:C5 "" [["c"]]` + "\n" + `note A6 "a note"`; strings.Join(without, "\n") != want {
			t.Errorf("%s, without Options.Cells:\n%s\nwant\n%s", c.name, strings.Join(without, "\n"), want)
		}
		if strings.Join(with, "\n") != strings.Join(without, "\n") {
			t.Errorf("%s: with Options.Cells\n%s\nwithout\n%s", c.name, strings.Join(with, "\n"), strings.Join(without, "\n"))
		}
		if want := `A5:A6 [[""] [""]] 2`; strings.Join(added, "\n") != want {
			t.Errorf("%s: the tables of cells that show nothing: %s; want %s", c.name, strings.Join(added, "\n"), want)
		}
	}
}

// part.no_text does not depend on Options.Cells: a sheet of cells that
// show nothing alone has no text, with the option (which gives the table
// of those cells) as without it, and a sheet with one cell that shows
// something has text either way. Read whole and a band of rows at a
// time: in bands, the last band says it, once.
func TestExcelSheetOfCellsThatShowNothingHasNoText(t *testing.T) {
	ctx := context.Background()
	for _, c := range []struct {
		what     string
		books    map[string][]byte
		warned   bool
		withText string
		// With Options.Cells, a band of two rows at a time: the bands,
		// and the entries in them.
		bands, entries int
	}{
		{"cells that show nothing only", nothingBooks(5, false), true, "B1:B5 rows=5 entries=5", 3, 5},
		// The rows end with a band: the sheet's last part has no
		// blocks, and says that the sheet has no text.
		{"cells that show nothing only, in whole bands", nothingBooks(4, false), true, "B1:B4 rows=4 entries=4", 3, 4},
		{"one cell of text and a cell that shows nothing", nothingBooks(1, true), false, "A1:A1 rows=1 entries=0; B1:B1 rows=1 entries=1", 1, 1},
	} {
		for name, data := range c.books {
			for _, cells := range []bool{false, true} {
				what := fmt.Sprintf("%s, %s, Cells %v", name, c.what, cells)
				opts := &gofastcore.Options{Cells: cells}
				doc, err := extract(t, data, opts)
				if err != nil {
					t.Fatalf("%s: %v", what, err)
				}
				CheckDocument(t, doc)
				if len(doc.Parts) != 1 {
					t.Fatalf("%s: %d parts", what, len(doc.Parts))
				}
				if got := doc.Parts[0].Has(gofastcore.WarnPartNoText); got != c.warned {
					t.Errorf("%s: part.no_text %v, want %v", what, got, c.warned)
				}
				for _, w := range doc.Parts[0].Warnings {
					if w.Code == gofastcore.WarnPartNoText && (w.Severity != gofastcore.SeverityInfo || w.Message != "") {
						t.Errorf("%s: part.no_text is %s %q", what, w.Severity, w.Message)
					}
				}
				var tables []string
				for _, b := range doc.AllBlocks() {
					if b.Table != nil {
						tables = append(tables, fmt.Sprintf("%s rows=%d entries=%d", b.Loc.Range, len(b.Table.Rows), len(b.Table.Cells)))
					}
				}
				want := c.withText
				if !cells {
					want = ""
					if !c.warned {
						want = "A1:A1 rows=1 entries=0"
					}
				}
				if got := strings.Join(tables, "; "); got != want {
					t.Errorf("%s: tables %s; want %s", what, got, want)
				}

				// A band of two rows at a time.
				f, err := gofastooxml.OpenBytes(data, opts)
				if err != nil {
					t.Fatalf("%s: %v", what, err)
				}
				var warnedAt []int
				bands, entries := 0, 0
				for part, err := range f.Rows(ctx, 1, 2) {
					if err != nil {
						t.Fatalf("%s: %v", what, err)
					}
					if part.Has(gofastcore.WarnPartNoText) {
						warnedAt = append(warnedAt, bands)
					}
					for _, b := range part.Blocks {
						if b.Table != nil {
							entries += len(b.Table.Cells)
						}
					}
					bands++
				}
				wantBands, wantEntries := 1, 0
				if cells {
					wantBands, wantEntries = c.bands, c.entries
				}
				wantAt := "[]"
				if c.warned {
					wantAt = fmt.Sprintf("[%d]", wantBands-1)
				}
				if bands != wantBands || entries != wantEntries || fmt.Sprint(warnedAt) != wantAt {
					t.Errorf("%s, in bands: %d bands, %d entries, part.no_text on bands %v; want %d, %d, %s", what, bands, entries, warnedAt, wantBands, wantEntries, wantAt)
				}
			}
		}
	}
}
