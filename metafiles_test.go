// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastooxml_test

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	"io"
	"math"
	"strings"
	"sync/atomic"
	"testing"
	"unicode/utf16"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/cfb/cfbtest"
	gofastooxml "github.com/go-fast-docs/go-fast-ooxml"
	"github.com/go-fast-docs/go-fast-ooxml/internal/ooxmltest"
)

// emf is an EMF file of 100 by 80 pixels that draws lines of text, one
// under the other, or where there are none paints m over all of it. One
// that is cut ends before its records do.
func emf(m image.Image, cut bool, lines ...string) []byte {
	long := func(b []byte, v ...int) []byte {
		for _, v := range v {
			b = binary.LittleEndian.AppendUint32(b, uint32(v))
		}
		return b
	}
	var recs []byte
	n := 2
	rec := func(kind int, fields []int, tail []byte) {
		recs = append(long(long(recs, kind, 8+4*len(fields)+len(tail)), fields...), tail...)
		n++
	}
	for i, s := range lines {
		u := utf16.Encode([]rune(s))
		b := make([]byte, (2*len(u)+3)&^3)
		for k, c := range u {
			binary.LittleEndian.PutUint16(b[2*k:], c)
		}
		one := int(math.Float32bits(1))
		rec(84, []int{0, 0, 100, 80, 1, one, one, 2, 20 * i, len(u), 76, 0, 0, 0, -1, -1, 0}, b) // EMR_EXTTEXTOUTW
	}
	if m != nil {
		w, h := m.Bounds().Dx(), m.Bounds().Dy()
		head := long(binary.LittleEndian.AppendUint16(binary.LittleEndian.AppendUint16(long(nil, 40, w, h), 1), 24), 0, 0, 0, 0, 0, 0)
		var pix []byte
		for y := h - 1; y >= 0; y-- {
			row := make([]byte, (3*w+3)&^3)
			for x := range w {
				c := color.NRGBAModel.Convert(m.At(x, y)).(color.NRGBA)
				row[3*x], row[3*x+1], row[3*x+2] = c.B, c.G, c.R
			}
			pix = append(pix, row...)
		}
		rec(81, []int{0, 0, 99, 79, 0, 0, 0, 0, w, h, 80, len(head), 80 + len(head), len(pix), 0, 0x00CC0020, 100, 80}, append(head, pix...)) // EMR_STRETCHDIBITS
	}
	if !cut {
		recs = long(recs, 14, 20, 0, 0, 20)
	}
	b := long(nil, 1, 100, 0, 0, 99, 79, 0, 0, 2540, 2032, 0x464D4520, 0x10000, 100+len(recs), n, 16, 0, 0, 0, 1000, 1000, 254, 254, 0, 0, 0)
	return append(b, recs...)
}

// emfIcon is the EMF file of an icon with a label, as OLE makes it.
func emfIcon(label string) []byte {
	b := append(emf(image.NewGray(image.Rect(0, 0, 4, 2)), true), emf(nil, true, label)[100:]...)
	for range 2 {
		b = append(b, 70, 0, 0, 0, 32, 0, 0, 0, 18, 0, 0, 0) // EMR_COMMENT
		for _, c := range "IconOnly\x00\x00" {
			b = append(b, byte(c), 0)
		}
	}
	return append(b, 14, 0, 0, 0, 20, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 20, 0, 0, 0) // EMR_EOF
}

// greys is the picture of a grid (storedGrid) for emf.
func greys(g grid) image.Image {
	img := image.NewGray(image.Rect(0, 0, len(g[0]), len(g)))
	for y, row := range g {
		for x := range row {
			img.SetGray(x, y, color.Gray{row[x]})
		}
	}
	return img
}

// drawnLines is what the pictures of a document and the text drawn in them
// are.
func drawnLines(doc *gofastcore.Document) string {
	var out []string
	for _, p := range doc.Parts {
		for i := range p.Blocks {
			b := &p.Blocks[i]
			switch {
			case b.Image != nil:
				s := fmt.Sprintf("%d %s %s", p.Number, b.Image.ID, b.Image.MIME)
				if c := b.Attrs[gofastcore.AttrChild]; c != "" {
					s += " child " + c
				}
				out = append(out, s)
			case b.Attrs[gofastcore.AttrNoteType] == gofastcore.NotePictureText:
				s := fmt.Sprintf("%d %q of %s", p.Number, b.Text, b.Attrs[gofastcore.AttrPicture])
				if b.Display != 0 {
					s += " " + b.Display.String()
				}
				if i > 0 && p.Blocks[i-1].Image != nil && p.Blocks[i-1].Loc != b.Loc {
					s += " at another place than its picture"
				}
				out = append(out, s)
			}
			if _, left := b.Attrs["\x00object"]; left {
				out = append(out, "the mark of an object is left")
			}
		}
	}
	return strings.Join(out, "\n")
}

