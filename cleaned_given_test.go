// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastooxml_test

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
	gofastooxml "github.com/go-fast-docs/go-fast-ooxml"
	"github.com/go-fast-docs/go-fast-ooxml/internal/ooxmltest"
)

// c1Given is how many characters of the document's parts and properties
// were code points from U+0080 to U+009F in the file: the inputs of the
// tests below have them where the document has these characters, and
// nowhere write the characters themselves. The name of a slide, which is
// the text of its title, is not looked at. The same helper, with the same
// tests, is in go-fast-msbin.
func c1Given(t *testing.T, doc *gofastcore.Document) int {
	t.Helper()
	given := *doc
	given.Warnings = nil
	given.Parts = append([]gofastcore.Part(nil), doc.Parts...)
	for i := range given.Parts {
		p := &given.Parts[i]
		p.Warnings = nil
		if p.Kind == gofastcore.PartSlide {
			p.Name = ""
		}
	}
	b, err := json.Marshal(given)
	if err != nil {
		t.Fatal(err)
	}
	return strings.Count(string(b), "’") + strings.Count(string(b), "�")
}

var c1Numbers = regexp.MustCompile(`(?:^|; |\(|, )(\d+) (?:characters? in the range|more with)`)

// c1Counted is how many the document's warnings say there were.
func c1Counted(t *testing.T, doc *gofastcore.Document) int {
	t.Helper()
	n := 0
	for _, w := range doc.AllWarnings() {
		if w.Code != gofastcore.WarnTextC1ReadAsWindows1252 {
			continue
		}
		for _, m := range c1Numbers.FindAllStringSubmatch(w.Message, -1) {
			v, err := strconv.Atoi(m[1])
			if err != nil {
				t.Fatal(err)
			}
			n += v
		}
	}
	return n
}

// What cleaning counts is the text that is given, and once: the number
// of characters the warnings say were read as windows-1252 characters is
// the number of them in the document, whatever a limit leaves out of it.
// Each document below has such characters in the texts of its format that
// are counted, and is read at limits from nothing to more than it holds.
func TestCleaningCountsTextGiven(t *testing.T) {
	const c = "\u0092"
	for _, d := range []struct {
		name string
		data []byte
	}{
		{"word", c1Word(t, c)},
		{"excel", c1Excel(c)},
		{"excel binary", c1ExcelBinary(c)},
		{"powerpoint", c1PowerPoint(t, c)},
		{"visio", c1Visio(c)},
	} {
		t.Run(d.name, func(t *testing.T) {
			read := func(limit int64, workers int) *gofastcore.Document {
				doc, err := extract(t, d.data, &gofastcore.Options{Cells: true, Spans: true, Workers: workers, Limits: gofastcore.Limits{MaxTextBytes: limit}})
				if err != nil {
					t.Fatal(err)
				}
				return doc
			}
			whole := read(0, 1)
			total := c1Given(t, whole)
			if total < 15 {
				t.Fatalf("the document gives %d such characters", total)
			}
			if got := c1Counted(t, whole); got != total {
				t.Errorf("no limit: %d characters counted, %d given", got, total)
			}
			seen, wrong := map[int]bool{}, 0
			for limit := int64(1); wrong < 5; limit += 37 {
				for _, workers := range []int{1, 4} {
					doc := read(limit, workers)
					given := c1Given(t, doc)
					seen[given] = true
					if got := c1Counted(t, doc); got != given {
						t.Errorf("limit %d, %d workers: %d characters counted, %d given", limit, workers, got, given)
						wrong++
					}
				}
				if seen[total] {
					break
				}
			}
			if len(seen) < 8 && wrong == 0 {
				t.Errorf("the limits left out only %d different parts of the document", len(seen))
			}
		})
	}
}

