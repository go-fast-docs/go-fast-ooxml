package gofastooxml_test

import (
	"fmt"
	"github.com/go-fast-docs/go-fast-core/numbering"
	"strings"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-ooxml/internal/ooxmltest"
)

// A label number written in decimal because its numbering format is not
// known is counted, by the format's name, and the part says so once with
// go-fast-core's text.numbering_format_unknown: the numbers of the labels
// given, of list items, headings and notes; not those of a label that
// counts in its list and is not given (an empty paragraph, a title).
func TestWordNumberingFormatUnknown(t *testing.T) {
	num := `<w:abstractNum w:abstractNumId="0">` +
		`<w:lvl w:ilvl="0"><w:start w:val="1"/><w:numFmt w:val="hebrew1"/><w:lvlText w:val="%1."/></w:lvl>` +
		`<w:lvl w:ilvl="1"><w:start w:val="1"/><w:numFmt w:val="thaiLetters"/><w:lvlText w:val="%1.%2)"/></w:lvl></w:abstractNum>` +
		`<w:abstractNum w:abstractNumId="1"><w:lvl w:ilvl="0"><w:start w:val="1"/><w:numFmt w:val="upperRoman"/><w:lvlText w:val="%1."/></w:lvl></w:abstractNum>` +
		`<w:num w:numId="1"><w:abstractNumId w:val="0"/></w:num><w:num w:numId="2"><w:abstractNumId w:val="1"/></w:num>`
	numbered := func(style, text string) string {
		pStyle := ""
		if style != "" {
			pStyle = `<w:pStyle w:val="` + style + `"/>`
		}
		r := ""
		if text != "" {
			r = run(`<w:t>` + text + `</w:t>`)
		}
		return `<w:p><w:pPr>` + pStyle + `<w:numPr><w:ilvl w:val="0"/><w:numId w:val="1"/></w:numPr></w:pPr>` + r + `</w:p>`
	}
	body := ooxmltest.ListPara(1, 0, "one") +
		numbered("", "") + // counts in its list, and has no label to give
		numbered("Title", "a title") + // counts too; a title has no label
		numbered("Heading1", "a heading") + // a numbered heading keeps its number
		ooxmltest.ListPara(1, 1, "nested") +
		ooxmltest.ListPara(2, 0, "roman") +
		`<w:p><w:r><w:t>Body.</w:t></w:r><w:r><w:footnoteReference w:id="2"/></w:r><w:r><w:footnoteReference w:id="3"/></w:r></w:p>` +
		`<w:sectPr><w:footnotePr><w:numFmt w:val="chineseCounting"/></w:footnotePr></w:sectPr>`
	pkg := ooxmltest.Docx(body).WithNumbering(num).WithStyles(wordStyles)
	pkg.WordPart("footnotes.xml", ooxmltest.CTFootnotes, ooxmltest.RelFootnotes, "footnotes",
		`<w:footnote w:id="2"><w:p><w:r><w:t>First note.</w:t></w:r></w:p></w:footnote>`+
			`<w:footnote w:id="3"><w:p><w:r><w:t>Second note.</w:t></w:r></w:p></w:footnote>`)
	doc := word(t, pkg, nil)
	expectBlocks(t, doc,
		`list_item[1] ordered {1.} "one"`,
		`heading[1] "a title" style=title`,
		`heading[1] {4.} "a heading"`,
		`list_item[2] ordered {4.1)} "nested"`,
		`list_item[1] ordered {I.} "roman"`,
		`paragraph "Body."`,
		`footnote {1} "First note."`,
		`footnote {2} "Second note."`,
	)
	// "1." and "4." are one number each in hebrew1, "4.1)" one in hebrew1
	// and one in thaiLetters, and the two notes are in chineseCounting.
	var u numbering.UnknownFormats
	u.Add("hebrew1", 3)
	u.Add("thaiLetters", 1)
	u.Add("chineseCounting", 2)
	want := u.Message()
	n := 0
	for _, w := range doc.Parts[0].Warnings {
		if w.Code != gofastcore.WarnTextNumberingFormatUnknown {
			continue
		}
		n++
		if w.Severity != gofastcore.SeverityWarning || w.Message != want {
			t.Errorf("warning %+v\nwant message %q", w, want)
		}
	}
	if n != 1 {
		t.Errorf("%d warnings of a numbering format not known, want 1: %+v", n, doc.Parts[0].Warnings)
	}

	// A document whose formats are all known says nothing.
	doc = word(t, ooxmltest.Docx(ooxmltest.ListPara(2, 0, "roman")).WithNumbering(num), nil)
	if doc.Parts[0].Has(gofastcore.WarnTextNumberingFormatUnknown) {
		t.Errorf("a known format is flagged: %+v", doc.Parts[0].Warnings)
	}
}

