// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastooxml_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/go-fast-docs/go-fast-ooxml/internal/ooxmltest"
)

// langList is a list whose three levels are numbered in the formats made
// of a language's words and suffixes (ECMA-376 Part 1, ST_NumberFormat:
// "of the run language"): ordinal, cardinalText, ordinalText. levelRPr is
// the content of the run properties of each level.
func langList(levelRPr string) string {
	var sb strings.Builder
	sb.WriteString(`<w:abstractNum w:abstractNumId="0">`)
	for i, format := range []string{"ordinal", "cardinalText", "ordinalText"} {
		fmt.Fprintf(&sb, `<w:lvl w:ilvl="%d"><w:start w:val="1"/><w:numFmt w:val="%s"/><w:lvlText w:val="%%%d"/><w:rPr>%s</w:rPr></w:lvl>`, i, format, i+1, levelRPr)
	}
	sb.WriteString(`</w:abstractNum><w:num w:numId="1"><w:abstractNumId w:val="0"/></w:num>`)
	return sb.String()
}

// langItem is a paragraph of langList at a level, in a paragraph style
// (or none), with markRPr the content of the run properties of its
// paragraph mark and runRPr that of the run properties of its text.
func langItem(level int, style, markRPr, runRPr, text string) string {
	var sb strings.Builder
	sb.WriteString(`<w:p><w:pPr>`)
	if style != "" {
		sb.WriteString(`<w:pStyle w:val="` + style + `"/>`)
	}
	fmt.Fprintf(&sb, `<w:numPr><w:ilvl w:val="%d"/><w:numId w:val="1"/></w:numPr>`, level)
	if markRPr != "" {
		sb.WriteString(`<w:rPr>` + markRPr + `</w:rPr>`)
	}
	sb.WriteString(`</w:pPr><w:r>`)
	if runRPr != "" {
		sb.WriteString(`<w:rPr>` + runRPr + `</w:rPr>`)
	}
	sb.WriteString(`<w:t>` + text + `</w:t></w:r></w:p>`)
	return sb.String()
}

func wLang(tag string) string { return `<w:lang w:val="` + tag + `"/>` }

func langDefaults(tag string) string {
	return `<w:docDefaults><w:rPrDefault><w:rPr>` + wLang(tag) + `</w:rPr></w:rPrDefault></w:docDefaults>`
}

// The labels of the four items every case below has: two at the first
// level, one at the second, one at the third.
var (
	labelsFrench  = []string{"1er", "2e", "Un", "Premier"}
	labelsEnglish = []string{"1st", "2nd", "One", "First"}
)

