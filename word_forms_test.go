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

// formBlocks writes the body's blocks one to a line: kind, text, and the
// attributes a form gives (note type, field, control).
func formBlocks(doc *gofastcore.Document) []string {
	var out []string
	for _, b := range doc.Parts[0].Blocks {
		if b.Attrs[gofastcore.AttrStored] == gofastcore.StoredFieldCode && b.Attrs[gofastcore.AttrField] == "" {
			continue // the code of a field, tested elsewhere
		}
		line := fmt.Sprintf("%s %q", b.Kind, b.Text)
		for _, k := range []string{gofastcore.AttrNoteType, gofastcore.AttrField, "control"} {
			if v := b.Attrs[k]; v != "" {
				line += " " + k + "=" + v
			}
		}
		out = append(out, line)
	}
	return out
}

// A drop-down list or combo box gives its entries as a choices note after
// the block it stands in, its name in Attrs["field"], as go-fast-rtf and
// go-fast-odf give theirs: a content control (w:sdt with w:dropDownList
// or w:comboBox) named by its title (w:alias) or else its tag, and a
// legacy drop-down form field (FORMDROPDOWN, w:ffData/w:ddList) named by
// w:ffData/w:name. What is chosen is the text shown, as before.
func TestWordDropDowns(t *testing.T) {
	sdt := func(props, content string) string {
		return `<w:sdt><w:sdtPr>` + props + `</w:sdtPr><w:sdtContent>` + content + `</w:sdtContent></w:sdt>`
	}
	list := `<w:dropDownList><w:listItem w:displayText="France" w:value="FR"/><w:listItem w:displayText="Canada" w:value="CA"/><w:listItem w:value="Belgique"/></w:dropDownList>`
	legacy := run(`<w:fldChar w:fldCharType="begin"><w:ffData><w:name w:val="Reponse"/><w:enabled/><w:ddList><w:result w:val="1"/>`+
		`<w:listEntry w:val="Oui"/><w:listEntry w:val="Non"/></w:ddList></w:ffData></w:fldChar>`) +
		run(`<w:instrText xml:space="preserve"> FORMDROPDOWN </w:instrText>`) + run(`<w:fldChar w:fldCharType="separate"/>`) +
		run(text("Non")) + run(`<w:fldChar w:fldCharType="end"/>`)
	body := para(run(text("Pays : "))+sdt(`<w:alias w:val="Pays"/><w:tag w:val="country"/>`+list, run(text("France")))) +
		sdt(`<w:tag w:val="ville"/><w:comboBox><w:listItem w:displayText="Paris"/><w:listItem w:displayText="Lyon"/></w:comboBox>`, para(run(text("Lyon")))) +
		para(run(text("Accord : "))+legacy) +
		para(run(text("Plain text control: "))+sdt(`<w:alias w:val="Name"/><w:text/>`, run(text("Ada"))))
	doc := word(t, ooxmltest.Docx(body), nil)
	want := []string{
		`paragraph "Pays : France"`,
		`note "France\nCanada\nBelgique" type=choices field=Pays`,
		`paragraph "Lyon"`,
		`note "Paris\nLyon" type=choices field=ville`,
		`paragraph "Accord : Non"`,
		`note "FORMDROPDOWN" type=field field=Reponse`,
		`note "Oui\nNon" type=choices field=Reponse`,
		`paragraph "Plain text control: Ada"`,
	}
	if got := formBlocks(doc); strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("blocks:\n %s\nwant:\n %s", strings.Join(got, "\n "), strings.Join(want, "\n "))
	}
	if warned(doc, gofastcore.WarnInputUnreadContent) {
		t.Errorf("warnings %+v", doc.Warnings)
	}
}