// A WordprocessingML 2003 file gives a level's format as a number
// (w:nfc), Word's own ([MS-OSHARED] 2.2.1.3, MSONFC). Each code has the
// name a .docx gives the format, so that a format go-fast-core knows is
// written as it asks (9 is chicago, 18 the numbers in circles), and one
// it does not know is counted and flagged under its name; a code the
// table does not have is flagged as "nfc" and the code, and a value that
// is no number as "nfc" and the value. None is passed off as decimal; an
// empty value is decimal, as a level with no w:nfc is. The names are
// go-fast-core's (numbering.FormatOfCode).
func TestWordML2003NumberingFormatUnknown(t *testing.T) {
	level := func(id int, nfc string) string {
		return fmt.Sprintf(`<w:listDef w:listDefId="%d"><w:lvl w:ilvl="0"><w:start w:val="1"/><w:nfc w:val="%s"/><w:lvlText w:val="%%1."/></w:lvl></w:listDef>`, id, nfc)
	}
	codes := []string{"45", "60", "18", "9", "40", "x", "8", "", "256"}
	lists, body := `<w:lists>`, ""
	for i, c := range codes {
		lists += level(i, c)
	}
	for i := range codes {
		lists += fmt.Sprintf(`<w:list w:ilfo="%d"><w:ilst w:val="%d"/></w:list>`, i+1, i)
		for range 2 {
			body += fmt.Sprintf(`<w:p><w:pPr><w:listPr><w:ilvl w:val="0"/><w:ilfo w:val="%d"/></w:listPr></w:pPr><w:r><w:t>item</w:t></w:r></w:p>`, i+1)
		}
	}
	lists += `</w:lists>`
	doc, _ := readWord(t, wordDoc(wordStyles2003+lists, body), nil)
	var got []string
	for _, b := range doc.Parts[0].Blocks {
		got = append(got, b.Marker)
	}
	want := []string{"1.", "2.", "1.", "2.", "\u2460.", "\u2461.", "*.", "\u2020.", "1.", "2.", "1.", "2.", "1.", "2.", "1.", "2.", "1.", "2."}
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("labels %q\nwant   %q", got, want)
	}
	var u numbering.UnknownFormats
	u.Add("hebrew1", 2)
	u.Add("nfc60", 2)
	u.Add("nfcx", 2)
	u.Add("hex", 2)
	u.Add("nfc256", 2)
	n := 0
	for _, w := range doc.Parts[0].Warnings {
		if w.Code == gofastcore.WarnTextNumberingFormatUnknown {
			n++
			if w.Message != u.Message() {
				t.Errorf("message %q\nwant    %q", w.Message, u.Message())
			}
		}
	}
	if n != 1 {
		t.Errorf("%d warnings of a numbering format not known, want 1: %+v", n, doc.Parts[0].Warnings)
	}
}

// Only the numbers of labels given are counted: a table row the text
// limit leaves out, and a row deleted with its change tracked, which is
// not given, take back those of their labels, in a table inside a cell
// too. The count is that of the labels in the output.
func TestWordNumberingFormatUnknownInRowsLeftOut(t *testing.T) {
	num := `<w:abstractNum w:abstractNumId="0"><w:lvl w:ilvl="0"><w:start w:val="1"/><w:numFmt w:val="hebrew1"/><w:lvlText w:val="%1."/></w:lvl></w:abstractNum>` +
		`<w:num w:numId="1"><w:abstractNumId w:val="0"/></w:num>`
	cell := func(content string) string { return `<w:tc>` + content + `</w:tc>` }
	row := func(trPr string, cells ...string) string {
		return `<w:tr>` + trPr + strings.Join(cells, "") + `</w:tr>`
	}
	item := func(text string) string { return ooxmltest.ListPara(1, 0, text) }
	var rows strings.Builder
	rows.WriteString(row("", cell(item("first")+item("second"))))
	rows.WriteString(row(`<w:trPr><w:del w:id="1" w:author="a"/></w:trPr>`, cell(item("in a deleted row"))))
	// A table inside a cell, whose own rows are kept or not with the
	// row around them.
	rows.WriteString(row("", cell(`<w:tbl>`+row("", cell(item("inner")))+`</w:tbl><w:p/>`)))
	for i := range 200 {
		rows.WriteString(row("", cell(item(fmt.Sprintf("row %d %s", i, strings.Repeat("x", 40))))))
	}
	body := `<w:tbl>` + rows.String() + `</w:tbl>`
	count := func(doc *gofastcore.Document) (labels int, warned string) {
		var walk func(t *gofastcore.Table)
		walk = func(t *gofastcore.Table) {
			for _, r := range t.Rows {
				for _, c := range r {
					labels += strings.Count(c, ". ") // "1. first": each label is one number, then the text
				}
			}
		}
		for _, b := range doc.AllBlocks() {
			if b.Table != nil {
				walk(b.Table)
			}
		}
		for _, w := range doc.Parts[0].Warnings {
			if w.Code == gofastcore.WarnTextNumberingFormatUnknown {
				warned = w.Message
			}
		}
		return labels, warned
	}
	for _, limit := range []int64{0, 6000, 2000} {
		opts := &gofastcore.Options{}
		opts.Limits.MaxTextBytes = limit
		doc, err := extract(t, ooxmltest.Docx(body).WithNumbering(num).Bytes(), opts)
		if err != nil {
			t.Fatal(err)
		}
		labels, warned := count(doc)
		var u numbering.UnknownFormats
		u.Add("hebrew1", labels)
		if labels == 0 || warned != u.Message() {
			t.Errorf("limit %d: %d labels given, warning %q\nwant %q", limit, labels, warned, u.Message())
		}
		if limit == 0 && labels != 203 {
			t.Errorf("no limit: %d labels given, want 203 (2, 1 in the inner table, 200; none of the deleted row)", labels)
		}
		if limit != 0 && (labels >= 203 || !doc.Parts[0].Has(gofastcore.WarnLimitExceeded)) {
			t.Errorf("limit %d: %d labels given; the table is not cut", limit, labels)
		}
	}
}
