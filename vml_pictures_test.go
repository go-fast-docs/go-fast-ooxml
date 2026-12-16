package gofastooxml_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-ooxml/internal/ooxmltest"
)

// vmlDrawing adds a VML drawing with shapes to the part source, which shows
// image1.png and image2.png by rId1 and rId2, and returns the ID of its
// relationship.
func vmlDrawing(t *testing.T, pkg *ooxmltest.Package, dir, source, shapes string) string {
	t.Helper()
	const name = "/drawings/vmlDrawing1.vml"
	pkg.Add(dir+name, "application/vnd.openxmlformats-officedocument.vmlDrawing",
		`<xml xmlns:v="urn:schemas-microsoft-com:vml" xmlns:o="urn:schemas-microsoft-com:office:office" xmlns:x="urn:schemas-microsoft-com:office:excel">`+
			`<v:shapetype id="_x0000_t75" o:spt="75"><v:stroke joinstyle="miter"/></v:shapetype>`+shapes+`</xml>`)
	for i, g := range []grid{storedGrid, {"gh"}} {
		image := fmt.Sprintf("/media/image%d.png", i+1)
		pkg.AddBytes(dir+image, "image/png", g.png(t))
		pkg.Rel(dir+name, ooxmltest.RelImage, ".."+image)
	}
	return pkg.Rel(source, relBase+"vmlDrawing", ".."+name)
}

// pictureLines is what the pictures and the notes of their text are.
func pictureLines(doc *gofastcore.Document) string {
	var out []string
	for _, p := range doc.Parts {
		for _, b := range p.Blocks {
			switch {
			case b.Image != nil:
				out = append(out, fmt.Sprintf("%d%s %s %q %v data %v", p.Number, b.Loc.Range, b.Image.ID, b.Text, b.Display, b.Image.Data != nil))
			case b.Attrs["attribute"] != "":
				out = append(out, fmt.Sprintf("%d%s %s %q %v", p.Number, b.Loc.Range, b.Attrs["attribute"], b.Text, b.Display))
			}
		}
	}
	return strings.Join(out, "\n")
}

// TestExcelVMLPictures: what an embedded object, a control or a signature
// line looks like on a sheet is a picture at its cell. The sheet's VML
// drawing alone shows it.
func TestExcelVMLPictures(t *testing.T) {
	shape := func(attrs, image, objectType, anchor string) string {
		return `<v:shape ` + attrs + ` type="#_x0000_t75"><v:imagedata ` + image + `/><x:ClientData ObjectType="` + objectType + `"><x:Anchor>` + anchor + `</x:Anchor></x:ClientData></v:shape>`
	}
	shapes := shape(`id="_x0000_s1025" style="position:absolute;width:10pt"`, `o:relid="rId1" o:title="" cropleft="21846f"`, "Pict", "\n    3, 63, 1, 3, 8, 16, 2, 1") +
		shape(`id="CheckBox1" o:spid="_x0000_s1026" alt="Agree"`, `o:relid="rId2" o:title="title"`, "Pict", "1, 0, 4, 0, 2, 0, 5, 0") +
		shape(`id="_x0000_s1027" style="position:absolute; visibility: hidden"`, `o:relid="rId2" o:title="a title"`, "Pict", "0, 0, 9, 0, 2, 0, 5, 0") +
		`<v:group style="visibility:hidden">` + shape(`id="_x0000_s1030"`, `o:relid="rId1"`, "Pict", "0, 0, 10, 0, 2, 0, 5, 0") + `</v:group>` +
		shape(`id="_x0000_s1028"`, `o:relid="rId1"`, "Note", "0, 0, 9, 0, 2, 0, 5, 0") +
		shape(`id="_x0000_s1029"`, `o:relid="rId9"`, "Pict", "0, 0, 9, 0, 2, 0, 5, 0")
	pkg := ooxmltest.Xlsx(ooxmltest.Sheet{Name: "S", Data: xlRow(1, xlStr("A1", "Paris")), Extra: `<legacyDrawing r:id="rId1"/>`})
	if id := vmlDrawing(t, pkg, "xl", firstSheet, shapes); id != "rId1" {
		t.Fatal(id)
	}
	for mode, want := range map[gofastcore.ImageMode]string{
		gofastcore.ImagesData: `1D2 xl/media/image1.png-crop1-0-2-2 ""  data true
1B5 xl/media/image2.png "Agree"  data true
1A10 xl/media/image2.png "a title" hidden data false
1A11 xl/media/image1.png "" hidden data true`,
		gofastcore.ImagesNone: `1B5 alt "Agree" 
1A10 o:title "a title" hidden`,
	} {
		if got := pictureLines(excel(t, pkg, &gofastcore.Options{Images: mode})); got != want {
			t.Errorf("images %v:\n%s\nwant:\n%s", mode, got, want)
		}
	}
}