// reader returns a Child that reads the files of this library, and what
// tells that it does.
func reader(t *testing.T) (gofastcore.ChildFunc, gofastcore.ChildReadsFunc) {
	return func(ctx context.Context, name, mime string, r io.ReaderAt, size int64, opts *gofastcore.Options) (*gofastcore.Document, error) {
			return gofastooxml.Extract(ctx, r, size, opts)
		}, func(name, mime string, r io.ReaderAt, size int64) bool {
			head := make([]byte, 2)
			r.ReadAt(head, 0)
			return string(head) == "PK"
		}
}

// TestDrawings: the text that a drawing of Windows (EMF) draws follows it,
// whatever Options.Images is, at the first of the places that show it. One
// that is one bitmap and no more is given as that.
func TestDrawings(t *testing.T) {
	label, photo := emf(nil, false, "Größe", "1 000 €"), emf(greys(storedGrid), false)
	word := ooxmltest.Docx(wordPicture("rId1", "") + wordPicture("rId2", ` rot="5400000"`) + wordPicture("rId1", ""))
	deck := ooxmltest.Pptx(ooxmltest.Slide{Shapes: slidePicture(2, "rId2", "")},
		ooxmltest.Slide{Shapes: slidePicture(2, "rId2", "") + slidePicture(3, "rId3", ` rot="5400000"`)})
	const anchor = `<xdr:oneCellAnchor><xdr:from><xdr:col>%d</xdr:col><xdr:colOff>0</xdr:colOff><xdr:row>1</xdr:row><xdr:rowOff>0</xdr:rowOff></xdr:from><xdr:ext cx="100" cy="100"/>` +
		`<xdr:pic><xdr:nvPicPr><xdr:cNvPr id="3" name="Picture 1"/><xdr:cNvPicPr/></xdr:nvPicPr><xdr:blipFill><a:blip r:embed="%s"/>%s</xdr:blipFill><xdr:spPr/></xdr:pic><xdr:clientData/></xdr:oneCellAnchor>`
	book := ooxmltest.Xlsx(ooxmltest.Sheet{Name: "S", Data: xlRow(1, xlStr("A1", "cell")), Extra: `<drawing r:id="rId1"/>`})
	book.Rel(firstSheet, relBase+"drawing", "../drawings/drawing1.xml")
	book.Add("xl/drawings/drawing1.xml", ctDrawing, drawingHeader+fmt.Sprintf(anchor, 2, "rId1", "")+fmt.Sprintf(anchor, 5, "rId2", `<a:srcRect l="34000"/>`)+
		fmt.Sprintf(anchor, 7, "rId1", "")+`</xdr:wsDr>`)
	const foreign = `<Shape ID="%d" Type="Foreign"><Cell N="PinX" V="2"/><Cell N="PinY" V="%d"/><Cell N="Width" V="1"/><Cell N="Height" V="1"/><ForeignData ForeignType="EnhMetaFile"><Rel r:id="pic%d"/></ForeignData></Shape>`
	drawing := ooxmltest.Visio{Pages: []ooxmltest.VisioPage{{Name: "P", Shapes: fmt.Sprintf(foreign, 1, 6, 1) + fmt.Sprintf(foreign, 2, 4, 2) + fmt.Sprintf(foreign, 3, 2, 1)}}}.Package()
	drawing.RelID("visio/pages/page1.xml", "pic1", ooxmltest.RelImage, "../media/image1.emf")
	drawing.RelID("visio/pages/page1.xml", "pic2", ooxmltest.RelImage, "../media/image2.emf")
	for _, c := range []struct {
		pkg       *ooxmltest.Package
		dir, from string // the folder of its media, and the part that shows them
		turn      string // what the ID of the bitmap ends in
		last      int    // the part of the third place
	}{
		{word, "word", "word/document.xml", "-r90", 1},
		{deck, "ppt", "ppt/slides/slide1.xml", "-r90", 2},
		{book, "xl", "xl/drawings/drawing1.xml", "", 1},
		{drawing, "visio", "", "", 1},
	} {
		// The name and the type that Office writes, and the type alone.
		c.pkg.AddBytes(c.dir+"/media/image1.emf", "image/x-emf", label).AddBytes(c.dir+"/media/image2.emf", "image/x-emf", photo)
		up := "../media/"
		if c.dir == "word" {
			up = "media/"
		}
		if c.from != "" {
			c.pkg.Rel(c.from, ooxmltest.RelImage, up+"image1.emf")
			if c.dir != "ppt" {
				c.pkg.Rel(c.from, ooxmltest.RelImage, up+"image2.emf")
			} else {
				c.pkg.Rel("ppt/slides/slide2.xml", ooxmltest.RelImage, up+"image1.emf")
				c.pkg.Rel("ppt/slides/slide2.xml", ooxmltest.RelImage, up+"image2.emf")
			}
		}
		first := fmt.Sprintf("1 %s/media/image1.emf image/emf", c.dir)
		note := fmt.Sprintf(`1 "Größe\n1 000 €" of %s/media/image1.emf`, c.dir)
		bitmap := fmt.Sprintf("%d %s/media/image2.emf-bitmap%s image/png", c.last, c.dir, c.turn)
		again := fmt.Sprintf("%d %s/media/image1.emf image/emf", c.last, c.dir)
		want := []string{first, note, bitmap, again}
		if c.dir == "ppt" {
			want = []string{first, note, again, bitmap}
		}
		data := c.pkg.Bytes()
		for mode, want := range map[gofastcore.ImageMode]string{gofastcore.ImagesMeta: strings.Join(want, "\n"), gofastcore.ImagesData: strings.Join(want, "\n"), gofastcore.ImagesNone: note} {
			doc := extractWith(t, data, gofastcore.Options{Images: mode})
			if got := drawnLines(doc); got != want {
				t.Errorf("%s, images %v:\n%s\nwant:\n%s", c.dir, mode, got, want)
			}
			for _, b := range doc.Parts[0].Blocks {
				if b.Attrs[gofastcore.AttrNoteType] == gofastcore.NotePictureText && b.Loc == (gofastcore.Location{}) {
					t.Errorf("%s, images %v: the text has no place", c.dir, mode)
				}
			}
			if len(doc.Warnings) != 0 {
				t.Errorf("%s: %v", c.dir, doc.Warnings)
			}
			if mode != gofastcore.ImagesData {
				continue
			}
			for _, img := range images(doc) {
				if c.dir == "word" && img.MIME == "image/png" {
					if got, want := readGrid(t, img.Data), storedGrid.shown(false, false, 1); got != want {
						t.Errorf("%s: the bitmap is %s, want %s", c.dir, got, want)
					}
				}
			}
		}
	}
}

