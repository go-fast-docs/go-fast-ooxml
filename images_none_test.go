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

// With Options.ImagesNone there are no image blocks, and a picture's
// alternative text, text its author wrote, is kept as a note of type
// attribute where the image block would stand, with the format's own
// name for the text in Attrs["attribute"] (go-fast-core's documentation, The
// model: note types, and Options). The tests below read each document
// with pictures and with none and hold the two against each other.

// altLines writes the blocks of every part, one to a line: kind, text,
// attributes and location. With images (none false) each image block is
// written as the note ImagesNone must give in its place, with the
// attribute name the caller expects for it, in order (names), and an
// image with no alternative text is left out; with none, the blocks are
// written as they are. The two lists are then the same exactly when
// every picture with alternative text gave one note, at the image's
// place, and nothing else changed.
func altLines(t *testing.T, doc *gofastcore.Document, none bool, names []string) []string {
	t.Helper()
	var out []string
	for p := range doc.Parts {
		part := &doc.Parts[p]
		out = append(out, fmt.Sprintf("%s %d", part.Kind, part.Number))
		for i := range part.Blocks {
			b := &part.Blocks[i]
			kind, attrs := b.Kind.String(), ""
			switch {
			case b.Image != nil && none:
				t.Errorf("an image block with ImagesNone: %q", b.Text)
			case b.Image != nil && strings.TrimSpace(b.Text) == "":
				continue
			case b.Image != nil:
				if len(names) == 0 {
					t.Fatalf("no attribute name expected for the picture %q", b.Text)
				}
				kind, attrs = "note", " attribute="+names[0]+" type=attribute"
				names = names[1:]
			default:
				if b.Attrs[gofastcore.AttrNoteType] == gofastcore.NoteAttribute {
					attrs = " attribute=" + b.Attrs["attribute"] + " type=attribute"
					if len(b.Spans) != 0 || b.Image != nil || len(b.Attrs) != 2 {
						t.Errorf("the attribute note %q has spans, an image or other attributes: %v", b.Text, b.Attrs)
					}
				}
			}
			// The note has the display reasons of the image block.
			out = append(out, fmt.Sprintf("  %s %q%s display=%q at %+v", kind, b.Text, attrs, b.Display.String(), b.Loc))
		}
	}
	if !none && len(names) != 0 {
		t.Errorf("%d more pictures with alternative text expected: %q", len(names), names)
	}
	return out
}

// sameButImages checks that what ImagesNone gives (none) is what the
// default gives (meta) with each image block that has alternative text
// replaced by its note, named by names in order, and the others left
// out; and that the same parts say they hold only pictures.
func sameButImages(t *testing.T, meta, none *gofastcore.Document, names ...string) {
	t.Helper()
	want, got := altLines(t, meta, false, names), altLines(t, none, true, nil)
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("with ImagesNone:\n  %s\nwant, from the image blocks:\n  %s", strings.Join(got, "\n  "), strings.Join(want, "\n  "))
	}
	for p := range meta.Parts {
		if a, b := meta.Parts[p].Has(gofastcore.WarnPartImageOnly), none.Parts[p].Has(gofastcore.WarnPartImageOnly); a != b {
			t.Errorf("part %d: part.image_only %v with pictures, %v with none", p+1, a, b)
		}
		if a, b := meta.Parts[p].Has(gofastcore.WarnPartNoText), none.Parts[p].Has(gofastcore.WarnPartNoText); a != b {
			t.Errorf("part %d: part.no_text %v with pictures, %v with none", p+1, a, b)
		}
	}
}

var imagesNone = &gofastcore.Options{Images: gofastcore.ImagesNone}