// TestPowerPointVMLPictures: what an embedded object looks like is the
// picture at the object, and where there is none, the one of its shape in
// the slide's VML drawing.
func TestPowerPointVMLPictures(t *testing.T) {
	frame := func(id int, content string) string {
		return fmt.Sprintf(`<p:graphicFrame><p:nvGraphicFramePr><p:cNvPr id="%d" name="Object"/><p:cNvGraphicFramePr/><p:nvPr/></p:nvGraphicFramePr>`, id) +
			`<p:xfrm><a:off x="127000" y="254000"/><a:ext cx="1270000" cy="635000"/></p:xfrm>` +
			`<a:graphic><a:graphicData uri="http://schemas.openxmlformats.org/presentationml/2006/ole">` + content + `</a:graphicData></a:graphic></p:graphicFrame>`
	}
	object := func(shape, looks string) string {
		return `<p:oleObj spid="` + shape + `" name="Sheet" progId="Excel.Sheet.8"><p:embed/>` + looks + `</p:oleObj>`
	}
	both := `<mc:AlternateContent xmlns:mc="http://schemas.openxmlformats.org/markup-compatibility/2006"><mc:Choice xmlns:v="urn:schemas-microsoft-com:vml" Requires="v">` +
		object("_x0000_s1027", "") + `</mc:Choice><mc:Fallback>` + object("_x0000_s1027", slidePicture(7, "rId3", "")) + `</mc:Fallback></mc:AlternateContent>`
	pkg := ooxmltest.Pptx(ooxmltest.Slide{Shapes: frame(2, object("_x0000_s1025", "")) + frame(3, object("_x0000_s1026", "")) + frame(4, both) + frame(5, object("_x0000_s9", ""))})
	const slide = "ppt/slides/slide1.xml"
	vmlDrawing(t, pkg, "ppt", slide, `<v:shape id="Object_x0020_2" o:spid="_x0000_s1025"><v:imagedata o:relid="rId1" o:title=""/></v:shape>`+
		`<v:shape id="_x0000_s1026" alt="A table"><v:imagedata o:relid="rId2"/></v:shape>`+
		`<v:shape id="_x0000_s1027"><v:imagedata o:relid="rId2"/></v:shape>`)
	if id := pkg.Rel(slide, ooxmltest.RelImage, "../media/image1.png"); id != "rId3" {
		t.Fatal(id)
	}
	for mode, want := range map[gofastcore.ImageMode]string{
		// In reading order: the one with a picture of its own is higher up.
		gofastcore.ImagesData: `1 ppt/media/image1.png ""  data true
1 ppt/media/image1.png ""  data false
1 ppt/media/image2.png "A table"  data true`,
		gofastcore.ImagesNone: `1 alt "A table" `,
	} {
		doc := powerpoint(t, pkg, &gofastcore.Options{Images: mode})
		if got := pictureLines(doc); got != want {
			t.Errorf("images %v:\n%s\nwant:\n%s", mode, got, want)
		}
		blocks := doc.Parts[0].Blocks
		if b := blocks[len(blocks)-1]; b.Loc.BBox != (gofastcore.Rect{X0: 10, Y0: 20, X1: 110, Y1: 70}) {
			t.Errorf("at %v", b.Loc.BBox)
		}
	}
}