// c1Word is a Word document with c in its texts: two notes its text
// refers to and one it does not, a header given once though two parts say
// it, a table in a cell, a row the file deletes, a field and its code, a
// form's list, text a tracked change removed, a ruby, an equation, a text
// box and a picture's description.
func c1Word(t *testing.T, c string) []byte {
	ref := func(kind string, id int) string { return run(fmt.Sprintf(`<w:%sReference w:id="%d"/>`, kind, id)) }
	txt := func(s string) string { return run(`<w:t xml:space="preserve">` + s + c + `</w:t>`) }
	cell := func(s string) string { return `<w:tc>` + para(txt(s)) + `</w:tc>` }
	body := para(txt("para")) +
		para(txt("notes")+ref("footnote", 1)+ref("endnote", 1)+ref("comment", 0)) +
		para(txt("again")+ref("footnote", 1)+ref("comment", 1)) +
		para(`<w:fldSimple w:instr=" QUOTE `+c+` ">`+txt("shown")+`</w:fldSimple>`) +
		para(run(`<w:fldChar w:fldCharType="begin"><w:ffData><w:name w:val="List"/><w:ddList><w:listEntry w:val="chosen"/><w:listEntry w:val="one`+c+`"/><w:listEntry w:val="two`+c+`"/></w:ddList></w:ffData></w:fldChar>`)+
			run(`<w:instrText xml:space="preserve"> FORMDROPDOWN `+c+`</w:instrText>`)+run(`<w:fldChar w:fldCharType="end"/>`)) +
		para(txt("kept")+`<w:del w:id="1" w:author="D`+c+`" w:date="2026-01-01T00:00:00Z">`+run(`<w:delText>gone`+c+`</w:delText>`)+`</w:del>`) +
		para(run(`<w:ruby><w:rt>`+txt("guide")+`</w:rt><w:rubyBase>`+txt("base")+`</w:rubyBase></w:ruby>`)) +
		para(`<m:oMathPara><m:oMath><m:r><m:t>x`+c+`</m:t></m:r></m:oMath></m:oMathPara>`) +
		para(txt("box")+run(`<w:pict><v:shape alt="a picture`+c+`"><v:imagedata r:id="rIdP"/><v:textbox><w:txbxContent>`+para(txt("inside"))+`</w:txbxContent></v:textbox></v:shape></w:pict>`)) +
		`<w:tbl><w:tr>` + cell("a") + cell("b") + `</w:tr>` +
		`<w:tr><w:trPr><w:del w:id="2" w:author="X"/></w:trPr>` + cell("left out") + cell("too") + `</w:tr>` +
		`<w:tr><w:tc>` + para(txt("outer")) + `<w:tbl><w:tr>` + cell("inner") + cell("second") + `</w:tr><w:tr>` + cell("third") + `</w:tr></w:tbl></w:tc>` + cell("beside") + `</w:tr>` +
		`<w:tr>` + cell("last") + `<w:tc>` + para(txt("with a note")+ref("footnote", 2)) + `</w:tc></w:tr></w:tbl>` +
		para(txt("end"))
	pkg := ooxmltest.Docx(body)
	pkg.RelID("word/document.xml", "rIdP", ooxmltest.RelImage, "media/image1.png")
	pkg.AddBytes("word/media/image1.png", "image/png", pngBytes(t, 3, 2))
	note := func(kind string, id int, s string) string {
		return fmt.Sprintf(`<w:%s w:id="%d">`, kind, id) + para(txt(s)) + `</w:` + kind + `>`
	}
	pkg.WordPart("footnotes.xml", ooxmltest.CTFootnotes, ooxmltest.RelFootnotes, "footnotes", note("footnote", 1, "foot")+note("footnote", 2, "foot two")+note("footnote", 3, "never referred to"))
	pkg.WordPart("endnotes.xml", ooxmltest.CTEndnotes, ooxmltest.RelEndnotes, "endnotes", note("endnote", 1, "at the end"))
	comment := func(id int, s string) string {
		return fmt.Sprintf(`<w:comment w:id="%d" w:author="A%s" w:date="2026-01-01T00:00:00Z">`, id, c) + para(txt(s)) + `</w:comment>`
	}
	pkg.WordPart("comments.xml", ooxmltest.CTComments, ooxmltest.RelComments, "comments", comment(0, "said")+comment(1, "answered")+comment(2, "on nothing"))
	for i, s := range []string{"head", "head", "other head"} {
		pkg.WordPart(fmt.Sprintf("header%d.xml", i+1), ooxmltest.CTHeader, ooxmltest.RelHeader, "hdr", para(txt(s)))
	}
	pkg.WordPart("settings.xml", ooxmltest.CTSettings, ooxmltest.RelSettings, "settings",
		`<w:docVars><w:docVar w:name="one" w:val="value`+c+`"/><w:docVar w:name="two" w:val="value`+c+`"/></w:docVars>`)
	pkg.WithCore(`<dc:title>title` + c + `</dc:title>`)
	return pkg.Bytes()
}