// TestImagesNoneKeepsAlternativeTextWord: a Word picture's alternative
// text is wp:docPr's descr, else its title; a legacy (VML) picture's is
// its shape's alt, else its v:imagedata's o:title. Each is a note named
// after the attribute it was read from, once: a picture the file holds
// twice, for new readers and for old (mc:AlternateContent), gives the
// note of the one that is read. A picture with no alternative text gives
// nothing. Before, ImagesNone gave none of the notes.
func TestImagesNoneKeepsAlternativeTextWord(t *testing.T) {
	drawing := func(docPr string) string {
		return `<w:drawing><wp:inline><wp:extent cx="914400" cy="457200"/><wp:docPr id="1" name="Picture 1"` + docPr + `/>` +
			`<a:graphic><a:graphicData><pic:pic><pic:blipFill><a:blip r:embed="rId1"/></pic:blipFill></pic:pic></a:graphicData></a:graphic></wp:inline></w:drawing>`
	}
	vml := func(shape, imagedata string) string {
		return `<w:pict><v:shape id="s"` + shape + `><v:imagedata r:id="rId1"` + imagedata + `/></v:shape></w:pict>`
	}
	both := func(docPr, shape string) string {
		return `<mc:AlternateContent><mc:Choice Requires="wps">` + drawing(docPr) + `</mc:Choice><mc:Fallback>` + vml(shape, "") + `</mc:Fallback></mc:AlternateContent>`
	}
	body := para(run(text("A description:"))+run(drawing(` descr="Revenue by region" title="Chart"`))) +
		para(run(text("A title alone:"))+run(drawing(` title="Only a title"`))) +
		para(run(text("An empty description:"))+run(drawing(` descr=""`))) +
		para(run(text("White space alone:"))+run(drawing(` descr="  &#9; "`))+run(vml(` alt=" "`, ` o:title="&#160;"`))) +
		para(run(text("None:"))+run(drawing(``))) +
		para(run(text("A legacy shape:"))+run(vml(` alt="Legacy picture"`, ` o:title="scan"`))) +
		para(run(text("A legacy picture's title:"))+run(vml(``, ` o:title="Scanned page"`))) +
		para(run(text("Twice in the file:"))+run(both(` descr="For new readers"`, ` alt="For old readers"`))) +
		para(run(text("Twice, the first with none:"))+run(both(``, ` alt="For old readers"`))) +
		para(run(text("Declared hidden:"))+run(drawing(` descr="Not shown" hidden="1"`))) +
		para(run(text("In hidden text:"))+`<w:r><w:rPr><w:vanish/></w:rPr>`+drawing(` descr="In a hidden run"`)+`</w:r>`) +
		`<w:tbl><w:tr><w:tc>` + para(run(text("In a cell:"))+run(drawing(` descr="In a table"`))) + `</w:tc></w:tr></w:tbl>` +
		para(run(text("After."))+run(drawing(` descr="Two in"`))+run(drawing(` descr="one paragraph"`)))
	build := func() *ooxmltest.Package {
		pkg := ooxmltest.Docx(body)
		pkg.AddBytes("word/media/image1.png", "image/png", pngBytes(t, 40, 20))
		pkg.Rel("word/document.xml", ooxmltest.RelImage, "media/image1.png") // rId1
		return pkg
	}
	meta, none := word(t, build(), nil), word(t, build(), imagesNone)
	sameButImages(t, meta, none, "descr", "title", "alt", "o:title", "descr", "descr", "descr", "descr", "descr", "descr")
	expectBlocks(t, none,
		`paragraph "A description:"`,
		`note "Revenue by region" attribute=descr type=attribute`,
		`paragraph "A title alone:"`,
		`note "Only a title" attribute=title type=attribute`,
		`paragraph "An empty description:"`,
		`paragraph "White space alone:"`,
		`paragraph "None:"`,
		`paragraph "A legacy shape:"`,
		`note "Legacy picture" attribute=alt type=attribute`,
		`paragraph "A legacy picture's title:"`,
		`note "Scanned page" attribute=o:title type=attribute`,
		`paragraph "Twice in the file:"`,
		`note "For new readers" attribute=descr type=attribute`,
		`paragraph "Twice, the first with none:"`,
		`paragraph "Declared hidden:"`,
		`note "Not shown" display=hidden attribute=descr type=attribute`,
		`paragraph "In hidden text:"`,
		`note "In a hidden run" display=hidden attribute=descr type=attribute`,
		`table header=0 [["In a cell:"]]`,
		`note "In a table" attribute=descr type=attribute`,
		`paragraph "After."`,
		`note "Two in" attribute=descr type=attribute`,
		`note "one paragraph" attribute=descr type=attribute`)
	// With pictures, as before: the image blocks carry the text, and
	// there is no such note.
	for _, line := range render(meta) {
		if strings.HasPrefix(line, "note") {
			t.Errorf("with pictures: %s", line)
		}
	}
	if got := render(meta)[1]; got != `image "Revenue by region" image(word/media/image1.png image/png 40x20 0 bytes)` {
		t.Errorf("with pictures: %s", got)
	}

	// A picture not in the file, and one in a header.
	pkg := ooxmltest.Docx(para(run(text("Linked:")) + run(strings.Replace(drawing(` descr="A logo on the web"`), `r:embed="rId1"`, `r:link="rId1"`, 1))))
	pkg.ExternalRel("word/document.xml", ooxmltest.RelImage, "https://example.org/logo.png")
	expectBlocks(t, word(t, pkg, imagesNone), `paragraph "Linked:"`, `note "A logo on the web" attribute=descr type=attribute`)
}