// TestWordListLabelLanguage: the ordinal, cardinalText and ordinalText
// labels of a list are written in the language the file states for the
// label: that of the numbering level's run properties, else of the
// paragraph mark's own, else of the character style the mark names, else
// of the paragraph's style, else of the document defaults; French for a
// French tag of any region, English for every other language and for
// none (go-fast-core's numbering.Lists.Language). Before, they were
// English whatever the file said: the cases marked french failed.
func TestWordListLabelLanguage(t *testing.T) {
	const normal = `<w:style w:type="paragraph" w:default="1" w:styleId="Normal"><w:name w:val="Normal"/></w:style>`
	cases := []struct {
		name             string
		styles           string // the content of w:styles
		level            string // the run properties of the levels
		style, mark, run string // of each item: its style, its mark's and its text's run properties
		want             []string
	}{
		{name: "French document defaults", styles: langDefaults("fr-FR") + normal, want: labelsFrench},
		{name: "French default paragraph style", styles: `<w:style w:type="paragraph" w:default="1" w:styleId="Normal"><w:name w:val="Normal"/><w:rPr>` + wLang("fr") + `</w:rPr></w:style>`, want: labelsFrench},
		{name: "Canadian French inherited by the paragraph's style, English defaults",
			styles: langDefaults("en-US") + normal +
				`<w:style w:type="paragraph" w:styleId="Base"><w:name w:val="Base"/><w:basedOn w:val="Normal"/><w:rPr>` + wLang("fr-CA") + `</w:rPr></w:style>` +
				`<w:style w:type="paragraph" w:styleId="Item"><w:name w:val="Item"/><w:basedOn w:val="Base"/></w:style>`,
			style: "Item", want: labelsFrench},
		{name: "French paragraph mark, English style and defaults",
			styles: langDefaults("en-US") + `<w:style w:type="paragraph" w:default="1" w:styleId="Normal"><w:name w:val="Normal"/><w:rPr>` + wLang("en-GB") + `</w:rPr></w:style>`,
			mark:   wLang("fr-FR"), want: labelsFrench},
		{name: "Belgian French character style of the paragraph mark, by inheritance, English style",
			styles: langDefaults("en-US") + `<w:style w:type="paragraph" w:default="1" w:styleId="Normal"><w:name w:val="Normal"/><w:rPr>` + wLang("en-GB") + `</w:rPr></w:style>` +
				`<w:style w:type="character" w:styleId="Fr"><w:name w:val="Fr"/><w:rPr>` + wLang("fr-BE") + `</w:rPr></w:style>` +
				`<w:style w:type="character" w:styleId="Mark"><w:name w:val="Mark"/><w:basedOn w:val="Fr"/></w:style>`,
			mark: `<w:rStyle w:val="Mark"/>`, want: labelsFrench},
		{name: "Swiss French numbering level, English mark, style and defaults",
			styles: langDefaults("en-US") + normal, level: wLang("fr-CH"), mark: wLang("en-US"), want: labelsFrench},
		{name: "a mark with only an East Asian and a complex script language states none: French defaults",
			styles: langDefaults("fr-FR") + normal, mark: `<w:lang w:eastAsia="ja-JP" w:bidi="ar-SA"/>`, want: labelsFrench},

		// English, as before the change.
		{name: "English numbering level in a French document", styles: langDefaults("fr-FR") + normal, level: wLang("en-GB"), want: labelsEnglish},
		{name: "English paragraph mark in a French style", styles: langDefaults("fr-FR") + normal, mark: wLang("en-US"), want: labelsEnglish},
		{name: "English character style of the mark in a French style",
			styles: langDefaults("fr-FR") + normal + `<w:style w:type="character" w:styleId="En"><w:name w:val="En"/><w:rPr>` + wLang("en-US") + `</w:rPr></w:style>`,
			mark:   `<w:rStyle w:val="En"/>`, want: labelsEnglish},
		{name: "English paragraph style, French defaults",
			styles: langDefaults("fr-FR") + `<w:style w:type="paragraph" w:default="1" w:styleId="Normal"><w:name w:val="Normal"/><w:rPr>` + wLang("en-US") + `</w:rPr></w:style>`, want: labelsEnglish},
		{name: "German document", styles: langDefaults("de-DE") + normal, want: labelsEnglish},
		{name: "a language that only begins with fr", styles: langDefaults("fry-NL") + normal, want: labelsEnglish},
		{name: "no language stated", styles: normal, want: labelsEnglish},
		{name: "no styles part", want: labelsEnglish},
		{name: "French text, no language of the label: the language of a run of the text is not the label's", styles: normal, run: wLang("fr-FR"), want: labelsEnglish},
		{name: "French as East Asian and complex script language only", styles: `<w:docDefaults><w:rPrDefault><w:rPr><w:lang w:eastAsia="fr-FR" w:bidi="fr-FR"/></w:rPr></w:rPrDefault></w:docDefaults>` + normal, want: labelsEnglish},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			body := langItem(0, c.style, c.mark, c.run, "a") + langItem(0, c.style, c.mark, c.run, "b") +
				langItem(1, c.style, c.mark, c.run, "c") + langItem(2, c.style, c.mark, c.run, "d")
			pkg := ooxmltest.Docx(body).WithNumbering(langList(c.level))
			if c.styles != "" {
				pkg = pkg.WithStyles(c.styles)
			}
			expectBlocks(t, word(t, pkg, nil),
				`list_item[1] ordered {`+c.want[0]+`} "a"`,
				`list_item[1] ordered {`+c.want[1]+`} "b"`,
				`list_item[2] ordered {`+c.want[2]+`} "c"`,
				`list_item[3] ordered {`+c.want[3]+`} "d"`)
		})
	}
}

