// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastooxml_test

import (
	"fmt"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-ooxml/internal/ooxmltest"
)

// TestImagesNoneVisio: with ImagesNone a Visio picture gives no image
// block, as docs/pictures.md says of it, and the page still says it holds only
// a picture. The reader reads no alternative text of a shape (an image
// block of a drawing has no text), so there is no note to keep. Before,
// the Visio reader gave the image block whatever Options.Images said.
func TestImagesNoneVisio(t *testing.T) {
	v := ooxmltest.Visio{Pages: []ooxmltest.VisioPage{{Name: "P", Shapes: `<Shape ID="1" Type="Foreign"><Cell N="PinX" V="2"/><Cell N="PinY" V="2"/><Cell N="Width" V="2"/><Cell N="Height" V="2"/><ForeignData ForeignType="Bitmap"><Rel r:id="pic1"/></ForeignData></Shape>` +
		`<Shape ID="2" Type="Shape"><Cell N="PinX" V="6"/><Cell N="PinY" V="2"/><Cell N="Width" V="2"/><Cell N="Height" V="2"/><Text>Beside the picture.</Text></Shape>`},
		{Name: "Q", Shapes: `<Shape ID="1" Type="Foreign"><Cell N="PinX" V="2"/><Cell N="PinY" V="2"/><Cell N="Width" V="2"/><Cell N="Height" V="2"/><ForeignData ForeignType="Bitmap"><Rel r:id="pic1"/></ForeignData></Shape>`}}}
	read := func(opts *gofastcore.Options) []string {
		pkg := v.Package()
		for _, page := range []string{"visio/pages/page1.xml", "visio/pages/page2.xml"} {
			pkg.RelID(page, "pic1", "http://schemas.openxmlformats.org/officeDocument/2006/relationships/image", "../media/image1.png")
		}
		pkg.AddBytes("visio/media/image1.png", "image/png", pngBytes(t, 3, 2))
		doc, err := extract(t, pkg.Bytes(), opts)
		if err != nil {
			t.Fatal(err)
		}
		ooxmltest.CheckDocument(t, doc)
		var out []string
		for p := range doc.Parts {
			part := &doc.Parts[p]
			line := fmt.Sprintf("page %d image_only=%v:", part.Number, part.Has(gofastcore.WarnPartImageOnly))
			for i := range part.Blocks {
				line += fmt.Sprintf(" %s %q", part.Blocks[i].Kind, part.Blocks[i].Text)
			}
			out = append(out, line)
		}
		return out
	}
	expectLines(t, read(nil), `page 1 image_only=false: image "" paragraph "Beside the picture."`, `page 2 image_only=true: image ""`)
	expectLines(t, read(imagesNone), `page 1 image_only=false: paragraph "Beside the picture."`, `page 2 image_only=true:`)
}
