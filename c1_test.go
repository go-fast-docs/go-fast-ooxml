// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastooxml_test

import (
	"strings"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-ooxml/internal/ooxmltest"
)

// A code point from U+0080 to U+009F is read as the windows-1252
// character of its value, and U+0085 is the ellipsis, not white space,
// wherever the library gives text; go-fast-core's
// text.c1_read_as_windows_1252 says how many, in core's words.

// c1Warned reports whether ws holds text.c1_read_as_windows_1252 for
// mapped code points read and replaced replaced, in where.
func c1Warned(ws []gofastcore.Warning, mapped, replaced int, where string) bool {
	want := gofastcore.C1ReadAsWindows1252Message(mapped, replaced, where)
	for _, w := range ws {
		if w.Code == gofastcore.WarnTextC1ReadAsWindows1252 && w.Severity == gofastcore.SeverityWarning && w.Message == want {
			return true
		}
	}
	return false
}

// controlsWarned is the same for text.control_characters_removed.
func controlsWarned(ws []gofastcore.Warning, n int, where string) bool {
	want := gofastcore.ControlCharactersRemovedMessage(n, where)
	for _, w := range ws {
		if w.Code == gofastcore.WarnTextControlCharactersRemoved && w.Severity == gofastcore.SeverityInfo && w.Message == want {
			return true
		}
	}
	return false
}

func TestWordC1ReadAsWindows1252(t *testing.T) {
	raw := func(s string) string { return `<w:t xml:space="preserve">` + s + `</w:t>` }
	body := para(run(raw("800.000 &#128; d&#146;or&#133;"))) +
		para(run(raw("L. 761&#143;1 &#7;"))) +
		// A field's code ends in U+0085: it is the code's last character.
		para(`<w:fldSimple w:instr=" QUOTE &quot;a&#133;&quot; &#133; ">`+run(raw("a"))+`</w:fldSimple>`)
	pkg := ooxmltest.Docx(body).
		WithCore(`<dc:subject>&#133; 5 &#128; &#144;&#133;</dc:subject>`).
		WithCustom(`<property fmtid="x" pid="2" name="Co&#150;t"><vt:lpwstr>&#145;x&#146;&#1;</vt:lpwstr></property>`)
	doc := word(t, pkg, &gofastcore.Options{})
	expectBlocks(t, doc,
		"paragraph \"800.000 \u20ac d\u2019or\u2026\"",
		"paragraph \"L. 761\ufffd1\"",
		`paragraph "a"`,
		"note \"QUOTE \\\"a\u2026\\\" \u2026\" stored=field_code type=field",
	)
	ws := doc.Parts[0].Warnings
	// Four in the body's text and two in the field's code; one replaced.
	if !c1Warned(ws, 5, 1, "") {
		t.Errorf("no warning of 5 read and 1 replaced in the text: %+v", ws)
	}
	if !controlsWarned(ws, 1, "") {
		t.Errorf("no warning of 1 control character removed: %+v", ws)
	}
	if got, want := doc.Metadata.Subject, "\u2026 5 \u20ac \ufffd\u2026"; got != want {
		t.Errorf("subject %q, want %q", got, want)
	}
	if !c1Warned(doc.Warnings, 3, 1, "the document properties") {
		t.Errorf("no warning of 3 read and 1 replaced in the document properties: %+v", doc.Warnings)
	}
	stored := doc.Parts[len(doc.Parts)-1]
	found := false
	for _, b := range stored.Blocks {
		found = found || (b.Attrs[gofastcore.AttrName] == "Co\u2013t" && b.Text == "Co\u2013t: \u2018x\u2019")
	}
	if !found {
		t.Errorf("custom property: %+v", stored.Blocks)
	}
	if !c1Warned(stored.Warnings, 3, 0, "the custom properties") || !controlsWarned(stored.Warnings, 1, "the custom properties") {
		t.Errorf("the stored part's warnings: %+v", stored.Warnings)
	}
}

func TestExcelC1ReadAsWindows1252(t *testing.T) {
	data := `<row r="1">` +
		`<c r="A1" t="s"><v>0</v></c>` +
		ooxmltest.InlineCell("B1", "\u0085 5 \u0080\u0085") +
		`<c r="C1" t="str"><f>"a&#133;"&amp;"&#157;" </f><v>a&#133;&#157;</v></c>` +
		`</row>`
	sheet := ooxmltest.Sheet{Name: "S", Data: data,
		Extra: `<headerFooter><oddHeader>&amp;C&#150; secret &#133;</oddHeader></headerFooter>`}
	pkg := ooxmltest.Xlsx(sheet).WithSharedStrings("d\u0092or_x0080_")
	doc := excel(t, pkg, &gofastcore.Options{Cells: true})
	p := doc.Parts[0]
	var table *gofastcore.Table
	header := ""
	for i := range p.Blocks {
		switch b := &p.Blocks[i]; b.Kind {
		case gofastcore.KindTable:
			table = b.Table
		case gofastcore.KindHeader:
			header = b.Text
		}
	}
	if table == nil || len(table.Rows) != 1 {
		t.Fatalf("no table of one row: %+v", p.Blocks)
	}
	if got, want := strings.Join(table.Rows[0], "|"), "d\u2019or\u20ac|\u2026 5 \u20ac\u2026|a\u2026\ufffd"; got != want {
		t.Errorf("cells %q, want %q", got, want)
	}
	if want := "\u2013 secret \u2026"; header != want {
		t.Errorf("page header %q, want %q", header, want)
	}
	formula := ""
	for _, d := range table.Cells {
		if d.Formula != "" {
			formula = d.Formula
		}
	}
	if want := "\"a\u2026\"&\"\ufffd\" "; formula != want {
		t.Errorf("formula %q, want %q", formula, want)
	}
	// The inline string 3, the formula's result 1 and 1 replaced, the
	// formula 1 and 1 replaced, the header 2.
	if !c1Warned(p.Warnings, 7, 2, "") {
		t.Errorf("the sheet's warnings: %+v", p.Warnings)
	}
	if !c1Warned(doc.Warnings, 2, 0, "the shared strings") {
		t.Errorf("the workbook's warnings: %+v", doc.Warnings)
	}
}

func TestPowerPointC1ReadAsWindows1252(t *testing.T) {
	doc := powerpoint(t, deck(ooxmltest.Slide{
		Shapes: ooxmltest.TextShape(2, 10, 10, 300, 40, "prix\u0085 5 \u0080", "\u008d\u0085"),
	}), nil)
	p := doc.Parts[0]
	sameLines(t, "blocks", lines(p), []string{"paragraph prix\u2026 5 \u20ac", "paragraph \ufffd\u2026"})
	if !c1Warned(p.Warnings, 3, 1, "") {
		t.Errorf("the slide's warnings: %+v", p.Warnings)
	}
}

func TestVisioC1ReadAsWindows1252(t *testing.T) {
	v := ooxmltest.Visio{Pages: []ooxmltest.VisioPage{{Name: "P", Shapes: ooxmltest.VisioShape(1, 1, 1, 4, 2, `<Text>&#133;d&#146;or&#133;</Text>`)}}}
	p := visio(t, v, nil).Parts[0]
	sameLines(t, "blocks", lines(p), []string{"paragraph \u2026d\u2019or\u2026"})
	if !c1Warned(p.Warnings, 3, 0, "") {
		t.Errorf("the page's warnings: %+v", p.Warnings)
	}
}