// TestDrawingNotRead: a drawing that ends before its records do is said,
// once however many slides show it, and the text up to there is given. A
// part of drawings alone holds no text but pictures.
func TestDrawingNotRead(t *testing.T) {
	deck := ooxmltest.Pptx(ooxmltest.Slide{Shapes: slidePicture(2, "rId2", "")}, ooxmltest.Slide{Shapes: slidePicture(2, "rId2", "")})
	deck.AddBytes("ppt/media/image1.emf", "image/x-emf", emf(nil, true, "before"))
	for _, s := range []string{"1", "2"} {
		deck.Rel("ppt/slides/slide"+s+".xml", ooxmltest.RelImage, "../media/image1.emf")
	}
	for _, mode := range []gofastcore.ImageMode{gofastcore.ImagesMeta, gofastcore.ImagesNone} {
		opts := gofastcore.Options{Images: mode}
		doc := extractWith(t, deck.Bytes(), opts)
		check := func(how string, ws []gofastcore.Warning) {
			if len(ws) != 1 || ws[0].Code != gofastcore.WarnInputUnreadContent || ws[0].Message != gofastcore.UnreadContentMessage([]gofastcore.Unread{{N: 1, One: "damaged drawing (WMF or EMF)"}}) {
				t.Errorf("images %v, %s: %v", mode, how, ws)
			}
		}
		check("whole", doc.Warnings)
		f, err := gofastooxml.OpenBytes(deck.Bytes(), &opts)
		if err != nil {
			t.Fatal(err)
		}
		for _, err := range f.Parts(context.Background()) {
			if err != nil {
				t.Fatal(err)
			}
		}
		check("in parts", f.Warnings())
		if !strings.Contains(drawnLines(doc), `1 "before" of`) {
			t.Errorf("images %v: %s", mode, drawnLines(doc))
		}
		for _, p := range doc.Parts {
			if !p.Has(gofastcore.WarnPartImageOnly) {
				t.Errorf("images %v, slide %d: %v", mode, p.Number, p.Warnings)
			}
		}
	}
}

// TestDrawingHiddenFirst: where the first slide that shows a drawing is
// hidden, the first that is not has its text too.
func TestDrawingHiddenFirst(t *testing.T) {
	deck := ooxmltest.Pptx(ooxmltest.Slide{Hidden: true, Shapes: slidePicture(2, "rId2", "")}, ooxmltest.Slide{Shapes: slidePicture(2, "rId2", "")}, ooxmltest.Slide{Shapes: slidePicture(2, "rId2", "")})
	deck.AddBytes("ppt/media/image1.emf", "image/x-emf", emf(nil, false, "label"))
	for _, s := range []string{"1", "2", "3"} {
		deck.Rel("ppt/slides/slide"+s+".xml", ooxmltest.RelImage, "../media/image1.emf")
	}
	const want = `1 "label" of ppt/media/image1.emf hidden
2 "label" of ppt/media/image1.emf`
	if got := drawnLines(extractWith(t, deck.Bytes(), gofastcore.Options{Images: gofastcore.ImagesNone})); got != want {
		t.Errorf("%s\nwant:\n%s", got, want)
	}
}

