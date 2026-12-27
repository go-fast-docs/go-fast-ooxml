// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastooxml

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"io"
	"strings"
	"testing"

	gofastcore "github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/limittest"
	"github.com/go-fast-docs/go-fast-ooxml/internal/ooxmltest"
)

// rowsMark stands, in a part of a test package, where the rows of a
// table go (rowsPackage).
const rowsMark = `<!--rows-->`

// rowsPackage returns p as a zip archive in which the part named member,
// which holds rowsMark, has count times row in the mark's place: the
// member is deflated without holding what it stands for.
func rowsPackage(p *ooxmltest.Package, member, row string, count int) []byte {
	data := p.Bytes()
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		panic(err)
	}
	for _, f := range zr.File {
		if f.Name != member {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			panic(err)
		}
		b, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			panic(err)
		}
		head, tail, ok := bytes.Cut(b, []byte(rowsMark))
		if !ok {
			panic(member + " has no mark for its rows")
		}
		big := limittest.Repeat{Head: head, Body: []byte(row), Tail: tail, Count: int64(count)}
		return pack(p, limittest.Member{Name: member, Big: &big})
	}
	panic("no member " + member)
}

// repeated is a file of a head, a body count times and a tail, read
// without being held: a SpreadsheetML 2003 workbook is no archive.
type repeated struct {
	head, body, tail []byte
	count            int64
}

func (r *repeated) size() int64 {
	return int64(len(r.head)) + r.count*int64(len(r.body)) + int64(len(r.tail))
}

func (r *repeated) ReadAt(p []byte, off int64) (n int, err error) {
	bodies := r.count * int64(len(r.body))
	for n < len(p) {
		at := off + int64(n)
		var src []byte
		switch {
		case at < int64(len(r.head)):
			src = r.head[at:]
		case at < int64(len(r.head))+bodies:
			src = r.body[(at-int64(len(r.head)))%int64(len(r.body)):]
		case at < r.size():
			src = r.tail[at-int64(len(r.head))-bodies:]
		default:
			return n, io.EOF
		}
		n += copy(p[n:], src)
	}
	return n, nil
}

// readTables reads a file under a limit on text, the limit on
// decompression left at its default, and returns the tables the document
// keeps, in all its parts.
func readTables(r io.ReaderAt, size, limit int64, o gofastcore.Options) ([]*gofastcore.Table, error) {
	o.Limits = gofastcore.Limits{MaxTextBytes: limit}
	doc, err := (&Extractor{MaxCells: -1}).Extract(context.Background(), r, size, &o)
	if err != nil {
		return nil, err
	}
	if err := doc.Validate(); err != nil {
		return nil, err
	}
	var tables []*gofastcore.Table
	for i := range doc.Parts {
		for j := range doc.Parts[i].Blocks {
			if t := doc.Parts[i].Blocks[j].Table; t != nil {
				tables = append(tables, t)
			}
		}
	}
	return tables, nil
}

func rowsOf(tables []*gofastcore.Table, err error) (int, error) {
	n := 0
	for _, t := range tables {
		n += len(t.Rows)
	}
	return n, err
}

