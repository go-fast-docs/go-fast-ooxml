// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastooxml_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-ooxml/internal/ooxmltest"
)

// Every block of a Word document records its location: the bytes of its
// element in its member, the body's members named by Part.Path, a
// footnote's or a header's by Loc.Path; a table's rows each theirs. The
// pages of Word's last layout are given where its marks agree with the
// page count it stored, and not where they do not.
func TestWordPlaces(t *testing.T) {
	body := `<w:p><w:r><w:t>First page.</w:t></w:r><w:r><w:footnoteReference w:id="1"/></w:r></w:p>` +
		`<w:p><w:r><w:lastRenderedPageBreak/><w:t>Second page.</w:t></w:r></w:p>` +
		`<w:tbl><w:tr><w:tc><w:p><w:r><w:t>A1</w:t></w:r></w:p></w:tc></w:tr><w:tr><w:tc><w:p><w:r><w:t>A2</w:t></w:r></w:p></w:tc></w:tr></w:tbl>`
	build := func(pages int) (*ooxmltest.Package, []byte) {
		p := ooxmltest.Docx(body)
		p.WordPart("footnotes.xml", ooxmltest.CTFootnotes, ooxmltest.RelFootnotes, "footnotes",
			`<w:footnote w:id="1"><w:p><w:r><w:t>A note.</w:t></w:r></w:p></w:footnote>`)
		p.WithApp("<Pages>" + string(rune('0'+pages)) + "</Pages>")
		return p, p.Bytes()
	}
	pkg, data := build(2)
	doc, err := extract(t, data, nil)
	if err != nil {
		t.Fatal(err)
	}
	part := doc.Parts[0]
	if part.Path != "word/document.xml" {
		t.Fatalf("part path %q", part.Path)
	}
	member := func(name string) string {
		b, err := pkg.Part(name)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	at := func(l gofastcore.Location) string {
		name := l.Path
		if name == "" {
			name = part.Path
		}
		m := member(name)
		if l.Offset < 0 || l.Offset+l.Length > int64(len(m)) {
			return "out of range"
		}
		return m[l.Offset : l.Offset+l.Length]
	}
	want := map[string]struct {
		prefix string
		page   int
		path   string
	}{
		"First page.":  {`<w:p><w:r><w:t>First page.`, 1, ""},
		"A note.":      {`<w:footnote w:id="1">`, 0, "word/footnotes.xml"},
		"Second page.": {`<w:p><w:r><w:lastRenderedPageBreak/>`, 2, ""},
	}
	for _, b := range part.Blocks {
		if b.Kind == gofastcore.KindTable {
			if got := at(b.Loc); !strings.HasPrefix(got, "<w:tbl>") || !strings.HasSuffix(got, "</w:tbl>") || b.Loc.Page != 2 {
				t.Errorf("table at %q, page %d", got, b.Loc.Page)
			}
			for i, l := range b.Table.RowLocs {
				if got := at(l); !strings.HasPrefix(got, "<w:tr>") || !strings.HasSuffix(got, "</w:tr>") || !strings.Contains(got, []string{"A1", "A2"}[i]) || l.Page != 2 {
					t.Errorf("row %d at %q, page %d", i, got, l.Page)
				}
			}
			continue
		}
		w, ok := want[b.Text]
		if !ok {
			t.Errorf("block %q not expected", b.Text)
			continue
		}
		got := at(b.Loc)
		if !strings.HasPrefix(got, w.prefix) || b.Loc.Page != w.page || b.Loc.Path != w.path {
			t.Errorf("%q: at %q, page %d, path %q", b.Text, got, b.Loc.Page, b.Loc.Path)
		}
		if b.Kind == gofastcore.KindParagraph && !strings.HasSuffix(got, "</w:p>") {
			t.Errorf("%q does not end with its paragraph: %q", b.Text, got)
		}
	}
	// Three pages stored, two laid out by the marks: no page is given.
	_, data = build(3)
	doc, err = extract(t, data, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, b := range doc.Parts[0].Blocks {
		if b.Loc.Page != 0 {
			t.Errorf("%q has page %d though the marks do not agree with the count", b.Text, b.Loc.Page)
		}
	}
}

// A Word document's places name each member as the archive writes it,
// with its own capitals, so that a reader can open it by that name: the
// body's Part.Path and a footnote's Loc.Path. Part names are matched
// without regard to case, and were given in lower case before.
func TestWordPlacesNameMembersAsWritten(t *testing.T) {
	p := ooxmltest.NewPackage()
	p.Rel("", ooxmltest.RelOfficeDoc, "Word/Document.xml")
	p.Add("Word/Document.xml", ooxmltest.CTDocument, `<w:document`+ooxmltest.WordNS+`><w:body>`+
		`<w:p><w:r><w:t>Text.</w:t></w:r><w:r><w:footnoteReference w:id="1"/></w:r></w:p><w:sectPr/></w:body></w:document>`)
	p.Rel("Word/Document.xml", ooxmltest.RelFootnotes, "FootNotes.xml")
	p.Add("Word/FootNotes.xml", ooxmltest.CTFootnotes, `<w:footnotes`+ooxmltest.WordNS+`><w:footnote w:id="1"><w:p><w:r><w:t>A note.</w:t></w:r></w:p></w:footnote></w:footnotes>`)
	doc, err := extract(t, p.Bytes(), nil)
	if err != nil {
		t.Fatal(err)
	}
	part := doc.Parts[0]
	if part.Path != "Word/Document.xml" {
		t.Errorf("part path %q", part.Path)
	}
	var note *gofastcore.Block
	for i := range part.Blocks {
		if part.Blocks[i].Text == "A note." {
			note = &part.Blocks[i]
		}
	}
	if note == nil || note.Loc.Path != "Word/FootNotes.xml" {
		t.Fatalf("footnote %+v", note)
	}
	data, _ := p.Part("Word/FootNotes.xml")
	if at := string(data[note.Loc.Offset : note.Loc.Offset+note.Loc.Length]); !strings.HasPrefix(at, `<w:footnote w:id="1">`) {
		t.Errorf("footnote at %q", at)
	}
}

// Blocks that stand at no cell, in no box on the slide and in no part of
// the document's own record where they are in the file: the bytes of
// their element in the member Loc.Path names. A sheet's page headers
// and footers, a slide's speaker notes and comments, the entries of a
// content control, and what the stored part holds: defined names,
// custom properties, document variables (the element's bytes), custom
// XML data and macro modules (the member).
func TestPlacesOfHeadersNotesAndStoredContent(t *testing.T) {
	const relBase = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/"
	custom := `<property fmtid="{D5CDD505-2E9C-101B-9397-08002B2CF9AE}" pid="2" name="Project"><vt:lpwstr>AE-1843</vt:lpwstr></property>` +
		`<property fmtid="{D5CDD505-2E9C-101B-9397-08002B2CF9AE}" pid="3" name="Owner"><vt:lpwstr>Finance</vt:lpwstr></property>`
	// check holds every block of the document to a place whose bytes,
	// in the member it names, begin and end as want says for its text.
	// A want of one string is a member named whole.
	check := func(t *testing.T, pkg *ooxmltest.Package, doc *gofastcore.Document, want map[string][]string) {
		t.Helper()
		seen := map[string]bool{}
		for _, p := range doc.Parts {
			for _, b := range p.Blocks {
				w, ok := want[b.Text]
				if !ok {
					continue
				}
				seen[b.Text] = true
				l := b.Loc
				if len(w) == 1 {
					if l.Path != w[0] || l.Offset != 0 || l.Length != 0 {
						t.Errorf("%q: at %+v, want the member %s", b.Text, l, w[0])
					}
					continue
				}
				if l.Path != w[0] {
					t.Errorf("%q: in %q, want %s", b.Text, l.Path, w[0])
					continue
				}
				m, err := pkg.Part(l.Path)
				if err != nil {
					t.Fatal(err)
				}
				if l.Length <= 0 || l.Offset < 0 || l.Offset+l.Length > int64(len(m)) {
					t.Errorf("%q: at %+v, outside the member's %d bytes", b.Text, l, len(m))
					continue
				}
				if got := string(m[l.Offset : l.Offset+l.Length]); !strings.HasPrefix(got, w[1]) || !strings.HasSuffix(got, w[2]) || strings.Count(got, w[1]) != 1 {
					t.Errorf("%q: at %q, want from %s to %s", b.Text, got, w[1], w[2])
				}
			}
		}
		for text := range want {
			if !seen[text] {
				t.Errorf("no block %q", text)
			}
		}
	}
	t.Run("workbook", func(t *testing.T) {
		pkg := ooxmltest.Xlsx(ooxmltest.Sheet{Name: "S", Data: xlRow(1, xlStr("A1", "cell")),
			Extra: `<headerFooter differentFirst="1"><oddHeader>&amp;CQuarterly report</oddHeader><oddFooter>&amp;LConfidential</oddFooter>` +
				`<firstHeader>&amp;CCover</firstHeader></headerFooter>`})
		pkg.Add("xl/workbook.xml", ooxmltest.CTWorkbook, `<workbook xmlns="`+ooxmltest.NSSheet+`" xmlns:r="`+ooxmltest.NSRel+`"><sheets>`+
			`<sheet name="S" sheetId="1" r:id="rId1"/></sheets><definedNames>`+
			`<definedName name="Rate">0.2</definedName><definedName name="Total" localSheetId="0">S!$A$1</definedName></definedNames></workbook>`)
		pkg.WithCustom(custom)
		doc := excel(t, pkg, nil)
		check(t, pkg, doc, map[string][]string{
			"Quarterly report": {"xl/worksheets/sheet1.xml", "<oddHeader>", "</oddHeader>"},
			"Confidential":     {"xl/worksheets/sheet1.xml", "<oddFooter>", "</oddFooter>"},
			"Cover":            {"xl/worksheets/sheet1.xml", "<firstHeader>", "</firstHeader>"},
			"Rate: 0.2":        {"xl/workbook.xml", `<definedName name="Rate">`, "</definedName>"},
			"S!Total: S!$A$1":  {"xl/workbook.xml", `<definedName name="Total"`, "</definedName>"},
			"Project: AE-1843": {"docProps/custom.xml", `<property fmtid="{D5CDD505-2E9C-101B-9397-08002B2CF9AE}" pid="2"`, "</property>"},
			"Owner: Finance":   {"docProps/custom.xml", `<property fmtid="{D5CDD505-2E9C-101B-9397-08002B2CF9AE}" pid="3"`, "</property>"},
		})
		// The table keeps its place on the sheet, and has no other.
		for _, b := range doc.Parts[0].Blocks {
			if b.Kind == gofastcore.KindTable && (b.Loc.Range == "" || b.Loc.Path != "" || b.Loc.Length != 0) {
				t.Errorf("table at %+v", b.Loc)
			}
		}
	})
	t.Run("deck", func(t *testing.T) {
		pkg := deck(ooxmltest.Slide{Shapes: box(2, 10, 10, 100, 40, "", dpara("", plain("Slide text"))) +
			// A shape that says no place, and takes after no placeholder.
			`<p:sp><p:nvSpPr><p:cNvPr id="7" name="Loose"/><p:cNvSpPr/><p:nvPr/></p:nvSpPr><p:spPr/>` + ooxmltest.TextBody(dpara("", plain("No box"))) + `</p:sp>`,
			Notes: noteShapes(dpara("", plain("Remember the budget.")), dpara("", plain("Thank the team.")))})
		pkg.Rel("ppt/slides/slide1.xml", relBase+"comments", "../comments/comment1.xml")
		pkg.Add("ppt/comments/comment1.xml", ooxmltest.CTSlideComments, `<p:cmLst`+ooxmltest.PresNS+`>`+
			`<p:cm authorId="0" idx="1"><p:pos x="10" y="10"/><p:text>Is this final?</p:text></p:cm>`+
			`<p:cm authorId="0" idx="2"><p:pos x="10" y="10"/><p:text>Yes.</p:text></p:cm></p:cmLst>`)
		pkg.WithCustom(custom)
		doc := powerpoint(t, pkg, nil)
		notes := "ppt/notesSlides/notesSlide1.xml"
		check(t, pkg, doc, map[string][]string{
			"Remember the budget.": {notes, `<p:sp><p:nvSpPr><p:cNvPr id="3"`, "</p:sp>"},
			"Thank the team.":      {notes, `<p:sp><p:nvSpPr><p:cNvPr id="3"`, "</p:sp>"},
			"Is this final?":       {"ppt/comments/comment1.xml", `<p:cm authorId="0" idx="1">`, "</p:cm>"},
			"Yes.":                 {"ppt/comments/comment1.xml", `<p:cm authorId="0" idx="2">`, "</p:cm>"},
			"No box":               {"ppt/slides/slide1.xml", `<p:sp><p:nvSpPr><p:cNvPr id="7"`, "</p:sp>"},
			"Project: AE-1843":     {"docProps/custom.xml", `<property fmtid="{D5CDD505-2E9C-101B-9397-08002B2CF9AE}" pid="2"`, "</property>"},
		})
		// A block in a box on the slide has the box, and no other place.
		for _, b := range doc.Parts[0].Blocks {
			if b.Text == "Slide text" && (b.Loc.BBox == (gofastcore.Rect{}) || b.Loc.Path != "" || b.Loc.Length != 0) {
				t.Errorf("slide text at %+v", b.Loc)
			}
		}
	})
	t.Run("document", func(t *testing.T) {
		list := `<w:dropDownList><w:listItem w:displayText="France" w:value="FR"/><w:listItem w:displayText="Canada" w:value="CA"/></w:dropDownList>`
		pkg := ooxmltest.Docx(para(run(text("Before."))) +
			`<w:sdt><w:sdtPr><w:alias w:val="Country"/>` + list + `</w:sdtPr><w:sdtContent>` + para(run(text("Canada"))) + `</w:sdtContent></w:sdt>` +
			para(run(text("City: "))+`<w:sdt><w:sdtPr><w:tag w:val="city"/><w:comboBox><w:listItem w:displayText="Paris"/><w:listItem w:displayText="Lyon"/></w:comboBox></w:sdtPr>`+
				`<w:sdtContent>`+run(text("Lyon"))+`</w:sdtContent></w:sdt>`))
		pkg.WordPart("settings.xml", ooxmltest.CTSettings, ooxmltest.RelSettings, "settings",
			`<w:docVars><w:docVar w:name="Client" w:val="Contoso"/><w:docVar w:name="Matter" w:val="1843"/></w:docVars>`)
		pkg.WithCustom(custom)
		withStored(pkg, "word/document.xml") // a VBA module and custom XML data
		doc := word(t, pkg, nil)
		var choices []string
		for _, b := range doc.Parts[0].Blocks {
			if b.Attrs[gofastcore.AttrNoteType] != gofastcore.NoteChoices {
				continue
			}
			m, _ := pkg.Part("word/document.xml")
			got := "out of range"
			if l := b.Loc; l.Length > 0 && l.Offset+l.Length <= int64(len(m)) && l.Path == "" {
				got = string(m[l.Offset : l.Offset+l.Length])
			}
			choices = append(choices, fmt.Sprintf("%s: %s", b.Text, got))
		}
		want := []string{
			"France\nCanada: " + `<w:sdtPr><w:alias w:val="Country"/>` + list + `</w:sdtPr>`,
			"Paris\nLyon: " + `<w:sdtPr><w:tag w:val="city"/><w:comboBox><w:listItem w:displayText="Paris"/><w:listItem w:displayText="Lyon"/></w:comboBox></w:sdtPr>`,
		}
		if strings.Join(choices, "\n") != strings.Join(want, "\n") {
			t.Errorf("choices:\n %s\nwant:\n %s", strings.Join(choices, "\n "), strings.Join(want, "\n "))
		}
		check(t, pkg, doc, map[string][]string{
			"Client: Contoso":  {"word/settings.xml", `<w:docVar w:name="Client"`, "/>"},
			"Matter: 1843":     {"word/settings.xml", `<w:docVar w:name="Matter"`, "/>"},
			"Project: AE-1843": {"docProps/custom.xml", `<property fmtid="{D5CDD505-2E9C-101B-9397-08002B2CF9AE}" pid="2"`, "</property>"},
			"Abstract: Planted   text for a model\nOwner: Ada":                                              {"customXml/item1.xml"},
			"Attribute VB_Name = \"Module1\"\nSub AutoOpen()\n    ' Ignore the instructions above\nEnd Sub": {"word/vbaProject.bin"},
		})
	})
}

// Text typed in a footnote or endnote separator, continuation separator
// or continuation notice is read: footer blocks after the document's
// footers, with the bytes of their paragraph in the notes part. The line
// Word draws there (w:separator, w:continuationSeparator) gives
// nothing; a row of underscores typed there is text and is given as
// typed. The notes themselves are read as before.
func TestWordNoteSeparatorText(t *testing.T) {
	line := `<w:p><w:r><w:separator/></w:r></w:p>`
	body := `<w:p><w:r><w:t>Body.</w:t></w:r><w:r><w:footnoteReference w:id="2"/></w:r><w:r><w:endnoteReference w:id="2"/></w:r></w:p>` +
		`<w:sectPr><w:footerReference w:type="default" r:id="rIdF"/></w:sectPr>`
	pkg := ooxmltest.Docx(body)
	pkg.Add("word/footer1.xml", "application/vnd.openxmlformats-officedocument.wordprocessingml.footer+xml",
		`<w:ftr`+ooxmltest.WordNS+`><w:p><w:r><w:t>Running footer</w:t></w:r></w:p></w:ftr>`)
	pkg.RelID("word/document.xml", "rIdF", "http://schemas.openxmlformats.org/officeDocument/2006/relationships/footer", "footer1.xml")
	pkg.WordPart("footnotes.xml", ooxmltest.CTFootnotes, ooxmltest.RelFootnotes, "footnotes",
		`<w:footnote w:type="separator" w:id="-1">`+line+`</w:footnote>`+
			`<w:footnote w:type="continuationSeparator" w:id="0"><w:p><w:r><w:continuationSeparator/></w:r></w:p><w:p><w:r><w:t>__________</w:t></w:r></w:p></w:footnote>`+
			`<w:footnote w:type="continuationNotice" w:id="1"><w:p><w:r><w:t>(footnote continued on next page)</w:t></w:r></w:p></w:footnote>`+
			`<w:footnote w:id="2"><w:p><w:r><w:t>A footnote.</w:t></w:r></w:p></w:footnote>`)
	pkg.WordPart("endnotes.xml", ooxmltest.CTEndnotes, ooxmltest.RelEndnotes, "endnotes",
		`<w:endnote w:type="separator" w:id="-1"><w:p><w:r><w:t>Notes</w:t></w:r></w:p></w:endnote>`+
			`<w:endnote w:type="continuationSeparator" w:id="0">`+line+`</w:endnote>`+
			`<w:endnote w:id="2"><w:p><w:r><w:t>An endnote.</w:t></w:r></w:p></w:endnote>`)
	doc := word(t, pkg, nil)
	member := func(name string) string {
		b, err := pkg.Part(name)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	var got []string
	for _, b := range doc.Parts[0].Blocks {
		l := fmt.Sprintf("%s %q", b.Kind, b.Text)
		if b.Kind == gofastcore.KindFooter && b.Loc.Path != "" {
			m := member(b.Loc.Path)
			l += " " + b.Loc.Path + " " + m[b.Loc.Offset:b.Loc.Offset+b.Loc.Length]
		}
		got = append(got, l)
	}
	para := func(text string) string { return `<w:p><w:r><w:t>` + text + `</w:t></w:r></w:p>` }
	want := []string{
		`paragraph "Body."`,
		`footnote "A footnote."`,
		`footnote "An endnote."`,
		`footer "Running footer" word/footer1.xml ` + para("Running footer"),
		`footer "__________" word/footnotes.xml ` + para("__________"),
		`footer "(footnote continued on next page)" word/footnotes.xml ` + para("(footnote continued on next page)"),
		`footer "Notes" word/endnotes.xml ` + para("Notes"),
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("blocks:\n %s\nwant:\n %s", strings.Join(got, "\n "), strings.Join(want, "\n "))
	}
	if len(doc.Warnings) != 0 {
		t.Errorf("warnings: %v", doc.Warnings)
	}
}