// TestObjectPictures: the picture of an embedded file names it, and the
// text drawn in it is given only where the file is not read.
// The label of an icon is given always.
func TestObjectPictures(t *testing.T) {
	inner := ooxmltest.Xlsx(ooxmltest.Sheet{Name: "Inner", Data: xlRow(1, xlStr("A1", "label"))}).Bytes()
	for _, look := range [][]byte{emf(nil, false, "label"), emfIcon("label")} {
		icon := len(look) != len(emf(nil, false, "label"))
		const uri = "http://schemas.openxmlformats.org/presentationml/2006/ole"
		object := func(rel string) string {
			return `<p:oleObj name="Sheet" r:id="` + rel + `" progId="Excel.Sheet.12"><p:embed/>` + slidePicture(9, "rId2", "") + `</p:oleObj>`
		}
		deck := ooxmltest.Pptx(ooxmltest.Slide{Shapes: frame(2, 10, 10, 100, 50, uri, object("rId3"))},
			ooxmltest.Slide{Shapes: frame(2, 10, 10, 100, 50, uri, object("rId3")) + frame(3, 10, 200, 100, 50, uri, object("rId4")) + frame(4, 10, 300, 100, 50, uri, object("rId5"))})
		for i, s := range []string{"ppt/slides/slide1.xml", "ppt/slides/slide2.xml"} {
			deck.Rel(s, ooxmltest.RelImage, "../media/image1.emf")
			// The second slide embeds the workbook of the first, one of its
			// own, and a file that is none of this library's.
			for _, n := range [][]string{{"sheet1.xlsx"}, {"sheet2.xlsx", "sheet1.xlsx", "other.xlsx"}}[i] {
				deck.Rel(s, ooxmltest.RelPackage, "../embeddings/"+n)
			}
		}
		const sheetType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
		deck.AddBytes("ppt/media/image1.emf", "image/x-emf", look).AddBytes("ppt/embeddings/sheet1.xlsx", sheetType, inner).
			AddBytes("ppt/embeddings/sheet2.xlsx", sheetType, inner).AddBytes("ppt/embeddings/other.xlsx", sheetType, []byte("other"))

		book := ooxmltest.Xlsx(ooxmltest.Sheet{Name: "S", Data: xlRow(1, xlStr("A1", "Paris")), Extra: `<legacyDrawing r:id="rId1"/><oleObjects><oleObject progId="Excel.Sheet.12" shapeId="1025" r:id="rId2"/></oleObjects>`})
		vmlDrawing(t, book, "xl", firstSheet, `<v:shape id="_x0000_s1025" type="#_x0000_t75"><v:imagedata o:relid="rId3"/><x:ClientData ObjectType="Pict"><x:Anchor>1, 0, 1, 0, 2, 0, 2, 0</x:Anchor></x:ClientData></v:shape>`)
		book.Rel("xl/drawings/vmlDrawing1.vml", ooxmltest.RelImage, "../media/image3.emf")
		book.AddBytes("xl/media/image3.emf", "image/x-emf", look).AddBytes("xl/embeddings/sheet1.xlsx", sheetType, inner)
		book.Rel(firstSheet, ooxmltest.RelPackage, "../embeddings/sheet1.xlsx")

		word := ooxmltest.Docx(`<w:p><w:r><w:object><v:shape xmlns:v="urn:schemas-microsoft-com:vml" id="_x0000_i1025"><v:imagedata r:id="rId1"/></v:shape>` +
			`<o:OLEObject xmlns:o="urn:schemas-microsoft-com:office:office" Type="Embed" ProgID="Excel.Sheet.12" ShapeID="_x0000_i1025" r:id="rId2"/></w:object></w:r></w:p>`)
		word.Rel("word/document.xml", ooxmltest.RelImage, "media/image1.emf")
		word.Rel("word/document.xml", ooxmltest.RelPackage, "embeddings/sheet1.xlsx")
		word.AddBytes("word/media/image1.emf", "image/x-emf", look).AddBytes("word/embeddings/sheet1.xlsx", sheetType, inner)

		child, reads := reader(t)
		const slides = `1 ppt/media/image1.emf image/emf child 1
%s2 ppt/media/image1.emf image/emf child 2
2 ppt/media/image1.emf image/emf child 1
2 ppt/media/image1.emf image/emf child 3%s`
		for _, c := range []struct {
			name        string
			data        []byte
			read, given string // with ChildReads, and without
		}{
			{"slides", deck.Bytes(), fmt.Sprintf(slides, "", "\n2 \"label\" of ppt/media/image1.emf"), fmt.Sprintf(slides, "1 \"label\" of ppt/media/image1.emf\n", "")},
			{"sheet", book.Bytes(), "1 xl/media/image3.emf image/emf child 1", "1 xl/media/image3.emf image/emf child 1\n1 \"label\" of xl/media/image3.emf"},
			{"word", word.Bytes(), "1 word/media/image1.emf image/emf child 1", "1 word/media/image1.emf image/emf child 1\n1 \"label\" of word/media/image1.emf"},
		} {
			if icon {
				c.read = c.given
			}
			for _, o := range []struct {
				opts gofastcore.Options
				want string
			}{
				{gofastcore.Options{Child: child, ChildReads: reads}, c.read},
				{gofastcore.Options{Child: child}, c.given},
				{gofastcore.Options{ChildReads: reads}, c.given},
			} {
				opts := o.opts
				doc := extractWith(t, c.data, opts)
				if got := drawnLines(doc); got != o.want {
					t.Errorf("%s:\n%s\nwant:\n%s", c.name, got, o.want)
				}
				for _, p := range doc.Parts {
					for _, b := range p.Blocks {
						var n int
						if fmt.Sscan(b.Attrs[gofastcore.AttrChild], &n); n == 0 {
							continue
						}
						if n > len(doc.Children) || doc.Children[n-1].Source.Origin == nil {
							t.Errorf("%s: no child %d", c.name, n)
						}
					}
				}
				// In parts they are the same.
				f, err := gofastooxml.OpenBytes(c.data, &opts)
				if err != nil {
					t.Fatal(err)
				}
				var parts gofastcore.Document
				for part, err := range f.Parts(context.Background()) {
					if err != nil {
						t.Fatal(err)
					}
					parts.Parts = append(parts.Parts, part)
				}
				if got := drawnLines(&parts); got != o.want {
					t.Errorf("%s, in parts:\n%s\nwant:\n%s", c.name, got, o.want)
				}
			}
		}
	}
}

