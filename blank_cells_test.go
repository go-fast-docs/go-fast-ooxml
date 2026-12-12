package gofastooxml_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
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