// TestImagesNoneKeepsAlternativeTextPowerPoint: a picture's description
// (p:cNvPr's descr) is a note at the picture's place on the slide, with
// the display reason of the image block: hidden for a picture declared
// hidden; a picture with no description gives nothing. Before, ImagesNone gave none of them.
func TestImagesNoneKeepsAlternativeTextPowerPoint(t *testing.T) {
	hidden := strings.Replace(picture(4, "rId5", "Not shown", 10, 300, 50, 50, ""), `descr=`, `hidden="1" descr=`, 1)
	build := func() *ooxmltest.Package {
		pkg := deck(
			ooxmltest.Slide{Shapes: box(9, 10, 10, 300, 40, "", ooxmltest.DrawPara("Text first")) +
				picture(2, "rId5", "A chart of sales", 100, 100, 200, 150, "") + picture(3, "rId5", "", 400, 100, 100, 100, "") + hidden},
			ooxmltest.Slide{Shapes: picture(2, "rId5", "A scanned page", 0, 0, 720, 540, "")},
			ooxmltest.Slide{Shapes: picture(2, "rId5", "", 0, 0, 720, 540, "")},
		)
		pkg.AddBytes("ppt/media/image1.png", "image/png", pngBytes(t, 4, 3))
		for _, slide := range []string{"ppt/slides/slide1.xml", "ppt/slides/slide2.xml", "ppt/slides/slide3.xml"} {
			for pkg.Rel(slide, ooxmltest.RelImage, "../media/image1.png") != "rId5" {
			}
		}
		return pkg
	}
	meta, none := powerpoint(t, build(), nil), powerpoint(t, build(), imagesNone)
	sameButImages(t, meta, none, "descr", "descr", "descr")
	expectLines(t, renderSlides(none, true),
		`slide 1 ""`,
		`  paragraph "Text first" @10,10,310,50`,
		`  note "A chart of sales" attribute=descr type=attribute @100,100,300,250`,
		`  note "Not shown" display=hidden attribute=descr type=attribute @10,300,60,350`,
		`slide 2 ""`,
		`  note "A scanned page" attribute=descr type=attribute @0,0,720,540`,
		`slide 3 ""`,
	)
	// A slide of pictures alone says so, with its notes or with none.
	for _, p := range []int{1, 2} {
		if !slideWarned(none, p, gofastcore.WarnPartImageOnly) || slideWarned(none, p, gofastcore.WarnPartNoText) {
			t.Errorf("slide %d: warnings %v", p+1, none.Parts[p].Warnings)
		}
	}
	for _, line := range renderSlides(meta, true) {
		if strings.Contains(line, "note") {
			t.Errorf("with pictures: %s", line)
		}
	}
}