// c1Extra is what stands after the cells of the first sheet of c1Excel.
func c1Extra(c string) string {
	return `<dataValidations count="2"><dataValidation type="list" sqref="A1"><formula1>"one` + c + `,two` + c + `"</formula1></dataValidation>` +
		`<dataValidation type="whole" showInputMessage="1" showErrorMessage="1" errorTitle="error title` + c + `" error="error` + c + `" promptTitle="title` + c + `" prompt="prompt` + c + `" sqref="A8"><formula1>1</formula1></dataValidation></dataValidations>` +
		`<headerFooter><oddHeader>&amp;Cpage` + c + `</oddHeader><oddFooter>&amp;Cend` + c + `</oddFooter></headerFooter><drawing r:id="rIdD"/>`
}

// c1Excel is a workbook with c in its texts, each given once: shared
// strings, one that no cell gives, cells of their own text,
// formulas, a shared one among them, comments, lists, messages, headers,
// shapes, a chart, a defined name and a sheet's name.
func c1Excel(c string) []byte {
	shared := func(ref string, i int) string { return fmt.Sprintf(`<c r="%s" t="s"><v>%d</v></c>`, ref, i) }
	f := func(ref, attrs, formula, value string) string {
		return `<c r="` + ref + `" t="str"><f` + attrs + `>` + formula + `</f><v>` + value + `</v></c>`
	}
	quoted := `"in a formula` + c + `"`
	first := ooxmltest.Sheet{Name: "S" + c, Data: xlRow(1, shared("A1", 0), xlStr("B1", "own"+c), f("C1", "", quoted, "result"+c)) +
		xlRow(2, xlStr("A2", "x"), f("B2", ` t="shared" ref="B2:B3" si="0"`, quoted, "x"), shared("C2", 2)) +
		xlRow(3, xlStr("A3", "y"), f("B3", ` t="shared" si="0"`, "", "z"), f("C3", "", quoted, "")) +
		xlRow(6, xlStr("A6", "apart"+c)) + xlRow(7, xlStr("A7", "under"+c), xlStr("C7", "beside"+c)),
		Extra: c1Extra(c)}
	second := ooxmltest.Sheet{Name: "T" + c, Data: xlRow(1, xlStr("A1", "x"), shared("B1", 3)) + xlRow(2, xlStr("A2", "end"+c))}
	pkg := ooxmltest.Xlsx(first, second).WithSharedStrings("shared"+c, "never given"+c+c, "both"+c, "last"+c)
	pkg.Rel(firstSheet, relBase+"comments", "../comments1.xml")
	pkg.Add("xl/comments1.xml", ctComments, `<comments xmlns="`+ooxmltest.NSSheet+`"><authors><author>Ada</author></authors><commentList>`+
		`<comment ref="A1" authorId="0"><text><t>said`+c+`</t></text></comment><comment ref="A7" authorId="0"><text><t>answered`+c+`</t></text></comment></commentList></comments>`)
	pkg.RelID(firstSheet, "rIdD", relBase+"drawing", "../drawings/drawing1.xml")
	shape := func(id, row int, descr string, paras ...string) string {
		text := ""
		for _, p := range paras {
			text += ooxmltest.DrawPara(p)
		}
		return fmt.Sprintf(`<xdr:twoCellAnchor><xdr:from><xdr:col>5</xdr:col><xdr:colOff>0</xdr:colOff><xdr:row>%d</xdr:row><xdr:rowOff>0</xdr:rowOff></xdr:from>`+
			`<xdr:to><xdr:col>7</xdr:col><xdr:colOff>0</xdr:colOff><xdr:row>%d</xdr:row><xdr:rowOff>0</xdr:rowOff></xdr:to>`+
			`<xdr:sp><xdr:nvSpPr><xdr:cNvPr id="%d" name="Shape" descr="%s"/><xdr:cNvSpPr/></xdr:nvSpPr><xdr:spPr/><xdr:txBody><a:bodyPr/>%s</xdr:txBody></xdr:sp><xdr:clientData/></xdr:twoCellAnchor>`, row, row+2, id, descr, text)
	}
	pkg.Add("xl/drawings/drawing1.xml", ctDrawing, drawingHeader+shape(2, 10, "", "a box"+c, "second"+c)+shape(3, 20, "", "third"+c)+`</xdr:wsDr>`)
	pkg.WithCore(`<dc:title>title` + c + `</dc:title>`)
	return pkg.Bytes()
}