// A legacy drop-down form field has no result runs: the entry chosen is
// in its data, and is text where the field stands: the entry w:result
// names (counted from 0, an entry with no text counted too), else the
// one w:default names, else the first. The choices note stays. A field
// with result text keeps it; an entry the list does not have gives
// nothing.
func TestWordLegacyDropDownChosenEntry(t *testing.T) {
	drop := func(name, list, result string) string {
		return run(`<w:fldChar w:fldCharType="begin"><w:ffData><w:name w:val="`+name+`"/><w:enabled/><w:ddList>`+list+`</w:ddList></w:ffData></w:fldChar>`) +
			run(`<w:instrText xml:space="preserve"> FORMDROPDOWN </w:instrText>`) + run(`<w:fldChar w:fldCharType="separate"/>`) +
			result + run(`<w:fldChar w:fldCharType="end"/>`)
	}
	entries := `<w:listEntry w:val="Red"/><w:listEntry w:val=""/><w:listEntry w:val="Green"/><w:listEntry w:val="Blue"/>`
	// With no separator, as Word writes the field.
	bare := run(`<w:fldChar w:fldCharType="begin"><w:ffData><w:name w:val="Bare"/><w:ddList><w:result w:val="3"/>`+entries+`</w:ddList></w:ffData></w:fldChar>`) +
		run(`<w:instrText xml:space="preserve"> FORMDROPDOWN </w:instrText>`) + run(`<w:fldChar w:fldCharType="end"/>`)
	body := para(run(text("Result: "))+drop("R", `<w:result w:val="2"/><w:default w:val="3"/>`+entries, "")+run(text("."))) +
		para(run(text("Default: "))+drop("D", `<w:default w:val="3"/>`+entries, "")+run(text("."))) +
		para(run(text("First: "))+drop("F", entries, "")+run(text("."))) +
		para(run(text("Bare: "))+bare+run(text("."))) +
		para(run(text("Written after: "))+drop("A", entries+`<w:result w:val="3"/>`, "")+run(text("."))) +
		para(run(text("Shown: "))+drop("S", `<w:result w:val="2"/>`+entries, run(text("Shown text")))+run(text("."))) +
		para(run(text("Past the list: "))+drop("P", `<w:result w:val="9"/>`+entries, "")+run(text("."))) +
		para(run(text("No text: "))+drop("N", `<w:result w:val="1"/>`+entries, "")+run(text(".")))
	doc := word(t, ooxmltest.Docx(body), nil)
	want := []string{
		`paragraph "Result: Green."`, `note "FORMDROPDOWN" type=field field=R`, `note "Red\nGreen\nBlue" type=choices field=R`,
		`paragraph "Default: Blue."`, `note "FORMDROPDOWN" type=field field=D`, `note "Red\nGreen\nBlue" type=choices field=D`,
		`paragraph "First: Red."`, `note "FORMDROPDOWN" type=field field=F`, `note "Red\nGreen\nBlue" type=choices field=F`,
		`paragraph "Bare: Blue."`, `note "FORMDROPDOWN" type=field field=Bare`, `note "Red\nGreen\nBlue" type=choices field=Bare`,
		`paragraph "Written after: Blue."`, `note "FORMDROPDOWN" type=field field=A`, `note "Red\nGreen\nBlue" type=choices field=A`,
		`paragraph "Shown: Shown text."`, `note "FORMDROPDOWN" type=field field=S`, `note "Red\nGreen\nBlue" type=choices field=S`,
		`paragraph "Past the list: ."`, `note "FORMDROPDOWN" type=field field=P`, `note "Red\nGreen\nBlue" type=choices field=P`,
		`paragraph "No text: ."`, `note "FORMDROPDOWN" type=field field=N`, `note "Red\nGreen\nBlue" type=choices field=N`,
	}
	if got := formBlocks(doc); strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("blocks:\n %s\nwant:\n %s", strings.Join(got, "\n "), strings.Join(want, "\n "))
	}
	// The same document costs what its text and blocks cost, and reads
	// the same with spans.
	ooxmltest.CheckDocument(t, word(t, ooxmltest.Docx(body), &gofastcore.Options{Spans: true}))
}