// A table of many small rows keeps no more of them than the limit on
// text holds at core's cost of a row (gofastcore.RowCost, and CellCost
// and its text for each cell), in each reader of tables: a Word table, a
// table of a slide, a sheet's cells, and a Visio data recordset
// (limittest.CheckRows). A row took its cells alone before, and a row
// with no cell nothing.
func TestRowsTakeTheirCost(t *testing.T) {
	skipLarge(t)
	if testing.Short() {
		t.Skip("reads tables of two million rows")
	}
	cells := func(r limittest.Rows, cell, text string) string {
		return strings.Repeat(strings.Replace(cell, "@", text, 1), r.Cells)
	}
	run := func(text string) string {
		if text == "" {
			return ""
		}
		return `<w:r><w:t>` + text + `</w:t></w:r>`
	}
	limittest.CheckRows(t, "docx", func(r limittest.Rows, limit int64) (int, error) {
		p := ooxmltest.Docx(`<w:tbl>` + rowsMark + `</w:tbl>`)
		data := rowsPackage(p, "word/document.xml", `<w:tr>`+cells(r, `<w:tc><w:p>@</w:p></w:tc>`, run(r.Text))+`</w:tr>`, r.Count)
		return rowsOf(readTables(bytes.NewReader(data), int64(len(data)), limit, gofastcore.Options{}))
	})
	limittest.CheckRows(t, "pptx", func(r limittest.Rows, limit int64) (int, error) {
		text := ""
		if r.Text != "" {
			text = `<a:r><a:t>` + r.Text + `</a:t></a:r>`
		}
		p := ooxmltest.Pptx(ooxmltest.Slide{Shapes: `<p:graphicFrame><p:nvGraphicFramePr><p:cNvPr id="2" name="Table"/><p:cNvGraphicFramePr/><p:nvPr/></p:nvGraphicFramePr>` +
			`<p:xfrm><a:off x="0" y="0"/><a:ext cx="100" cy="100"/></p:xfrm><a:graphic><a:graphicData uri="http://schemas.openxmlformats.org/drawingml/2006/table">` +
			`<a:tbl><a:tblGrid/>` + rowsMark + `</a:tbl></a:graphicData></a:graphic></p:graphicFrame>`})
		data := rowsPackage(p, "ppt/slides/slide1.xml", `<a:tr h="100">`+cells(r, `<a:tc><a:txBody><a:bodyPr/><a:p>@</a:p></a:txBody><a:tcPr/></a:tc>`, text)+`</a:tr>`, r.Count)
		return rowsOf(readTables(bytes.NewReader(data), int64(len(data)), limit, gofastcore.Options{}))
	})
	// A sheet has no row without a cell, and a cell with no text is in
	// no table but with Options.Cells, where a formula whose result is
	// the empty string keeps its entry: the rows of one empty cell are
	// such cells, each with its detail besides.
	limittest.CheckRows(t, "xlsx", func(r limittest.Rows, limit int64) (int, error) {
		cell := `<c t="str"><v>@</v></c>`
		if r.Text == "" {
			cell = `<c t="str"><f>""</f><v>@</v></c>`
		}
		p := ooxmltest.Xlsx(ooxmltest.Sheet{Name: "A", Data: rowsMark})
		data := rowsPackage(p, "xl/worksheets/sheet1.xml", `<row>`+cells(r, cell, r.Text)+`</row>`, r.Count)
		return rowsOf(readTables(bytes.NewReader(data), int64(len(data)), limit, gofastcore.Options{Cells: true}))
	})
	// A data recordset is a table of the stored part: a header row of
	// its one column, then its rows. A row has every column, so there
	// is none with no cell: the rows of no cell are rows of the one.
	limittest.CheckRows(t, "vsdx", func(r limittest.Rows, limit int64) (int, error) {
		if r.Cells == 0 {
			return 0, nil
		}
		set := ooxmltest.ADORowset([]string{"A"})
		set = strings.Replace(set, `<rs:data>`, `<rs:data>`+rowsMark, 1)
		p := ooxmltest.Visio{
			Pages:      []ooxmltest.VisioPage{{Name: "P", Shapes: ooxmltest.VisioShape(1, 1, 5, 2, 1, "")}},
			Recordsets: []ooxmltest.VisioRecordset{{Name: "R", Data: set}},
		}.Package()
		data := rowsPackage(p, "visio/data/recordset1.xml", `<z:row A="`+r.Text+`"/>`, r.Count)
		n, err := rowsOf(readTables(bytes.NewReader(data), int64(len(data)), limit, gofastcore.Options{}))
		return n - 1, err // without the header row, which is not one of the table's
	})
}

// A cell's detail (Options.Cells) takes its cost from the limit on text
// (gofastcore.DetailCost and its strings), in each reader of sheets:
// .xlsx, .xlsb and SpreadsheetML 2003 (limittest.CheckDetails). A cell
// that stores the number 1 has a detail with its type and no string,
// which took nothing before.
func TestCellDetailsTakeTheirCost(t *testing.T) {
	skipLarge(t)
	if testing.Short() {
		t.Skip("reads sheets of two million cells")
	}
	cells := gofastcore.Options{Cells: true}
	limittest.CheckDetails(t, "xlsx", func(r limittest.Rows, limit int64) ([]*gofastcore.Table, error) {
		p := ooxmltest.Xlsx(ooxmltest.Sheet{Name: "A", Data: rowsMark})
		data := rowsPackage(p, "xl/worksheets/sheet1.xml", `<row>`+strings.Repeat(`<c><v>`+r.Text+`</v></c>`, r.Cells)+`</row>`, r.Count)
		return readTables(bytes.NewReader(data), int64(len(data)), limit, cells)
	})
	// A binary sheet numbers each of its rows, so it is written out:
	// before it is measured, for it is what the test holds, not the
	// reader.
	binary := map[string][]byte{}
	for _, r := range limittest.DetailRows {
		var sheet []byte
		for row := range r.Count {
			sheet = append(sheet, ooxmltest.Row(int32(row), 0, 0)...)
			for col := range r.Cells {
				sheet = append(sheet, ooxmltest.Cell(ooxmltest.XCellReal, int32(col), 0, ooxmltest.F64(1))...)
			}
		}
		binary[r.Name] = ooxmltest.Xlsb(nil, nil, nil, ooxmltest.XlsbSheet{Name: "A", Data: sheet}).Bytes()
	}
	limittest.CheckDetails(t, "xlsb", func(r limittest.Rows, limit int64) ([]*gofastcore.Table, error) {
		data := binary[r.Name]
		return readTables(bytes.NewReader(data), int64(len(data)), limit, cells)
	})
	limittest.CheckDetails(t, "SpreadsheetML 2003", func(r limittest.Rows, limit int64) ([]*gofastcore.Table, error) {
		file := &repeated{
			head: []byte(`<?xml version="1.0"?><?mso-application progid="Excel.Sheet"?>` +
				`<Workbook xmlns="urn:schemas-microsoft-com:office:spreadsheet" xmlns:ss="urn:schemas-microsoft-com:office:spreadsheet">` +
				`<Worksheet ss:Name="A"><Table>`),
			body:  []byte(`<Row>` + strings.Repeat(fmt.Sprintf(`<Cell><Data ss:Type="Number">%s</Data></Cell>`, r.Text), r.Cells) + `</Row>`),
			tail:  []byte(`</Table></Worksheet></Workbook>`),
			count: int64(r.Count),
		}
		return readTables(file, file.size(), limit, cells)
	})
}
