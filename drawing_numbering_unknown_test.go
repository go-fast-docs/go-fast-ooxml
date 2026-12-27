// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastooxml_test

import (
	"strings"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/numbering"
	"github.com/go-fast-docs/go-fast-ooxml/internal/ooxmltest"
)

// unknownSchemes returns the document's warnings of a numbering format
// not known, and fails if a part has one: a presentation and a workbook
// say it once, of the document.
func unknownSchemes(t *testing.T, doc *gofastcore.Document) []gofastcore.Warning {
	t.Helper()
	var out []gofastcore.Warning
	for _, w := range doc.Warnings {
		if w.Code == gofastcore.WarnTextNumberingFormatUnknown {
			out = append(out, w)
		}
	}
	for _, p := range doc.Parts {
		for _, w := range p.Warnings {
			if w.Code == gofastcore.WarnTextNumberingFormatUnknown {
				t.Errorf("part %d has the warning %+v", p.Number, w)
			}
		}
	}
	return out
}

// The automatic number of a list item on a slide (a:buAutoNum) in a
// scheme that is not known is written in digits with a full stop, and the
// presentation says so once, with go-fast-core's
// text.numbering_format_unknown: one number for each label given, of the
// slide's own text, counted by slide and joined in the order of the
// slides, so that the warning is the same for any number of workers. Text
// that is given no label is not counted: a cell of a table, the speaker's
// notes, what the layout puts on every slide.
func TestPowerPointNumberingSchemeUnknown(t *testing.T) {
	num := func(typ, text string) string {
		return dpara(`<a:pPr><a:buAutoNum type="`+typ+`"/></a:pPr>`, plain(text))
	}
	cell := `<a:tc><a:txBody><a:bodyPr/>` + num("hindiNumPeriod", "in a cell") + `</a:txBody></a:tc>`
	table := `<p:graphicFrame><p:nvGraphicFramePr><p:cNvPr id="9" name="Table"/><p:cNvGraphicFramePr/><p:nvPr/></p:nvGraphicFramePr>` +
		`<p:xfrm><a:off x="0" y="5000000"/><a:ext cx="100" cy="100"/></p:xfrm>` +
		`<a:graphic><a:graphicData uri="http://schemas.openxmlformats.org/drawingml/2006/table"><a:tbl><a:tblGrid><a:gridCol w="100"/></a:tblGrid>` +
		`<a:tr h="100">` + cell + `</a:tr></a:tbl></a:graphicData></a:graphic></p:graphicFrame>`
	build := func() *ooxmltest.Package {
		return ooxmltest.Pptx(
			ooxmltest.Slide{Shapes: box(2, 10, 10, 300, 200, "",
				num("ea1JpnKorPeriod", "one"), num("ea1JpnKorPeriod", "two"), num("arabicPeriod", "known")) + table},
			ooxmltest.Slide{Shapes: box(2, 10, 10, 300, 200, "", num("thaiNumPeriod", "three"), num("thaiNumPeriod", "four")),
				Notes: ooxmltest.Shape(2, ph("body", 1), "", ooxmltest.TextBody(num("arabic2Minus", "a note")))},
			ooxmltest.Slide{Shapes: box(2, 10, 10, 300, 200, "", dpara("", plain("no list")))},
		).Master("", testMaster(), "", testTxStyles).
			Layout("", testLayout()+box(20, 10, 400, 300, 50, "", num("hebrew2Minus", "on every slide")), "")
	}
	var u numbering.UnknownFormats
	u.Add("ea1JpnKorPeriod", 2)
	u.Add("thaiNumPeriod", 2)
	want := u.Message()
	for _, workers := range []int{1, 4} {
		doc := powerpoint(t, build(), &gofastcore.Options{Workers: workers})
		expectSlides(t, doc,
			`slide 1 ""`,
			`  list_item[1] <1.> "one"`,
			`  list_item[1] <2.> "two"`,
			`  list_item[1] <1.> "known"`, // another scheme begins another list
			`  table name=Table [["in a cell"]]`,
			`  footer "on every slide"`,
			`slide 2 ""`,
			`  list_item[1] <1.> "three"`,
			`  list_item[1] <2.> "four"`,
			`  footer "on every slide"`,
			`  note "a note" type=speaker`,
			`slide 3 ""`,
			`  paragraph "no list"`,
			`  footer "on every slide"`,
		)
		ws := unknownSchemes(t, doc)
		if len(ws) != 1 || ws[0].Message != want || ws[0].Severity != gofastcore.SeverityWarning {
			t.Errorf("workers %d: warnings %+v\nwant one, %q", workers, ws, want)
		}
	}

	// Schemes that are all known say nothing.
	doc := powerpoint(t, deck(ooxmltest.Slide{Shapes: box(2, 10, 10, 300, 200, "",
		num("arabicPeriod", "one"), num("circleNumWdBlackPlain", "two"), num("romanLcParenBoth", "three"))}), nil)
	if ws := unknownSchemes(t, doc); len(ws) != 0 {
		t.Errorf("known schemes: %+v", ws)
	}
	if got := strings.Join(renderSlides(doc, false), "\n"); !strings.Contains(got, "<\u2776>") {
		t.Errorf("the number in a black circle is missing:\n%s", got)
	}
}