// TestImagesNoneKeepsAlternativeTextExcel: a picture of a sheet's drawing
// gives its description (xdr:cNvPr's descr) as a note at the cell it is
// anchored to, and a picture placed in a cell the alternative text of
// its rich value, named Text as the rich value names it. Before,
// ImagesNone gave neither.
func TestImagesNoneKeepsAlternativeTextExcel(t *testing.T) {
	anchor := func(row int, cNvPr string) string {
		return fmt.Sprintf(`<xdr:oneCellAnchor><xdr:from><xdr:col>1</xdr:col><xdr:colOff>0</xdr:colOff><xdr:row>%d</xdr:row><xdr:rowOff>0</xdr:rowOff></xdr:from><xdr:ext cx="100" cy="100"/>`+
			`<xdr:pic><xdr:nvPicPr><xdr:cNvPr id="3" name="Picture"%s/><xdr:cNvPicPr/></xdr:nvPicPr><xdr:blipFill><a:blip r:embed="rId1"/></xdr:blipFill><xdr:spPr/></xdr:pic><xdr:clientData/></xdr:oneCellAnchor>`, row, cNvPr)
	}
	build := func() *ooxmltest.Package {
		pkg := ooxmltest.Xlsx(
			ooxmltest.Sheet{Name: "S", Data: xlRow(1, xlStr("A1", "cell")), Extra: `<drawing r:id="rId1"/>`},
			ooxmltest.Sheet{Name: "Scan", Extra: `<drawing r:id="rId1"/>`})
		for i, drawing := range []string{
			anchor(4, ` descr="A chart of sales"`) + anchor(9, ``) + anchor(14, ` descr="Not shown" hidden="1"`),
			anchor(0, ` descr="A scanned page"`),
		} {
			sheet, name := fmt.Sprintf("xl/worksheets/sheet%d.xml", i+1), fmt.Sprintf("xl/drawings/drawing%d.xml", i+1)
			pkg.Rel(sheet, relBase+"drawing", "../drawings/"+name[len("xl/drawings/"):])
			pkg.Add(name, ctDrawing, drawingHeader+drawing+`</xdr:wsDr>`)
			pkg.Rel(name, relBase+"image", "../media/image1.png")
		}
		pkg.AddBytes("xl/media/image1.png", "image/png", pngBytes(t, 3, 2))
		return pkg
	}
	meta, none := excel(t, build(), nil), excel(t, build(), imagesNone)
	sameButImages(t, meta, none, "descr", "descr", "descr")
	expectSheets(t, none,
		`sheet 1 "S"`,
		`  table A1:A1 inferred [["cell"]]`,
		`  note B5 "A chart of sales" attribute=descr type=attribute`,
		`  note B15 "Not shown" display=hidden attribute=descr type=attribute`,
		`sheet 2 "Scan"`,
		`  note B1 "A scanned page" attribute=descr type=attribute`,
	)
	if !none.Parts[1].Has(gofastcore.WarnPartImageOnly) || none.Parts[0].Has(gofastcore.WarnPartImageOnly) {
		t.Errorf("warnings %v, %v", none.Parts[0].Warnings, none.Parts[1].Warnings)
	}

	// Pictures placed in cells: the first has no alternative text.
	meta, none = excel(t, picturesInCells(t), nil), excel(t, picturesInCells(t), imagesNone)
	sameButImages(t, meta, none, "Text")
	expectSheets(t, none,
		`sheet 1 "S"`,
		`  table A1:C2 inferred [["Logo" "" ""] ["" "#VALUE!" "#VALUE!"]]`,
		`  note C2 "A red square" attribute=Text type=attribute`,
	)
}

// TestImagesNoneLayoutPicture: a picture a layout puts on its slides is a
// picture of each slide, so a slide with nothing else is part.image_only
// with ImagesNone as it is with pictures, whether the picture has
// alternative text (a note on each slide) or none (no block). Before,
// such a slide was part.no_text with ImagesNone.
func TestImagesNoneLayoutPicture(t *testing.T) {
	for _, alt := range []string{"", "The company's logo"} {
		build := func() *ooxmltest.Package {
			pkg := ooxmltest.Pptx(ooxmltest.Slide{}, ooxmltest.Slide{Shapes: box(9, 10, 10, 300, 40, "", ooxmltest.DrawPara("Text"))}).
				Master("", testMaster(), "", testTxStyles).Layout("", picture(7, "rId9", alt, 600, 10, 100, 50, ""), "")
			pkg.AddBytes("ppt/media/image1.png", "image/png", pngBytes(t, 4, 3))
			pkg.RelID("ppt/slideLayouts/slideLayout1.xml", "rId9", ooxmltest.RelImage, "../media/image1.png")
			return pkg
		}
		meta, none := powerpoint(t, build(), nil), powerpoint(t, build(), imagesNone)
		if alt == "" {
			sameButImages(t, meta, none)
		} else {
			sameButImages(t, meta, none, "descr", "descr")
		}
		if len(meta.Parts[0].Blocks) != 1 || meta.Parts[0].Blocks[0].Image == nil {
			t.Fatalf("alt %q, with pictures: blocks %v", alt, renderSlides(meta, false))
		}
		for _, doc := range []*gofastcore.Document{meta, none} {
			if !slideWarned(doc, 0, gofastcore.WarnPartImageOnly) || slideWarned(doc, 0, gofastcore.WarnPartNoText) || slideWarned(doc, 1, gofastcore.WarnPartImageOnly) {
				t.Errorf("alt %q: warnings %v, %v", alt, doc.Parts[0].Warnings, doc.Parts[1].Warnings)
			}
		}
	}
}