// TestObjectPictureLimits: whether the file that a picture stands for is read
// is told from what the document holds and not from how much the other workers
// have left of the limit: the document is the same with any number of them,
// wherever the limit ends.
func TestObjectPictureLimits(t *testing.T) {
	const uri = "http://schemas.openxmlformats.org/presentationml/2006/ole"
	const n = 12
	var slides []ooxmltest.Slide
	for range n {
		slides = append(slides, ooxmltest.Slide{Shapes: frame(2, 10, 10, 100, 50, uri, `<p:oleObj name="Sheet" r:id="rId3" progId="Excel.Sheet.12"><p:embed/>`+slidePicture(9, "rId2", "")+`</p:oleObj>`)})
	}
	deck := ooxmltest.Pptx(slides...)
	for i := range n {
		// One of the files is much larger than the others, and the slides
		// before it take longer to read than it does.
		pad, lines := 2000*(1+i%5), 50+20*(i%7)
		if i < 4 {
			lines = 3000
		}
		if i == 4 {
			pad = 600_000
		}
		image, object := fmt.Sprintf("media/image%d.emf", i+1), fmt.Sprintf("embeddings/oleObject%d.bin", i+1)
		deck.AddBytes("ppt/"+image, "image/x-emf", emf(nil, false, fmt.Sprintf("drawing %d %s", i, strings.Repeat("label ", lines))))
		deck.AddBytes("ppt/"+object, "application/vnd.openxmlformats-officedocument.oleObject", cfbtest.Compound(map[string][]byte{"Package": bytes.Repeat([]byte("PK\x03\x04"), pad/4)}))
		s := fmt.Sprintf("ppt/slides/slide%d.xml", i+1)
		deck.Rel(s, ooxmltest.RelImage, "../"+image)
		deck.Rel(s, ooxmltest.RelOLEObject, "../"+object)
	}
	data := deck.Bytes()
	child, _ := reader(t)
	reads := func(name, mime string, r io.ReaderAt, size int64) bool { return true }
	given, left := 0, 0
	for limit := 64 << 10; limit <= 4<<20; limit += limit / 8 {
		var first []byte
		for _, workers := range []int{1, 2, 4, 8, 8, 8} {
			opts := gofastcore.Options{Images: gofastcore.ImagesNone, Workers: workers, Child: child, ChildReads: reads, Limits: gofastcore.Limits{MaxDecodedBytes: int64(limit)}}
			doc, err := gofastooxml.Extract(context.Background(), bytes.NewReader(data), int64(len(data)), &opts)
			if err != nil {
				t.Fatalf("a limit of %d bytes: %v", limit, err)
			}
			js, err := json.Marshal(doc.Parts)
			if err != nil {
				t.Fatal(err)
			}
			if first == nil {
				first = js
				if strings.Contains(drawnLines(doc), "drawing") {
					given++
				} else {
					left++
				}
			}
			if !bytes.Equal(js, first) {
				t.Errorf("a limit of %d bytes: %d workers give another document", limit, workers)
			}
		}
	}
	if given == 0 || left == 0 {
		t.Errorf("the text is given under %d limits and left out under %d", given, left)
	}
}