// c1ExcelBinary is a binary workbook with c in its texts, as c1Excel.
func c1ExcelBinary(c string) []byte {
	in := ooxmltest.Fmla(ptgStr("in a formula"+c), nil)
	first := ooxmltest.XlsbSheet{Name: "S" + c, Data: ooxmltest.Join(
		ooxmltest.Row(0, 0, 300), ooxmltest.Cell(ooxmltest.XCellIsst, 0, 0, ooxmltest.U32(0)), ooxmltest.Cell(ooxmltest.XCellSt, 1, 0, ooxmltest.WStr("own"+c)),
		ooxmltest.Cell(ooxmltest.XFmlaString, 2, 0, ooxmltest.WStr("result"+c), in),
		ooxmltest.Row(1, 0, 300), ooxmltest.Cell(ooxmltest.XCellIsst, 1, 0, ooxmltest.U32(2)),
		ooxmltest.Cell(ooxmltest.XFmlaString, 2, 0, ooxmltest.WStr("x"), in),
		ooxmltest.Row(5, 0, 300), ooxmltest.Cell(ooxmltest.XCellSt, 0, 0, ooxmltest.WStr("apart"+c)), ooxmltest.Cell(ooxmltest.XCellSt, 2, 0, ooxmltest.WStr("beside"+c)),
		ooxmltest.Row(6, 0, 300), ooxmltest.Cell(ooxmltest.XCellSt, 0, 0, ooxmltest.WStr("under"+c)),
	), After: ooxmltest.Join(ooxmltest.Rec(573),
		ooxmltest.Rec(ooxmltest.XDVal, ooxmltest.U32(3|0x80), ooxmltest.U32(1), ooxmltest.Rect(0, 0, 0, 0), ooxmltest.WStr(""), ooxmltest.WStr(""), ooxmltest.WStr(""), ooxmltest.WStr(""),
			ooxmltest.U32(uint32(len(ptgStr("one"+c+",two"+c)))), ptgStr("one"+c+",two"+c), ooxmltest.U32(0), ooxmltest.U32(0), ooxmltest.U32(0)),
		ooxmltest.Rec(574))}
	second := ooxmltest.XlsbSheet{Name: "T" + c, Data: ooxmltest.Join(ooxmltest.Row(0, 0, 300),
		ooxmltest.Cell(ooxmltest.XCellIsst, 1, 0, ooxmltest.U32(3)),
		ooxmltest.Row(1, 0, 300), ooxmltest.Cell(ooxmltest.XCellSt, 0, 0, ooxmltest.WStr("end"+c)))}
	pkg := ooxmltest.Xlsb(nil, []string{"shared" + c, "never given" + c + c, "both" + c, "last" + c}, nil, first, second)
	pkg.XlsbComments("xl/worksheets/sheet1.bin", [4]string{"0", "0", "Ann", "said" + c}, [4]string{"6", "0", "Ann", "answered" + c})
	return pkg.Bytes()
}