// The same of the text of a shape on a sheet: the workbook says once how
// many numbers of its drawings' list items are in schemes not known, the
// sheets joined in their order.
func TestExcelNumberingSchemeUnknown(t *testing.T) {
	shape := func(paras ...string) string {
		return drawingHeader +
			`<xdr:twoCellAnchor><xdr:from><xdr:col>1</xdr:col><xdr:colOff>0</xdr:colOff><xdr:row>1</xdr:row><xdr:rowOff>0</xdr:rowOff></xdr:from>` +
			`<xdr:to><xdr:col>4</xdr:col><xdr:colOff>0</xdr:colOff><xdr:row>4</xdr:row><xdr:rowOff>0</xdr:rowOff></xdr:to>` +
			`<xdr:sp><xdr:nvSpPr><xdr:cNvPr id="2" name="Shape"/><xdr:cNvSpPr/></xdr:nvSpPr><xdr:spPr/><xdr:txBody><a:bodyPr/><a:lstStyle/>` +
			strings.Join(paras, "") + `</xdr:txBody></xdr:sp><xdr:clientData/></xdr:twoCellAnchor></xdr:wsDr>`
	}
	num := func(typ, text string) string {
		return `<a:p><a:pPr><a:buAutoNum type="` + typ + `"/></a:pPr><a:r><a:t>` + text + `</a:t></a:r></a:p>`
	}
	build := func() *ooxmltest.Package {
		pkg := ooxmltest.Xlsx(
			ooxmltest.Sheet{Name: "One", Data: xlRow(1, xlStr("A1", "cell")), Extra: `<drawing r:id="rId1"/>`},
			ooxmltest.Sheet{Name: "Two", Data: xlRow(1, xlStr("A1", "cell")), Extra: `<drawing r:id="rId1"/>`})
		pkg.Rel("xl/worksheets/sheet1.xml", relBase+"drawing", "../drawings/drawing1.xml")
		pkg.Rel("xl/worksheets/sheet2.xml", relBase+"drawing", "../drawings/drawing2.xml")
		pkg.Add("xl/drawings/drawing1.xml", ctDrawing, shape(num("thaiAlphaPeriod", "one"), num("thaiAlphaPeriod", "two")))
		pkg.Add("xl/drawings/drawing2.xml", ctDrawing, shape(num("hindiNumPeriod", "three"), num("alphaLcPeriod", "known"), num("thaiAlphaPeriod", "four")))
		return pkg
	}
	var u numbering.UnknownFormats
	u.Add("thaiAlphaPeriod", 3)
	u.Add("hindiNumPeriod", 1)
	want := u.Message()
	for _, workers := range []int{1, 4} {
		doc := excel(t, build(), &gofastcore.Options{Workers: workers})
		var got []string
		for _, b := range doc.AllBlocks() {
			if b.Kind == gofastcore.KindListItem {
				got = append(got, b.Marker+" "+b.Text)
			}
		}
		if s := strings.Join(got, "|"); s != "1. one|2. two|1. three|a. known|1. four" {
			t.Errorf("workers %d: list items %q", workers, s)
		}
		ws := unknownSchemes(t, doc)
		if len(ws) != 1 || ws[0].Message != want || ws[0].Severity != gofastcore.SeverityWarning {
			t.Errorf("workers %d: warnings %+v\nwant one, %q", workers, ws, want)
		}
	}
}