// TestDrawingTextLimit: the text drawn in pictures is taken from the text
// the document may hold, and ends at the same place, and the document is
// the same, with any number of workers, whole and in parts.
func TestDrawingTextLimit(t *testing.T) {
	var slides []ooxmltest.Slide
	for range 40 {
		slides = append(slides, ooxmltest.Slide{Shapes: box(2, 10, 200, 200, 40, "", dpara("", plain(strings.Repeat("slide ", 20)))) + slidePicture(3, "rId2", "")})
	}
	deck := ooxmltest.Pptx(slides...)
	for i := range slides {
		name := fmt.Sprintf("ppt/media/image%d.emf", i+1)
		deck.AddBytes(name, "image/x-emf", emf(nil, false, fmt.Sprintf("drawing %d %s", i, strings.Repeat("label ", 100))))
		s := fmt.Sprintf("ppt/slides/slide%d.xml", i+1)
		deck.Rel(s, ooxmltest.RelImage, "../"+strings.TrimPrefix(name, "ppt/"))
	}
	data := deck.Bytes()
	var first []byte
	for round := range 10 {
		for _, workers := range []int{1, 2, 8} {
			opts := gofastcore.Options{Images: gofastcore.ImagesNone, Workers: workers, Limits: gofastcore.Limits{MaxTextBytes: 12 << 10}}
			doc := extractWith(t, data, opts)
			js, err := json.Marshal(doc.Parts)
			if err != nil {
				t.Fatal(err)
			}
			if first == nil {
				first = js
				if n := strings.Count(drawnLines(doc), "drawing"); n < 5 || n > 20 || !strings.Contains(string(js), "the text of 1 drawing (WMF or EMF) is left out") {
					t.Fatalf("the text of %d drawings is given: %.3000s", n, js)
				}
			}
			if !bytes.Equal(js, first) {
				t.Fatalf("round %d: %d workers give another document", round, workers)
			}
			f, err := gofastooxml.OpenBytes(data, &opts)
			if err != nil {
				t.Fatal(err)
			}
			var parts []gofastcore.Part
			for part, err := range f.Parts(context.Background()) {
				if err != nil {
					t.Fatal(err)
				}
				parts = append(parts, part)
			}
			if js, err = json.Marshal(parts); err != nil || !bytes.Equal(js, first) {
				t.Fatalf("round %d: in parts, %d workers give another document, %v", round, workers, err)
			}
		}
	}
}

// TestObjectShownAsIcon: where the document says that an embedded file is
// shown as an icon, the text in its picture is a label, which the file does not
// have: it is given though the file is read.
func TestObjectShownAsIcon(t *testing.T) {
	const sheetType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	inner := ooxmltest.Xlsx(ooxmltest.Sheet{Name: "Inner", Data: xlRow(1, xlStr("A1", "inner"))}).Bytes()
	files := func(p *ooxmltest.Package, dir, source, up string) []byte {
		p.AddBytes(dir+"/media/image9.emf", "image/x-emf", emf(nil, false, "label")).AddBytes(dir+"/embeddings/sheet1.xlsx", sheetType, inner)
		p.Rel(source, ooxmltest.RelPackage, up+"embeddings/sheet1.xlsx")
		return p.Bytes()
	}
	slides := func(attr, spid, look string) []byte {
		p := ooxmltest.Pptx(ooxmltest.Slide{Shapes: frame(2, 10, 10, 100, 50, "http://schemas.openxmlformats.org/presentationml/2006/ole",
			`<p:oleObj name="Sheet"`+attr+spid+` r:id="rId4" progId="Excel.Sheet.12"><p:embed/>`+look+`</p:oleObj>`)})
		const slide = "ppt/slides/slide1.xml"
		vmlDrawing(t, p, "ppt", slide, `<v:shape id="_x0000_s7"><v:imagedata o:relid="rId3"/></v:shape>`)
		p.Rel(slide, ooxmltest.RelImage, "../media/image9.emf")
		p.Rel("ppt/drawings/vmlDrawing1.vml", ooxmltest.RelImage, "../media/image9.emf")
		return files(p, "ppt", slide, "../")
	}
	sheet := func(attr string) []byte {
		p := ooxmltest.Xlsx(ooxmltest.Sheet{Name: "S", Data: xlRow(1, xlStr("A1", "Paris")), Extra: `<legacyDrawing r:id="rId1"/><oleObjects><oleObject progId="Excel.Sheet.12"` + attr + ` shapeId="1025" r:id="rId2"/></oleObjects>`})
		vmlDrawing(t, p, "xl", firstSheet, `<v:shape id="_x0000_s1025"><v:imagedata o:relid="rId3"/><x:ClientData ObjectType="Pict"><x:Anchor>1, 0, 1, 0, 2, 0, 2, 0</x:Anchor></x:ClientData></v:shape>`)
		p.Rel("xl/drawings/vmlDrawing1.vml", ooxmltest.RelImage, "../media/image9.emf")
		return files(p, "xl", firstSheet, "../")
	}
	word := func(object string) []byte {
		p := ooxmltest.Docx(`<w:p><w:r><w:object><v:shape xmlns:v="urn:schemas-microsoft-com:vml" id="_x0000_i1025"><v:imagedata r:id="rId1"/></v:shape>` + object + `</w:object></w:r></w:p>`)
		p.Rel("word/document.xml", ooxmltest.RelImage, "media/image9.emf")
		return files(p, "word", "word/document.xml", "")
	}
	ole := func(aspect string) string {
		return `<o:OLEObject xmlns:o="urn:schemas-microsoft-com:office:office" Type="Embed" ProgID="Excel.Sheet.12" ShapeID="_x0000_i1025" DrawAspect="` + aspect + `" r:id="rId2"/>`
	}
	child, reads := reader(t)
	for _, c := range []struct {
		name       string
		icon, look []byte
	}{
		{"slide", slides(` showAsIcon="1"`, "", slidePicture(9, "rId3", "")), slides(` showAsIcon="0"`, "", slidePicture(9, "rId3", ""))},
		{"slide, VML", slides(` showAsIcon="1"`, ` spid="_x0000_s7"`, ""), slides("", ` spid="_x0000_s7"`, "")},
		{"sheet", sheet(` dvAspect="DVASPECT_ICON"`), sheet(` dvAspect="DVASPECT_CONTENT"`)},
		{"word", word(ole("Icon")), word(ole("Content"))},
		{"word, objectEmbed", word(`<w:objectEmbed w:drawAspect="icon" r:id="rId2" w:progId="Excel.Sheet.12"/>`), word(`<w:objectEmbed w:drawAspect="content" r:id="rId2" w:progId="Excel.Sheet.12"/>`)},
	} {
		opts := gofastcore.Options{Child: child, ChildReads: reads}
		if got := drawnLines(extractWith(t, c.icon, opts)); !strings.Contains(got, `"label" of`) || !strings.Contains(got, "child 1") {
			t.Errorf("%s, as an icon:\n%s", c.name, got)
		}
		if got := drawnLines(extractWith(t, c.look, opts)); strings.Contains(got, `"label" of`) || !strings.Contains(got, "child 1") {
			t.Errorf("%s, as its content:\n%s", c.name, got)
		}
	}
}