// c1PowerPoint is a presentation with c in the texts of its slides, their
// notes and comments, and the descriptions of their pictures.
func c1PowerPoint(t *testing.T, c string) []byte {
	cell := func(s string) string {
		return `<a:tc><a:txBody><a:bodyPr/>` + ooxmltest.DrawPara(s+c) + `</a:txBody></a:tc>`
	}
	rows := ""
	for i := range 4 {
		rows += `<a:tr h="100">` + cell(fmt.Sprintf("cell%d", i)) + cell(fmt.Sprintf("more%d", i)) + `</a:tr>`
	}
	table := `<p:graphicFrame><p:nvGraphicFramePr><p:cNvPr id="9" name="T"/><p:cNvGraphicFramePr/><p:nvPr/></p:nvGraphicFramePr><p:xfrm><a:off x="0" y="3000000"/><a:ext cx="100" cy="100"/></p:xfrm>` +
		`<a:graphic><a:graphicData uri="http://schemas.openxmlformats.org/drawingml/2006/table"><a:tbl><a:tblGrid/>` + rows + `</a:tbl></a:graphicData></a:graphic></p:graphicFrame>`
	pkg := deck(
		ooxmltest.Slide{Shapes: ooxmltest.Shape(2, ph("title", -1), "", ooxmltest.TextBody(dpara("", plain("Title"+c)))) +
			ooxmltest.TextShape(3, 10, 10, 300, 40, "first"+c, "second"+c, "third"+c) + table + picture(4, "rIdP", "a picture"+c, 10, 400, 30, 20, ""),
			Notes: noteShapes(dpara("", plain("spoken"+c)), dpara("", plain("and"+c)))},
		ooxmltest.Slide{Shapes: ooxmltest.TextShape(2, 10, 10, 300, 40, "other"+c)})
	pkg.RelID("ppt/slides/slide1.xml", "rIdP", ooxmltest.RelImage, "../media/image1.png")
	pkg.AddBytes("ppt/media/image1.png", "image/png", pngBytes(t, 3, 2))
	pkg.Rel("ppt/slides/slide1.xml", relBase+"comments", "../comments/comment1.xml")
	pkg.Add("ppt/comments/comment1.xml", ooxmltest.CTSlideComments, `<p:cmLst`+ooxmltest.PresNS+`>`+
		`<p:cm authorId="0" idx="1"><p:pos x="10" y="10"/><p:text>said`+c+`</p:text></p:cm><p:cm authorId="0" idx="2"><p:pos x="10" y="10"/><p:text>again`+c+`</p:text></p:cm></p:cmLst>`)
	pkg.Rel("ppt/presentation.xml", relBase+"commentAuthors", "commentAuthors.xml")
	pkg.Add("ppt/commentAuthors.xml", "application/xml", `<p:cmAuthorLst`+ooxmltest.PresNS+`><p:cmAuthor id="0" name="A`+c+`"/><p:cmAuthor id="1" name="silent`+c+`"/></p:cmAuthorLst>`)
	pkg.WithCore(`<dc:title>title` + c + `</dc:title>`)
	return pkg.Bytes()
}

