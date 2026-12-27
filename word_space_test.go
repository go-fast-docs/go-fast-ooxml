// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastooxml_test

import (
	"testing"

	"github.com/go-fast-docs/go-fast-ooxml/internal/ooxmltest"
)

// xml:space="preserve" on the root element of a Word part is in force in
// every w:t of it, as programs that make a Word file of a PDF write it:
// each space between two words is a w:t of its own, with no mark. A w:t
// that says "default" ends it for itself; a part whose root does not say it
// drops the white space at the ends of a w:t, whatever the document's root
// says.
func TestWordSpaceKeptByRoot(t *testing.T) {
	const words = `<w:p><w:r><w:t>two</w:t></w:r><w:r><w:t> </w:t></w:r><w:r><w:t>words</w:t></w:r></w:p>`
	const mark = ` xml:space="preserve"`
	document := func(attr string) *ooxmltest.Package {
		pkg := ooxmltest.NewPackage()
		pkg.Rel("", ooxmltest.RelOfficeDoc, "word/document.xml")
		note := `<w:p><w:r><w:t>noted</w:t></w:r><w:r><w:footnoteReference w:id="1"/></w:r></w:p>`
		pkg.Add("word/document.xml", ooxmltest.CTDocument, `<w:document`+ooxmltest.WordNS+attr+`><w:body>`+words+
			`<w:p><w:r><w:t>not</w:t></w:r><w:r><w:t xml:space="default"> kept</w:t></w:r></w:p>`+note+`</w:body></w:document>`)
		return pkg
	}
	notes := func(pkg *ooxmltest.Package, attr string) *ooxmltest.Package {
		pkg.Rel("word/document.xml", ooxmltest.RelFootnotes, "footnotes.xml")
		return pkg.Add("word/footnotes.xml", ooxmltest.CTFootnotes, `<w:footnotes`+ooxmltest.WordNS+attr+`><w:footnote w:id="1">`+words+`</w:footnote></w:footnotes>`)
	}
	expectBlocks(t, word(t, notes(document(mark), ""), nil),
		`paragraph "two words"`,
		`paragraph "notkept"`,
		`paragraph "noted"`,
		`footnote {1} "twowords"`,
	)
	expectBlocks(t, word(t, notes(document(""), mark), nil),
		`paragraph "twowords"`,
		`paragraph "notkept"`,
		`paragraph "noted"`,
		`footnote {1} "two words"`,
	)

	// A header is a part of its own.
	for attr, want := range map[string]string{"": `header "twowords"`, mark: `header "two words"`} {
		pkg := ooxmltest.NewPackage()
		pkg.Rel("", ooxmltest.RelOfficeDoc, "word/document.xml")
		id := pkg.Rel("word/document.xml", ooxmltest.RelHeader, "header1.xml")
		pkg.Add("word/header1.xml", ooxmltest.CTHeader, `<w:hdr`+ooxmltest.WordNS+attr+`>`+words+`</w:hdr>`)
		pkg.Add("word/document.xml", ooxmltest.CTDocument, `<w:document`+ooxmltest.WordNS+`><w:body>`+ooxmltest.Para("body")+
			`<w:sectPr><w:headerReference w:type="default" r:id="`+id+`"/></w:sectPr></w:body></w:document>`)
		expectBlocks(t, word(t, pkg, nil), want, `paragraph "body"`)
	}
}