// TestWordListLabelLanguageEachItem: the language is each item's own. A
// French item between English ones in one list is numbered in French,
// and the ones around it in English; a level an instance overrides
// (w:lvlOverride) states the language of that instance's labels. The
// other formats are written the same in every language.
func TestWordListLabelLanguageEachItem(t *testing.T) {
	numbering := `<w:abstractNum w:abstractNumId="0">` +
		`<w:lvl w:ilvl="0"><w:start w:val="1"/><w:numFmt w:val="ordinalText"/><w:lvlText w:val="%1"/></w:lvl>` +
		`<w:lvl w:ilvl="1"><w:start w:val="1"/><w:numFmt w:val="lowerRoman"/><w:lvlText w:val="%1 (%2)"/></w:lvl></w:abstractNum>` +
		`<w:num w:numId="1"><w:abstractNumId w:val="0"/></w:num>` +
		`<w:num w:numId="2"><w:abstractNumId w:val="0"/><w:lvlOverride w:ilvl="0"><w:lvl w:ilvl="0"><w:start w:val="1"/><w:numFmt w:val="cardinalText"/><w:lvlText w:val="%1"/><w:rPr>` + wLang("fr-FR") + `</w:rPr></w:lvl></w:lvlOverride></w:num>`
	item := func(numID, level int, mark, text string) string {
		return strings.Replace(langItem(level, "", mark, "", text), `<w:numId w:val="1"/>`, fmt.Sprintf(`<w:numId w:val="%d"/>`, numID), 1)
	}
	pkg := ooxmltest.Docx(item(1, 0, "", "one") + item(1, 0, wLang("fr-FR"), "deux") + item(1, 1, wLang("fr-FR"), "sous") + item(1, 0, "", "three") +
		item(2, 0, "", "quatre")).WithNumbering(numbering)
	expectBlocks(t, word(t, pkg, nil),
		`list_item[1] ordered {First} "one"`,
		`list_item[1] ordered {Deuxième} "deux"`,
		`list_item[2] ordered {Deuxième (i)} "sous"`,
		`list_item[1] ordered {Third} "three"`,
		`list_item[1] ordered {Quatre} "quatre"`)
}

// TestWordListLabelLanguage2003: a WordprocessingML 2003 document states
// the language the same way (w:lang in the default paragraph style, as
// Word 2003 writes it), and its lists are numbered in it.
func TestWordListLabelLanguage2003(t *testing.T) {
	build := func(tag string) []byte {
		lang := ""
		if tag != "" {
			lang = `<w:rPr><w:lang w:val="` + tag + `" w:fareast="EN-US" w:bidi="AR-SA"/></w:rPr>`
		}
		head := `<w:lists><w:listDef w:listDefId="0">` +
			`<w:lvl w:ilvl="0"><w:start w:val="1"/><w:nfc w:val="5"/><w:lvlText w:val="%1"/></w:lvl>` +
			`<w:lvl w:ilvl="1"><w:start w:val="1"/><w:nfc w:val="6"/><w:lvlText w:val="%2"/></w:lvl>` +
			`<w:lvl w:ilvl="2"><w:start w:val="1"/><w:nfc w:val="7"/><w:lvlText w:val="%3"/></w:lvl>` +
			`</w:listDef><w:list w:ilfo="1"><w:ilst w:val="0"/></w:list></w:lists>` +
			`<w:styles><w:style w:type="paragraph" w:default="on" w:styleId="Normal"><w:name w:val="Normal"/>` + lang + `</w:style></w:styles>`
		item := func(level int, text string) string {
			return fmt.Sprintf(`<w:p><w:pPr><w:listPr><w:ilvl w:val="%d"/><w:ilfo w:val="1"/></w:listPr></w:pPr><w:r><w:t>%s</w:t></w:r></w:p>`, level, text)
		}
		return wordDoc(head, item(0, "a")+item(0, "b")+item(1, "c")+item(2, "d"))
	}
	for _, c := range []struct {
		tag  string
		want []string
	}{{"FR", labelsFrench}, {"EN-US", labelsEnglish}, {"", labelsEnglish}} {
		doc, _ := readWord(t, build(c.tag), nil)
		expectBlocks(t, doc,
			`list_item[1] ordered {`+c.want[0]+`} "a"`,
			`list_item[1] ordered {`+c.want[1]+`} "b"`,
			`list_item[2] ordered {`+c.want[2]+`} "c"`,
			`list_item[3] ordered {`+c.want[3]+`} "d"`)
	}
}