// doneAt is a context that is done once it has been asked n times.
type doneAt struct {
	context.Context
	n, asked atomic.Int64
}

func (c *doneAt) Err() error {
	if c.asked.Add(1) > c.n.Load() {
		return context.Canceled
	}
	return nil
}

// TestDrawingStopped: a context that ends while a drawing is read ends the
// reading with its error, and what a File has read by then is not kept as if it
// were all: its next reading gives what the first of another gives.
func TestDrawingStopped(t *testing.T) {
	look := emf(nil, false, strings.Repeat("label ", 40000))
	deck := ooxmltest.Pptx(ooxmltest.Slide{Shapes: slidePicture(2, "rId2", "")}, ooxmltest.Slide{})
	deck.Layout("", slidePicture(2, "rId2", ""), "")
	deck.Rel("ppt/slides/slide1.xml", ooxmltest.RelImage, "../media/image1.emf")
	deck.Rel("ppt/slideLayouts/slideLayout1.xml", ooxmltest.RelImage, "../media/image2.emf")
	const foreign = `<Shape ID="1" Type="Foreign"><Cell N="PinX" V="2"/><Cell N="PinY" V="5"/><Cell N="Width" V="1"/><Cell N="Height" V="1"/><ForeignData ForeignType="EnhMetaFile"><Rel r:id="pic1"/></ForeignData></Shape>`
	drawing := ooxmltest.Visio{Pages: []ooxmltest.VisioPage{{Name: "P", Back: "1"}, {Name: "B", Background: true, Shapes: foreign}}}.Package()
	drawing.RelID("visio/pages/page2.xml", "pic1", ooxmltest.RelImage, "../media/image1.emf")
	book := ooxmltest.Xlsx(ooxmltest.Sheet{Name: "S", Data: xlRow(1, xlStr("A1", "Paris")), Extra: `<legacyDrawing r:id="rId1"/>`})
	vmlDrawing(t, book, "xl", firstSheet, `<v:shape id="_x0000_s1025"><v:imagedata o:relid="rId3"/></v:shape>`)
	book.Rel("xl/drawings/vmlDrawing1.vml", ooxmltest.RelImage, "../media/image3.emf")
	word := ooxmltest.Docx(wordPicture("rId1", ""))
	word.Rel("word/document.xml", ooxmltest.RelImage, "media/image1.emf")
	for _, c := range []struct {
		name   string
		pkg    *ooxmltest.Package
		images []string
		notes  int
	}{
		{"slides", deck, []string{"ppt/media/image1.emf", "ppt/media/image2.emf"}, 2},
		{"drawing", drawing, []string{"visio/media/image1.emf"}, 1},
		{"sheet", book, []string{"xl/media/image3.emf"}, 1},
		{"word", word, []string{"word/media/image1.emf"}, 1},
	} {
		for _, name := range c.images {
			c.pkg.AddBytes(name, "image/x-emf", look)
		}
		data := c.pkg.Bytes()
		opts := gofastcore.Options{Images: gofastcore.ImagesNone, Workers: 1}
		want := extractWith(t, data, opts)
		if got := strings.Count(drawnLines(want), " of "); got != c.notes {
			t.Fatalf("%s: %d notes, want %d", c.name, got, c.notes)
		}
		whole, err := json.Marshal(want)
		if err != nil {
			t.Fatal(err)
		}
		ctx := &doneAt{Context: t.Context()}
		ctx.n.Store(math.MaxInt64)
		if _, err := gofastooxml.Extract(ctx, bytes.NewReader(data), int64(len(data)), &opts); err != nil {
			t.Fatal(err)
		}
		all := ctx.asked.Load()
		for n := int64(0); n < all; n += max(all/60, 1) {
			ctx := &doneAt{Context: t.Context()}
			ctx.n.Store(n)
			if doc, err := gofastooxml.Extract(ctx, bytes.NewReader(data), int64(len(data)), &opts); doc != nil || !errors.Is(err, context.Canceled) {
				t.Fatalf("%s, ended after %d of %d: %v", c.name, n, all, err)
			}
			f, err := gofastooxml.OpenBytes(data, &opts)
			if err != nil {
				t.Fatal(err)
			}
			ctx = &doneAt{Context: t.Context()}
			ctx.n.Store(n)
			f.Document(ctx)
			doc, err := f.Document(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			if js, err := json.Marshal(doc); err != nil || !bytes.Equal(js, whole) {
				t.Fatalf("%s, after a reading that ended after %d of %d: another document, %v", c.name, n, all, err)
			}
		}
	}
}

// TestDrawingTextHeld: the text of drawings that is held until it is known
// where it goes is within the text the document may hold, also where none of it
// is given: here each drawing is the look of a file that is read. The document
// is the same with any number of workers.
func TestDrawingTextHeld(t *testing.T) {
	const n = 30
	const sheetType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	inner := ooxmltest.Xlsx(ooxmltest.Sheet{Name: "Inner", Data: xlRow(1, xlStr("A1", "inner"))}).Bytes()
	for _, last := range []string{"", "the last is shown as it is"} {
		var slides []ooxmltest.Slide
		for i := range n {
			look := `<p:oleObj name="Sheet" r:id="rId3" progId="Excel.Sheet.12"><p:embed/>` + slidePicture(9, "rId2", "") + `</p:oleObj>`
			s := ooxmltest.Slide{Shapes: frame(2, 10, 10, 100, 50, "http://schemas.openxmlformats.org/presentationml/2006/ole", look)}
			if i == n-1 && last != "" {
				s.Shapes = slidePicture(9, "rId2", "")
			}
			slides = append(slides, s)
		}
		deck := ooxmltest.Pptx(slides...)
		for i := range n {
			deck.AddBytes(fmt.Sprintf("ppt/media/image%d.emf", i+1), "image/x-emf", emf(nil, false, strings.Repeat("label ", 1000)))
			deck.AddBytes(fmt.Sprintf("ppt/embeddings/sheet%d.xlsx", i+1), sheetType, inner)
			s := fmt.Sprintf("ppt/slides/slide%d.xml", i+1)
			deck.Rel(s, ooxmltest.RelImage, fmt.Sprintf("../media/image%d.emf", i+1))
			deck.Rel(s, ooxmltest.RelPackage, fmt.Sprintf("../embeddings/sheet%d.xlsx", i+1))
		}
		data := deck.Bytes()
		child, reads := reader(t)
		var first []byte
		for _, workers := range []int{1, 2, 8, 8} {
			opts := gofastcore.Options{Images: gofastcore.ImagesNone, Workers: workers, Child: child, ChildReads: reads, Limits: gofastcore.Limits{MaxTextBytes: 60 << 10}}
			doc := extractWith(t, data, opts)
			js, err := json.Marshal(doc)
			if err != nil {
				t.Fatal(err)
			}
			if first == nil {
				first = js
			}
			if !bytes.Equal(js, first) {
				t.Errorf("%d workers give another document", workers)
			}
			left := strings.Contains(string(js), "the text of 1 drawing (WMF or EMF) is left out")
			if left != (last != "") || strings.Contains(string(js), "label") {
				t.Errorf("%q, %d workers: text is said to be left out: %v", last, workers, left)
			}
		}
	}
}

// TestLargeDrawings: a drawing is read whole on either side of the sizes at
// which the room for it is made at once.
func TestLargeDrawings(t *testing.T) {
	const at = 2 << 20 // internal/media's maxKept/2
	small := len(emf(nil, false, "label"))
	for _, size := range []int{at - 4, at, at + 4, 2*at + 4, 5 * at} {
		// A record that nothing is read of makes up the size.
		file := emf(nil, false, "label")
		filler := make([]byte, size-small)
		binary.LittleEndian.PutUint32(filler, 70) // EMR_GDICOMMENT
		binary.LittleEndian.PutUint32(filler[4:], uint32(len(filler)))
		binary.LittleEndian.PutUint32(filler[8:], uint32(len(filler)-12))
		for i := 12; i < len(filler); i++ {
			filler[i] = byte(i * i >> 7)
		}
		file = append(append(file[:100:100], filler...), file[100:]...)
		binary.LittleEndian.PutUint32(file[48:], uint32(len(file)))
		binary.LittleEndian.PutUint32(file[52:], binary.LittleEndian.Uint32(file[52:])+1)
		pkg := ooxmltest.Docx(wordPicture("rId1", ""))
		pkg.AddBytes("word/media/image1.emf", "image/x-emf", file)
		pkg.Rel("word/document.xml", ooxmltest.RelImage, "media/image1.emf")
		doc, err := extract(t, pkg.Bytes(), &gofastcore.Options{Images: gofastcore.ImagesData})
		if err != nil {
			t.Fatal(err)
		}
		if got := drawnLines(doc); !strings.Contains(got, "label") {
			t.Errorf("%d bytes: drawn %q", size, got)
		}
		found := false
		for _, b := range doc.Parts[0].Blocks {
			if b.Image != nil {
				found = true
				if !bytes.Equal(b.Image.Data, file) {
					t.Errorf("%d bytes: %d bytes given, or others", size, len(b.Image.Data))
				}
			}
		}
		if !found {
			t.Errorf("%d bytes: no picture", size)
		}
	}
}