// A ticked check box gives a block "checked" after its paragraph, with
// its name in Attrs["field"] and Attrs["control"] "checkbox", as
// go-fast-odf gives a form control's state: a legacy FORMCHECKBOX field
// (w:ffData/w:checkBox, w:checked or w:default) and a check box content
// control (w14:checkbox). One that is not ticked gives nothing more than
// its paragraph.
func TestWordCheckBoxes(t *testing.T) {
	legacy := func(name, state string) string {
		return run(`<w:fldChar w:fldCharType="begin"><w:ffData><w:name w:val="`+name+`"/><w:enabled/><w:checkBox><w:sizeAuto/>`+state+`</w:checkBox></w:ffData></w:fldChar>`) +
			run(`<w:instrText xml:space="preserve"> FORMCHECKBOX </w:instrText>`) + run(`<w:fldChar w:fldCharType="separate"/>`) + run(`<w:fldChar w:fldCharType="end"/>`)
	}
	box := func(alias, checked, glyph string) string {
		return `<w:sdt><w:sdtPr><w:alias w:val="` + alias + `"/><w14:checkbox xmlns:w14="http://schemas.microsoft.com/office/word/2010/wordml"><w14:checked w14:val="` + checked + `"/></w14:checkbox></w:sdtPr>` +
			`<w:sdtContent>` + run(text(glyph)) + `</w:sdtContent></w:sdt>`
	}
	body := para(legacy("Agree", `<w:default w:val="0"/><w:checked/>`)+run(text(" I agree"))) +
		para(legacy("News", `<w:default w:val="0"/>`)+run(text(" Send news"))) +
		para(legacy("Old", `<w:default w:val="1"/>`)+run(text(" Default ticked"))) +
		para(box("Paid", "1", "☒")+run(text(" Paid"))) +
		para(box("Sent", "0", "☐")+run(text(" Sent")))
	want := []string{
		`paragraph "I agree"`,
		`note "FORMCHECKBOX" type=field field=Agree`,
		`paragraph "checked" field=Agree control=checkbox`,
		`paragraph "Send news"`,
		`note "FORMCHECKBOX" type=field field=News`,
		`paragraph "Default ticked"`,
		`note "FORMCHECKBOX" type=field field=Old`,
		`paragraph "checked" field=Old control=checkbox`,
		`paragraph "☒ Paid"`,
		`paragraph "checked" field=Paid control=checkbox`,
		`paragraph "☐ Sent"`,
	}
	if got := formBlocks(word(t, ooxmltest.Docx(body), nil)); strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("blocks:\n %s\nwant:\n %s", strings.Join(got, "\n "), strings.Join(want, "\n "))
	}
}

// The text of WordArt (v:textpath string; a watermark is one) is the
// shape's text, a paragraph a line after the paragraph the shape is
// anchored in, a line of the header in a header, as go-fast-msbin and
// go-fast-rtf give it.
func TestWordWordArt(t *testing.T) {
	art := func(text string) string {
		return run(`<w:pict><v:shape id="PowerPlusWaterMarkObject1" type="#_x0000_t136" style="position:absolute;width:400pt;height:100pt">` +
			`<v:textpath style="font-family:&quot;Calibri&quot;" string="` + text + `"/></v:shape></w:pict>`)
	}
	pkg := ooxmltest.Docx(para(run(text("Body.")) + art("Draft&#10;copy")))
	pkg.WordPart("header1.xml", ooxmltest.CTHeader, ooxmltest.RelHeader, "hdr", para(art("CONFIDENTIEL")))
	got := formBlocks(word(t, pkg, nil))
	want := []string{`header "CONFIDENTIEL"`, `paragraph "Body."`, `paragraph "Draft"`, `paragraph "copy"`}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("blocks:\n %s\nwant:\n %s", strings.Join(got, "\n "), strings.Join(want, "\n "))
	}
}

// A header or footer whose text is that of one already given and shown
// is not given again, as go-fast-msbin and go-fast-odf give them: two
// sections with parts of their own that say the same give it once.
// Headers come before the body and footers after it.
func TestWordHeadersOnce(t *testing.T) {
	pkg := ooxmltest.Docx(para(run(text("Body."))))
	pkg.WordPart("header1.xml", ooxmltest.CTHeader, ooxmltest.RelHeader, "hdr", para(run(text("Société Générale"))))
	pkg.WordPart("header2.xml", ooxmltest.CTHeader, ooxmltest.RelHeader, "hdr", para(run(text("Société Générale"))))
	pkg.WordPart("header3.xml", ooxmltest.CTHeader, ooxmltest.RelHeader, "hdr", para(run(text("Annexe"))))
	pkg.WordPart("footer1.xml", ooxmltest.CTFooter, ooxmltest.RelFooter, "ftr", para(run(text("Page"))))
	pkg.WordPart("footer2.xml", ooxmltest.CTFooter, ooxmltest.RelFooter, "ftr", para(run(text("Page"))))
	got := formBlocks(word(t, pkg, nil))
	want := []string{`header "Société Générale"`, `header "Annexe"`, `paragraph "Body."`, `footer "Page"`}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("blocks:\n %s\nwant:\n %s", strings.Join(got, "\n "), strings.Join(want, "\n "))
	}
}