// c1Visio is a drawing with c in its texts: shapes, a master's text on
// two of them, bullets, shape data, comments and a data recordset.
func c1Visio(c string) []byte {
	inst := func(id int, y float64) string {
		return strings.Replace(ooxmltest.VisioShape(id, 1, y, 2, 1, ""), ` Type="Shape"`, ` Type="Shape" Master="1"`, 1)
	}
	data := `<Section N="Property"><Row N="Cost"><Cell N="Label" V="cost` + c + `"/><Cell N="Value" V="three` + c + `"/></Row></Section>`
	bullet := `<Section N="Paragraph"><Row IX="0"><Cell N="Bullet" V="1"/><Cell N="BulletStr" V="` + c + `"/></Row></Section>`
	return ooxmltest.Visio{
		Masters: []ooxmltest.VisioMaster{{Name: "M", Shapes: ooxmltest.VisioShape(5, 0, 0, 2, 1, ooxmltest.VisioText("from the master"+c))}},
		Comments: `<AuthorList><AuthorEntry ID="0" Name="Ann"/></AuthorList><CommentList><CommentEntry AuthorID="0" PageID="0" ShapeID="1">said` + c + `</CommentEntry>` +
			`<CommentEntry AuthorID="0" PageID="1">on two` + c + `</CommentEntry><CommentEntry AuthorID="0" PageID="9">on no page` + c + `</CommentEntry></CommentList>`,
		Recordsets: []ooxmltest.VisioRecordset{{Name: "R", Data: ooxmltest.ADORowset([]string{"A=first" + c, "B=second" + c}, `A="x`+c+`" B="y`+c+`"`, `A="z`+c+`"`, `B="w`+c+`"`)}},
		Pages: []ooxmltest.VisioPage{
			{Name: "One", Shapes: ooxmltest.VisioShape(1, 1, 9, 2, 1, data+ooxmltest.VisioText("one"+c+"\ntwo"+c+"\nthree"+c)) + inst(2, 7) + inst(3, 5) +
				ooxmltest.VisioShape(4, 1, 3, 2, 1, bullet+ooxmltest.VisioText("item"+c))},
			{Name: "Two", Shapes: ooxmltest.VisioShape(1, 1, 1, 2, 1, ooxmltest.VisioText("second page"+c))},
		},
	}.Package().WithCore(`<dc:title>title` + c + `</dc:title>`).Bytes()
}

// A shared string is counted once for the document, however many cells
// give it, and one no cell gives is not counted. Read a sheet at a time,
// the warnings are of the sheets read.
func TestExcelSharedTextCountedOnceWhereGiven(t *testing.T) {
	const c = "\u0092"
	shared := func(ref string, i int) string { return fmt.Sprintf(`<c r="%s" t="s"><v>%d</v></c>`, ref, i) }
	data := ooxmltest.Xlsx(
		ooxmltest.Sheet{Name: "A", Data: xlRow(1, shared("A1", 0)) + xlRow(2, shared("A2", 0))},
		ooxmltest.Sheet{Name: "B", Data: xlRow(1, shared("A1", 0)) + xlRow(2, shared("A2", 2))},
	).WithSharedStrings("first"+c, "never"+c+c+c, "second"+c+c).Bytes()
	check := func(what string, ws []gofastcore.Warning, want int) {
		t.Helper()
		all := ""
		for _, w := range ws {
			if w.Code == gofastcore.WarnTextC1ReadAsWindows1252 {
				all += w.Message + "\n"
			}
		}
		message := ""
		if want > 0 {
			message = gofastcore.C1ReadAsWindows1252Message(want, 0, "the shared strings") + "\n"
		}
		if all != message {
			t.Errorf("%s: the warnings say %q, want %q", what, all, message)
		}
	}
	doc, err := extract(t, data, nil)
	if err != nil {
		t.Fatal(err)
	}
	check("the document", doc.Warnings, 3)

	f, err := gofastooxml.OpenBytes(data, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	check("no sheet read", f.Warnings(), 0)
	for i, want := range []int{1, 3} {
		if _, err := f.Part(context.Background(), i+1); err != nil {
			t.Fatal(err)
		}
		check(fmt.Sprintf("%d sheets read", i+1), f.Warnings(), want)
	}
}