// TestWordNoteNumberLanguage: a note's number in a format made of a
// language's words is written in the language of the run that refers to
// the note: its own, else its character style's, else its paragraph's
// style's, else the document defaults'. Before, it was English.
func TestWordNoteNumberLanguage(t *testing.T) {
	const normal = `<w:style w:type="paragraph" w:default="1" w:styleId="Normal"><w:name w:val="Normal"/></w:style>`
	charStyle := `<w:style w:type="character" w:styleId="Ref"><w:name w:val="Ref"/><w:rPr>` + wLang("fr-CA") + `</w:rPr></w:style>`
	for _, c := range []struct {
		name, format, styles, run, first, second string
	}{
		{"French defaults, ordinal", "ordinal", langDefaults("fr-FR") + normal, "", "1er", "2e"},
		{"French defaults, words", "cardinalText", langDefaults("fr-FR") + normal, "", "Un", "Deux"},
		{"French style", "ordinalText", langDefaults("en-US") + strings.Replace(normal, `</w:style>`, `<w:rPr>`+wLang("fr-BE")+`</w:rPr></w:style>`, 1), "", "Premier", "Deuxième"},
		{"the second run is French", "ordinalText", langDefaults("en-US") + normal, wLang("fr-FR"), "First", "Deuxième"},
		{"the second run is in a French character style", "ordinalText", langDefaults("en-US") + normal + charStyle, `<w:rStyle w:val="Ref"/>`, "First", "Deuxième"},
		{"the second run is English", "ordinalText", langDefaults("fr-FR") + normal, wLang("en-US"), "Premier", "Second"},
		{"no language", "ordinalText", normal, "", "First", "Second"},
		{"decimal", "decimal", langDefaults("fr-FR") + normal, "", "1", "2"},
	} {
		body := `<w:p><w:r><w:t>Body.</w:t></w:r><w:r><w:footnoteReference w:id="2"/></w:r><w:r><w:rPr>` + c.run + `</w:rPr><w:footnoteReference w:id="3"/></w:r></w:p>` +
			`<w:sectPr><w:footnotePr><w:numFmt w:val="` + c.format + `"/></w:footnotePr></w:sectPr>`
		pkg := ooxmltest.Docx(body).WithStyles(c.styles)
		pkg.WordPart("footnotes.xml", ooxmltest.CTFootnotes, ooxmltest.RelFootnotes, "footnotes",
			`<w:footnote w:id="2"><w:p><w:r><w:t>a</w:t></w:r></w:p></w:footnote><w:footnote w:id="3"><w:p><w:r><w:t>b</w:t></w:r></w:p></w:footnote>`)
		t.Run(c.name, func(t *testing.T) {
			expectBlocks(t, word(t, pkg, nil), `paragraph "Body."`, `footnote {`+c.first+`} "a"`, `footnote {`+c.second+`} "b"`)
		})
	}
}
