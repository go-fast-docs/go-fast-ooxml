// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastooxml_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"image/png"
	"os"
	"reflect"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
	gofastooxml "github.com/go-fast-docs/go-fast-ooxml"
	"github.com/go-fast-docs/go-fast-ooxml/internal/ooxmltest"
)

// grid is a picture as the letters of its pixels, a string a row.
type grid []string

// storedGrid is the picture the tests place: no two of its eight
// positions are alike.
var storedGrid = grid{"abc", "def"}

// png writes the grid as a PNG: a letter is a shade.
func (g grid) png(t testing.TB) []byte {
	t.Helper()
	img := image.NewGray(image.Rect(0, 0, len(g[0]), len(g)))
	for y, row := range g {
		for x := range row {
			img.SetGray(x, y, color.Gray{row[x]})
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// readGrid reads a grid back from the data of a picture.
func readGrid(t testing.TB, data []byte) string {
	t.Helper()
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	var rows grid
	for y := range img.Bounds().Dy() {
		row := ""
		for x := range img.Bounds().Dx() {
			row += string(rune(color.GrayModel.Convert(img.At(x, y)).(color.Gray).Y))
		}
		rows = append(rows, row)
	}
	return strings.Join(rows, "/")
}

// shown returns the grid as Office shows it: mirrored first, then turned
// clockwise by quarters.
func (g grid) shown(flipH, flipV bool, quarters int) string {
	rows := make([][]byte, len(g))
	for i, r := range g {
		rows[i] = []byte(r)
		if flipH {
			slices.Reverse(rows[i])
		}
	}
	if flipV {
		slices.Reverse(rows)
	}
	for range quarters {
		turned := make([][]byte, len(rows[0]))
		for x := range turned {
			for _, row := range slices.Backward(rows) {
				turned[x] = append(turned[x], row[x])
			}
		}
		rows = turned
	}
	return string(bytes.Join(rows, []byte("/")))
}

// placements are the ways a file can say a position, and what the ID
// then has after it.
var placements = []struct {
	flipH, flipV bool
	rot          float64 // degrees
	quarters     int     // the nearest
	suffix       string
}{
	{false, false, 0, 0, ""}, {false, false, 90, 1, "-r90"}, {false, false, 180, 2, "-r180"}, {false, false, 270, 3, "-r270"},
	{true, false, 0, 0, "-m"}, {true, false, 90, 1, "-m90"}, {true, false, 180, 2, "-m180"}, {true, false, 270, 3, "-m270"},
	{false, true, 0, 0, "-m180"}, {false, true, 90, 1, "-m270"}, {true, true, 0, 0, "-r180"}, {true, true, 270, 3, "-r90"},
	{false, false, 12, 0, ""}, {false, false, -80, 3, "-r270"}, {true, false, 352, 0, "-m"},
}

func xfrmAttrs(flipH, flipV bool, rot float64) string {
	s := fmt.Sprintf(` rot="%d"`, int(rot*60000))
	if flipH {
		s += ` flipH="1"`
	}
	if flipV {
		s += ` flipV="true"`
	}
	return s
}

// slidePicture is a p:pic turned and mirrored.
func slidePicture(id int, rel, attrs string) string {
	return strings.Replace(picture(id, rel, "", float64(10*id), 10, 30, 20, ""), "<a:xfrm", "<a:xfrm"+attrs, 1)
}

// wordPicture is a drawing with a pic:pic turned and mirrored.
func wordPicture(rel, attrs string) string {
	return `<w:p><w:r><w:drawing><wp:inline><wp:extent cx="914400" cy="457200"/><wp:docPr id="1" name="Picture 1"/>` +
		`<a:graphic><a:graphicData><pic:pic><pic:nvPicPr><pic:cNvPr id="0" name="p"/><pic:cNvPicPr/></pic:nvPicPr><pic:blipFill><a:blip r:embed="` + rel + `"/></pic:blipFill>` +
		`<pic:spPr><a:xfrm` + attrs + `><a:off x="0" y="0"/><a:ext cx="914400" cy="457200"/></a:xfrm></pic:spPr></pic:pic></a:graphicData></a:graphic></wp:inline></w:drawing></w:r></w:p>`
}

// images returns the images of a document.
func images(doc *gofastcore.Document) (out []*gofastcore.Image) {
	for i := range doc.Parts {
		for j := range doc.Parts[i].Blocks {
			if img := doc.Parts[i].Blocks[j].Image; img != nil {
				out = append(out, img)
			}
		}
	}
	return out
}

// TestPictureAsShown: the data of a picture that a document or a slide
// turns or mirrors is the picture as it is shown there, each position is
// an image with an ID of its own that has its data once, and the ID and
// the size are the same without the data.
func TestPictureAsShown(t *testing.T) {
	var body, shapes strings.Builder
	for i, p := range placements {
		attrs := xfrmAttrs(p.flipH, p.flipV, p.rot)
		body.WriteString(wordPicture("rId1", attrs))
		shapes.WriteString(slidePicture(i+2, "rId2", attrs))
	}
	data := storedGrid.png(t)
	doc := ooxmltest.Docx(body.String()).AddBytes("word/media/image1.png", "image/png", data)
	doc.Rel("word/document.xml", ooxmltest.RelImage, "media/image1.png")
	deck := ooxmltest.Pptx(ooxmltest.Slide{Shapes: shapes.String()}).AddBytes("ppt/media/image1.png", "image/png", data)
	deck.Rel("ppt/slides/slide1.xml", ooxmltest.RelImage, "../media/image1.png")
	for name, pkg := range map[string]*ooxmltest.Package{"word": doc, "ppt": deck} {
		with := images(extractWith(t, pkg.Bytes(), gofastcore.Options{Images: gofastcore.ImagesData}))
		without := images(extractWith(t, pkg.Bytes(), gofastcore.Options{}))
		if len(with) != len(placements) || len(without) != len(placements) {
			t.Fatalf("%s: %d and %d images, want %d", name, len(with), len(without), len(placements))
		}
		given := map[string]bool{}
		for i, p := range placements {
			img, want := with[i], storedGrid.shown(p.flipH, p.flipV, p.quarters)
			id := name + "/media/image1.png" + p.suffix
			if img.ID != id || img.Width != strings.Index(want, "/") || img.Height != strings.Count(want, "/")+1 || img.MIME != "image/png" {
				t.Errorf("%+v: %s %s %dx%d, want %s as %s", p, img.ID, img.MIME, img.Width, img.Height, id, want)
			}
			if m := without[i]; m.ID != img.ID || m.Width != img.Width || m.Height != img.Height || m.Data != nil {
				t.Errorf("%+v: without data %+v", p, m)
			}
			if given[id] {
				if img.Data != nil {
					t.Errorf("%+v: the data is given twice", p)
				}
				continue
			}
			given[id] = true
			if img.Data == nil {
				t.Errorf("%+v: no data", p)
			} else if got := readGrid(t, img.Data); got != want {
				t.Errorf("%+v: %s, want %s", p, got, want)
			}
			if p.suffix == "" && !bytes.Equal(img.Data, data) {
				t.Errorf("%+v: a picture shown as it is stored has other bytes", p)
			}
		}
	}
}

func extractWith(t *testing.T, data []byte, opts gofastcore.Options) *gofastcore.Document {
	t.Helper()
	doc, err := gofastooxml.Extract(context.Background(), bytes.NewReader(data), int64(len(data)), &opts)
	if err != nil {
		t.Fatal(err)
	}
	return doc
}

// TestPictureAsShownInGroups: a group that is turned or mirrored turns
// and mirrors the pictures in it, and a picture without a place of its
// own, in a placeholder, is as it is stored.
func TestPictureAsShownInGroups(t *testing.T) {
	group := func(attrs, inside string) string {
		return `<p:grpSp><p:nvGrpSpPr><p:cNvPr id="90" name="g"/><p:cNvGrpSpPr/><p:nvPr/></p:nvGrpSpPr><p:grpSpPr><a:xfrm` + attrs +
			`><a:off x="0" y="0"/><a:ext cx="1270000" cy="1270000"/><a:chOff x="0" y="0"/><a:chExt cx="1270000" cy="1270000"/></a:xfrm></p:grpSpPr>` + inside + `</p:grpSp>`
	}
	for _, c := range []struct{ shapes, suffix, want string }{
		{group(` rot="5400000"`, slidePicture(2, "rId2", "")), "-r90", storedGrid.shown(false, false, 1)},
		{group(` flipH="1"`, slidePicture(2, "rId2", "")), "-m", storedGrid.shown(true, false, 0)},
		// Turned by the picture, then mirrored by the group.
		{group(` flipH="1"`, slidePicture(2, "rId2", ` rot="5400000"`)), "-m270", grid(strings.Split(storedGrid.shown(false, false, 1), "/")).shown(true, false, 0)},
		// Half a turn and half a turn back.
		{group(` rot="10800000"`, slidePicture(2, "rId2", ` rot="10800000"`)), "", storedGrid.shown(false, false, 0)},
		{strings.Replace(slidePicture(2, "rId2", ` rot="5400000"`), "<p:nvPr/>", `<p:nvPr><p:ph type="pic" idx="1"/></p:nvPr>`, 1), "-r90", storedGrid.shown(false, false, 1)},
	} {
		pkg := ooxmltest.Pptx(ooxmltest.Slide{Shapes: c.shapes}).AddBytes("ppt/media/image1.png", "image/png", storedGrid.png(t))
		pkg.Rel("ppt/slides/slide1.xml", ooxmltest.RelImage, "../media/image1.png")
		got := images(extractWith(t, pkg.Bytes(), gofastcore.Options{Images: gofastcore.ImagesData}))
		if len(got) != 1 || got[0].ID != "ppt/media/image1.png"+c.suffix || readGrid(t, got[0].Data) != c.want {
			t.Errorf("%s: %d images, %+v; want %s as %s", c.shapes, len(got), got, c.suffix, c.want)
		}
	}
}

// layoutDeck is a presentation of n slides on one layout that shows a
// turned picture, with the same picture upright on every second slide.
func layoutDeck(t *testing.T, n int) *ooxmltest.Package {
	slides := make([]ooxmltest.Slide, n)
	for i := range slides {
		if i%2 == 1 {
			slides[i].Shapes = slidePicture(2, "rId2", "")
		}
	}
	pkg := ooxmltest.Pptx(slides...).AddBytes("ppt/media/image1.png", "image/png", storedGrid.png(t))
	for i := range slides {
		if i%2 == 1 {
			pkg.Rel(fmt.Sprintf("ppt/slides/slide%d.xml", i+1), ooxmltest.RelImage, "../media/image1.png")
		}
	}
	id := pkg.Rel("ppt/slideLayouts/slideLayout1.xml", ooxmltest.RelImage, "../media/image1.png")
	return pkg.Layout("", slidePicture(9, id, ` rot="16200000"`), "")
}

// TestPictureAsShownOnEverySlide: a turned picture of a layout is on each
// slide, the first has its data, and all this is the same for any number
// of workers and however the slides are asked for.
func TestPictureAsShownOnEverySlide(t *testing.T) {
	data := layoutDeck(t, 12).Bytes()
	var first []byte
	for _, workers := range []int{1, 2, 7} {
		opts := gofastcore.Options{Images: gofastcore.ImagesData, Workers: workers}
		doc := extractWith(t, data, opts)
		js, err := json.Marshal(doc)
		if err != nil {
			t.Fatal(err)
		}
		if first == nil {
			first = js
		} else if !bytes.Equal(first, js) {
			t.Errorf("%d workers give another document", workers)
		}
		turned := 0
		for i, img := range images(doc) {
			switch img.ID {
			case "ppt/media/image1.png-r270":
				if turned++; (img.Data != nil) != (turned == 1) || img.Width != 2 || img.Height != 3 {
					t.Errorf("image %d: %+v", i, img)
				}
			case "ppt/media/image1.png":
			default:
				t.Errorf("image %d: %s", i, img.ID)
			}
		}
		if turned != 12 {
			t.Errorf("%d turned images, want 12", turned)
		}
		f, err := gofastooxml.OpenBytes(data, &opts)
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
		for i, img := range images(&parts) {
			if want := images(doc)[i]; img.ID != want.ID || !bytes.Equal(img.Data, want.Data) {
				t.Errorf("Parts: image %d is %s, %d bytes", i, img.ID, len(img.Data))
			}
		}
		part, err := f.Part(context.Background(), 5)
		if err != nil {
			t.Fatal(err)
		}
		parts.Parts = []gofastcore.Part{part}
		if got := images(&parts); len(got) != 1 || readGrid(t, got[0].Data) != storedGrid.shown(false, false, 3) {
			t.Errorf("Part: %+v", got)
		}
		f.Close()
	}
}

// asStored returns the messages of image.as_stored of the parts.
func asStored(doc *gofastcore.Document) (out []string) {
	for _, p := range doc.Parts {
		for _, w := range p.Warnings {
			if w.Code == gofastcore.WarnImageAsStored && w.Severity == gofastcore.SeverityWarning {
				out = append(out, w.Message)
			}
		}
	}
	return out
}

// TestPictureAsStored: a turned picture that cannot be decoded, or that a
// limit leaves no room for, is given as it is stored, with its size, and
// the part says so.
func TestPictureAsStored(t *testing.T) {
	var g bytes.Buffer
	if err := gif.Encode(&g, image.NewGray(image.Rect(0, 0, 5, 3)), nil); err != nil {
		t.Fatal(err)
	}
	stored := storedGrid.png(t)
	large := pngBytes(t, 400, 300) // 1,440,000 bytes of memory, where PictureWork times the limit is less
	for _, c := range []struct {
		name, mime string
		data       []byte
		limit      int64
		id         string
		w, h       int
		message    string
		exceeded   bool
	}{
		{"image1.gif", "image/gif", g.Bytes(), 0, "ppt/media/image1.gif", 5, 3, "its format is not decoded here: image/gif", false},
		{"image1.emf", "image/x-emf", []byte("not looked at"), 0, "ppt/media/image1.emf", 0, 0, "its format is not decoded here: image/x-emf", false},
		{"image1.png", "image/png", stored[:50], 0, "ppt/media/image1.png", 3, 2, "it is not decoded: png: invalid format", false},
		{"image1.png", "image/png", large, 1200000 / gofastcore.PictureWork, "ppt/media/image1.png", 400, 300, "it is not decoded: decoding it would take more than the limits allow", true},
	} {
		pkg := ooxmltest.Pptx(ooxmltest.Slide{Shapes: slidePicture(2, "rId2", ` rot="5400000"`) + slidePicture(3, "rId2", ` rot="5400000"`)}).AddBytes("ppt/media/"+c.name, c.mime, c.data)
		pkg.Rel("ppt/slides/slide1.xml", ooxmltest.RelImage, "../media/"+c.name)
		opts := gofastcore.Options{Images: gofastcore.ImagesData, Limits: gofastcore.Limits{MaxDecodedBytes: c.limit}}
		doc := extractWith(t, pkg.Bytes(), opts)
		got := images(doc)
		if len(got) != 2 || !bytes.Equal(got[0].Data, c.data) || got[1].Data != nil {
			t.Fatalf("%s: %+v", c.name, got)
		}
		for _, img := range got {
			if img.ID != c.id || img.Width != c.w || img.Height != c.h {
				t.Errorf("%s: %s %dx%d, want %s %dx%d", c.name, img.ID, img.Width, img.Height, c.id, c.w, c.h)
			}
		}
		msgs := asStored(doc)
		if len(msgs) != 1 || !strings.HasPrefix(msgs[0], "the data of 2 images is not as the document shows them; of the first: the document turns or mirrors it, and "+c.message) {
			t.Errorf("%s: %q", c.name, msgs)
		}
		if doc.Parts[0].Has(gofastcore.WarnLimitExceeded) != c.exceeded {
			t.Errorf("%s: warnings %v", c.name, doc.Parts[0].Warnings)
		}
		// Without the data there is nothing to say.
		if msgs := asStored(extractWith(t, pkg.Bytes(), gofastcore.Options{})); len(msgs) != 0 {
			t.Errorf("%s: without data %q", c.name, msgs)
		}
	}
}

// croppedGrid is the picture the crops are tried on.
var croppedGrid = grid{"abcd", "efgh"}

// crops are the ways a file can crop it: what is cut off each side, and
// what the ID then has after it. A crop alone leaves the picture whole,
// as it is stored, so the ID and the data are the stored picture's and
// only the Crop says what is cut off; a turn or a mirror is what changes
// the ID and the data. shown is the whole picture, turned and mirrored;
// an empty shown is it as it is stored.
var crops = []struct {
	cut           gofastcore.ImageCrop // as the file says it
	flipH         bool
	quarters      int
	suffix, shown string
	says          *gofastcore.ImageCrop
}{
	{gofastcore.ImageCrop{Left: 0.25, Bottom: 0.5}, false, 0, "", "", &gofastcore.ImageCrop{Left: 0.25, Bottom: 0.5, Width: 4, Height: 2}},
	// The side cut is that of the picture as it is stored.
	{gofastcore.ImageCrop{Left: 0.25, Bottom: 0.5}, true, 0, "-m", "dcba/hgfe", &gofastcore.ImageCrop{Left: 0.25, Bottom: 0.5, Width: 4, Height: 2}},
	{gofastcore.ImageCrop{Right: 0.5}, false, 1, "-r90", "ea/fb/gc/hd", &gofastcore.ImageCrop{Right: 0.5, Width: 4, Height: 2}},
	// A border is not added, and not said.
	{gofastcore.ImageCrop{Left: -0.5, Right: 0.25}, false, 0, "", "", &gofastcore.ImageCrop{Right: 0.25, Width: 4, Height: 2}},
	{gofastcore.ImageCrop{Left: -0.5, Top: -0.5}, false, 0, "", "", nil},
	// Less than half a pixel.
	{gofastcore.ImageCrop{Left: 0.1}, false, 0, "", "", nil},
	// Nothing is left.
	{gofastcore.ImageCrop{Left: 0.5, Right: 0.5}, false, 0, "", "", &gofastcore.ImageCrop{Left: 0.5, Right: 0.5, Width: 4, Height: 2}},
}

// checkCrops checks the images of a document that shows croppedGrid in
// each way of crops, stored with the given ID and bytes.
func checkCrops(t *testing.T, name, id string, stored []byte, extract func(gofastcore.ImageMode) *gofastcore.Document) {
	t.Helper()
	doc := extract(gofastcore.ImagesData)
	with, without := images(doc), images(extract(gofastcore.ImagesMeta))
	if len(with) != len(crops) || len(without) != len(crops) {
		t.Fatalf("%s: %d and %d images, want %d", name, len(with), len(without), len(crops))
	}
	given := map[string]bool{}
	for i, c := range crops {
		img, want := with[i], c.shown
		if want == "" {
			want = strings.Join(croppedGrid, "/")
		}
		if img.ID != id+c.suffix || img.Width != strings.Index(want+"/", "/") || img.Height != strings.Count(want, "/")+1 || !reflect.DeepEqual(img.Crop, c.says) {
			t.Errorf("%s %+v: %s %dx%d, crop %+v", name, c, img.ID, img.Width, img.Height, img.Crop)
		}
		if m := without[i]; m.ID != img.ID || m.Width != img.Width || m.Height != img.Height || m.Data != nil || !reflect.DeepEqual(m.Crop, c.says) {
			t.Errorf("%s %+v: without data %+v", name, c, m)
		}
		if given[img.ID] {
			if img.Data != nil {
				t.Errorf("%s %+v: the data is given twice", name, c)
			}
			continue
		}
		given[img.ID] = true
		if img.Data == nil {
			t.Errorf("%s %+v: no data", name, c)
		} else if c.suffix != "" {
			if got := readGrid(t, img.Data); got != want {
				t.Errorf("%s %+v: %s, want %s", name, c, got, want)
			}
		} else if !bytes.Equal(img.Data, stored) {
			t.Errorf("%s %+v: a crop alone changes the stored bytes", name, c)
		}
	}
	if w := asStored(doc); len(w) != 0 {
		t.Errorf("%s: %q", name, w)
	}
}

// TestPictureCropped: a picture that a document, a slide or a sheet crops
// is given whole, as it is stored, and the image says what is cut off and
// how large the picture is whole; a turn or a mirror is the only thing that
// changes its ID and data.
func TestPictureCropped(t *testing.T) {
	stored := croppedGrid.png(t)
	var word, vml, slide, sheet, names strings.Builder
	for i, c := range crops {
		src := fmt.Sprintf(`<a:srcRect l="%.0f" t="%.0f" r="%.0f" b="%.0f"/>`, c.cut.Left*1e5, c.cut.Top*1e5, c.cut.Right*1e5, c.cut.Bottom*1e5)
		if i == 0 {
			src = `<a:srcRect l="25%" b="50%"/>` // as Strict files say it
		}
		attrs := xfrmAttrs(c.flipH, false, float64(90*c.quarters))
		blip := func(s string) string { return strings.Replace(s, "</pic:blipFill>", src+"</pic:blipFill>", 1) }
		word.WriteString(blip(wordPicture("rId1", attrs)))
		slide.WriteString(strings.Replace(slidePicture(i+2, "rId2", attrs), "</p:blipFill>", src+"</p:blipFill>", 1))
		sheet.WriteString(fmt.Sprintf(`<xdr:oneCellAnchor><xdr:from><xdr:col>0</xdr:col><xdr:colOff>0</xdr:colOff><xdr:row>%d</xdr:row><xdr:rowOff>0</xdr:rowOff></xdr:from><xdr:ext cx="100" cy="100"/>`+
			`<xdr:pic><xdr:nvPicPr><xdr:cNvPr id="%d" name="p"/><xdr:cNvPicPr/></xdr:nvPicPr><xdr:blipFill><a:blip r:embed="rId1"/>%s</xdr:blipFill><xdr:spPr/></xdr:pic><xdr:clientData/></xdr:oneCellAnchor>`, i+1, i+3, src))
		if !c.flipH && c.quarters == 0 {
			// The legacy drawing says it in 65536ths, or as a fraction.
			vml.WriteString(fmt.Sprintf(`<w:p><w:r><w:pict><v:shape><v:imagedata r:id="rId1" cropleft="%.0ff" croptop="%v" cropright="%v" cropbottom="%.0ff"/></v:shape></w:pict></w:r></w:p>`,
				c.cut.Left*65536, c.cut.Top, c.cut.Right, c.cut.Bottom*65536))
			names.WriteString(" word/media/image1.png" + c.suffix)
		}
	}
	doc := ooxmltest.Docx(word.String()).AddBytes("word/media/image1.png", "image/png", stored)
	doc.Rel("word/document.xml", ooxmltest.RelImage, "media/image1.png")
	deck := ooxmltest.Pptx(ooxmltest.Slide{Shapes: slide.String()}).AddBytes("ppt/media/image1.png", "image/png", stored)
	deck.Rel("ppt/slides/slide1.xml", ooxmltest.RelImage, "../media/image1.png")
	for name, pkg := range map[string]*ooxmltest.Package{"word": doc, "ppt": deck} {
		checkCrops(t, name, name+"/media/image1.png", stored, func(m gofastcore.ImageMode) *gofastcore.Document {
			return extractWith(t, pkg.Bytes(), gofastcore.Options{Images: m})
		})
	}

	// The same pictures in a legacy drawing.
	legacy := ooxmltest.Docx(vml.String()).AddBytes("word/media/image1.png", "image/png", stored)
	legacy.Rel("word/document.xml", ooxmltest.RelImage, "media/image1.png")
	got := ""
	for _, img := range images(extractWith(t, legacy.Bytes(), gofastcore.Options{})) {
		got += " " + img.ID
	}
	if got != names.String() {
		t.Errorf("legacy drawing:%s, want%s", got, names.String())
	}

	// A sheet's pictures are cropped, and not turned: all are one picture,
	// each with its own Crop, whose data is given once.
	book := ooxmltest.Xlsx(ooxmltest.Sheet{Name: "S", Data: xlRow(1, xlStr("A1", "cell")), Extra: `<drawing r:id="rId1"/>`})
	book.Rel(firstSheet, relBase+"drawing", "../drawings/drawing1.xml")
	book.Add("xl/drawings/drawing1.xml", ctDrawing, drawingHeader+sheet.String()+`</xdr:wsDr>`)
	book.Rel("xl/drawings/drawing1.xml", ooxmltest.RelImage, "../media/image1.png")
	book.AddBytes("xl/media/image1.png", "image/png", stored)
	given := false
	for i, img := range images(extractWith(t, book.Bytes(), gofastcore.Options{Images: gofastcore.ImagesData})) {
		c := crops[i]
		if img.ID != "xl/media/image1.png" || !reflect.DeepEqual(img.Crop, c.says) || (img.Data == nil) != given {
			t.Errorf("a sheet, %+v: %s, %d bytes, crop %+v", c, img.ID, len(img.Data), img.Crop)
		}
		if img.Data != nil && !bytes.Equal(img.Data, stored) {
			t.Errorf("a sheet, %+v: a crop alone changes the stored bytes", c)
		}
		given = given || img.Data != nil
	}
}

// TestPictureCroppedOnEverySlide: a picture of a layout in a group, which
// crops and mirrors it, is whole and mirrored on each slide that shows it,
// and a picture that is not decoded here is said to be turned or mirrored.
func TestPictureCroppedOnEverySlide(t *testing.T) {
	var g bytes.Buffer
	if err := gif.Encode(&g, image.NewGray(image.Rect(0, 0, 5, 3)), nil); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name, mime, id, message string
		data                    []byte
		says                    gofastcore.ImageCrop
	}{
		{"a.png", "image/png", "ppt/media/a.png-m", "", croppedGrid.png(t), gofastcore.ImageCrop{Left: 0.25, Width: 4, Height: 2}},
		{"a.gif", "image/gif", "ppt/media/a.gif", "the data of 1 image is not as the document shows it: the document turns or mirrors it, and its format is not decoded here: image/gif",
			g.Bytes(), gofastcore.ImageCrop{Left: 0.25, Width: 5, Height: 3}},
		{"a.emf", "image/x-emf", "ppt/media/a.emf", "the data of 1 image is not as the document shows it: the document turns or mirrors it, and its format is not decoded here: image/x-emf",
			[]byte("not looked at"), gofastcore.ImageCrop{Left: 0.25}},
	} {
		pkg := ooxmltest.Pptx(make([]ooxmltest.Slide, 3)...).AddBytes("ppt/media/"+c.name, c.mime, c.data)
		id := pkg.Rel("ppt/slideLayouts/slideLayout1.xml", ooxmltest.RelImage, "../media/"+c.name)
		pic := strings.Replace(slidePicture(9, id, ""), "</p:blipFill>", `<a:srcRect l="25000"/></p:blipFill>`, 1)
		pkg.Layout("", `<p:grpSp><p:nvGrpSpPr><p:cNvPr id="90" name="g"/><p:cNvGrpSpPr/><p:nvPr/></p:nvGrpSpPr><p:grpSpPr><a:xfrm flipH="1"><a:off x="0" y="0"/><a:ext cx="1270000" cy="1270000"/>`+
			`<a:chOff x="0" y="0"/><a:chExt cx="1270000" cy="1270000"/></a:xfrm></p:grpSpPr>`+pic+`</p:grpSp>`, "")
		doc := extractWith(t, pkg.Bytes(), gofastcore.Options{Images: gofastcore.ImagesData})
		got := images(doc)
		if len(got) != 3 {
			t.Fatalf("%s: %d images", c.name, len(got))
		}
		for i, img := range got {
			if img.ID != c.id || img.Crop == nil || *img.Crop != c.says || (img.Data != nil) != (i == 0) {
				t.Errorf("%s, slide %d: %+v", c.name, i+1, img)
			}
		}
		if c.message == "" {
			if got := readGrid(t, got[0].Data); got != "dcba/hgfe" {
				t.Errorf("%s: %s", c.name, got)
			}
		} else if !bytes.Equal(got[0].Data, c.data) {
			t.Errorf("%s: other bytes", c.name)
		}
		for i, m := range asStored(doc) {
			if m != c.message {
				t.Errorf("%s, warning %d: %s", c.name, i, m)
			}
		}
		if n := len(asStored(doc)); (n == 0) != (c.message == "") {
			t.Errorf("%s: %d warnings", c.name, n)
		}
	}
}

// TestPictureNames: a picture whose name is that of another and what a
// turn or a crop adds to it is an image of its own, and has its data.
func TestPictureNames(t *testing.T) {
	stored, other := croppedGrid.png(t), storedGrid.png(t)
	check := func(name string, pkg *ooxmltest.Package, want ...string) {
		t.Helper()
		for _, mode := range []gofastcore.ImageMode{gofastcore.ImagesMeta, gofastcore.ImagesData} {
			got := images(extractWith(t, pkg.Bytes(), gofastcore.Options{Images: mode}))
			if len(got) != len(want) {
				t.Fatalf("%s: %d images", name, len(got))
			}
			for i, img := range got {
				if img.ID != want[i] || mode == gofastcore.ImagesData && bytes.Equal(img.Data, other) != (i == 1) {
					t.Errorf("%s: image %d is %s, %d bytes; want %s", name, i+1, img.ID, len(img.Data), want[i])
				}
			}
		}
	}
	deck := ooxmltest.Pptx(ooxmltest.Slide{Shapes: slidePicture(2, "rId2", ` rot="10800000"`) + slidePicture(3, "rId3", "")}).
		AddBytes("ppt/media/a.png", "image/png", stored).AddBytes("ppt/media/a.png-r180", "image/png", other)
	deck.Rel("ppt/slides/slide1.xml", ooxmltest.RelImage, "../media/a.png")
	deck.Rel("ppt/slides/slide1.xml", ooxmltest.RelImage, "../media/a.png-r180")
	check("a slide", deck, "ppt/media/a.png-r180", "ppt/media/a.png-r180-r0")

	anchor := func(row int, rel, src string) string {
		return fmt.Sprintf(`<xdr:oneCellAnchor><xdr:from><xdr:col>0</xdr:col><xdr:colOff>0</xdr:colOff><xdr:row>%d</xdr:row><xdr:rowOff>0</xdr:rowOff></xdr:from><xdr:ext cx="100" cy="100"/>`+
			`<xdr:pic><xdr:nvPicPr><xdr:cNvPr id="%d" name="p"/><xdr:cNvPicPr/></xdr:nvPicPr><xdr:blipFill><a:blip r:embed="%s"/>%s</xdr:blipFill><xdr:spPr/></xdr:pic><xdr:clientData/></xdr:oneCellAnchor>`, row, row+2, rel, src)
	}
	book := ooxmltest.Xlsx(ooxmltest.Sheet{Name: "S", Data: xlRow(1, xlStr("A1", "cell")), Extra: `<drawing r:id="rId1"/>`})
	book.Rel(firstSheet, relBase+"drawing", "../drawings/drawing1.xml")
	book.Add("xl/drawings/drawing1.xml", ctDrawing, drawingHeader+anchor(1, "rId1", `<a:srcRect l="25000"/>`)+anchor(2, "rId2", "")+anchor(3, "rId1", `<a:srcRect l="50000"/>`)+`</xdr:wsDr>`)
	book.Rel("xl/drawings/drawing1.xml", ooxmltest.RelImage, "../media/a.png")
	book.Rel("xl/drawings/drawing1.xml", ooxmltest.RelImage, "../media/a.png-crop1-0-3-2")
	book.AddBytes("xl/media/a.png", "image/png", stored).AddBytes("xl/media/a.png-crop1-0-3-2", "image/png", other)
	check("a sheet", book, "xl/media/a.png", "xl/media/a.png-crop1-0-3-2-r0", "xl/media/a.png")
}

// TestPictureAsShownElsewhere: a picture that a sheet turns is not turned
// in the data, as docs/pictures.md says: no file tried has one.
func TestPictureAsShownElsewhere(t *testing.T) {
	pkg := ooxmltest.Xlsx(ooxmltest.Sheet{Name: "S", Data: xlRow(1, xlStr("A1", "cell")), Extra: `<drawing r:id="rId1"/>`})
	pkg.Rel(firstSheet, relBase+"drawing", "../drawings/drawing1.xml")
	pkg.Add("xl/drawings/drawing1.xml", ctDrawing, drawingHeader+`<xdr:oneCellAnchor><xdr:from><xdr:col>0</xdr:col><xdr:colOff>0</xdr:colOff><xdr:row>1</xdr:row><xdr:rowOff>0</xdr:rowOff></xdr:from><xdr:ext cx="100" cy="100"/>`+
		`<xdr:pic><xdr:nvPicPr><xdr:cNvPr id="3" name="Picture 1"/><xdr:cNvPicPr/></xdr:nvPicPr><xdr:blipFill><a:blip r:embed="rId1"/></xdr:blipFill><xdr:spPr><a:xfrm rot="5400000"><a:off x="0" y="0"/><a:ext cx="100" cy="100"/></a:xfrm></xdr:spPr></xdr:pic><xdr:clientData/></xdr:oneCellAnchor></xdr:wsDr>`)
	pkg.Rel("xl/drawings/drawing1.xml", ooxmltest.RelImage, "../media/image1.png")
	stored := storedGrid.png(t)
	pkg.AddBytes("xl/media/image1.png", "image/png", stored)
	got := images(extractWith(t, pkg.Bytes(), gofastcore.Options{Images: gofastcore.ImagesData}))
	if len(got) != 1 || got[0].ID != "xl/media/image1.png" || !bytes.Equal(got[0].Data, stored) {
		t.Errorf("%+v", got)
	}
}

// checkInks checks the images that extract gives of a document that shows
// testdata/cmyk.jpg, a JPEG of four inks: they have the IDs of want, the
// first has an RGB JPEG as its data, and without data they are the same.
func checkInks(t testing.TB, name string, extract func(gofastcore.ImageMode) *gofastcore.Document, want ...string) {
	t.Helper()
	with, without := extract(gofastcore.ImagesData), images(extract(gofastcore.ImagesMeta))
	got := images(with)
	if len(got) != len(want) || len(without) != len(want) {
		t.Fatalf("%s: %d and %d images, want %d", name, len(got), len(without), len(want))
	}
	for i, img := range got {
		if m := without[i]; img.ID != want[i] || m.ID != want[i] || m.Width != img.Width || m.Height != img.Height || m.Data != nil {
			t.Errorf("%s: image %d is %s %dx%d, without data %s %dx%d; want %s", name, i+1, img.ID, img.Width, img.Height, m.ID, m.Width, m.Height, want[i])
		}
		if i > 0 && want[i] == want[0] {
			if img.Data != nil {
				t.Errorf("%s: image %d has its data again", name, i+1)
			}
			continue
		}
		cfg, format, err := image.DecodeConfig(bytes.NewReader(img.Data))
		if err != nil || format != "jpeg" || cfg.ColorModel != color.YCbCrModel || cfg.Width != img.Width || cfg.Height != img.Height {
			t.Errorf("%s: image %d is a %s of %dx%d, %v", name, i+1, format, cfg.Width, cfg.Height, err)
		}
	}
	for _, p := range with.Parts {
		if p.Has(gofastcore.WarnImageAsStored) {
			t.Errorf("%s: %v", name, p.Warnings)
		}
	}
}

// inks returns testdata/cmyk.jpg, which go-fast-core's
// picture/testdata/make.py makes: 23 wide and 17 high.
func inks(t testing.TB) []byte {
	t.Helper()
	data, err := os.ReadFile("testdata/cmyk.jpg")
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// TestPictureInks: a JPEG of four inks is given as an RGB JPEG, also where
// the document neither crops nor turns it, with the ID it has as it is
// stored.
func TestPictureInks(t *testing.T) {
	data := inks(t)
	check := func(name string, pkg *ooxmltest.Package, want ...string) {
		t.Helper()
		checkInks(t, name, func(m gofastcore.ImageMode) *gofastcore.Document {
			return extractWith(t, pkg.Bytes(), gofastcore.Options{Images: m})
		}, want...)
	}
	deck := ooxmltest.Pptx(ooxmltest.Slide{Shapes: slidePicture(2, "rId2", "")}, ooxmltest.Slide{Shapes: slidePicture(2, "rId2", "") + slidePicture(3, "rId2", ` rot="10800000"`)}).
		AddBytes("ppt/media/a.jpg", "image/jpeg", data)
	deck.Rel("ppt/slides/slide1.xml", ooxmltest.RelImage, "../media/a.jpg")
	deck.Rel("ppt/slides/slide2.xml", ooxmltest.RelImage, "../media/a.jpg")
	check("slides", deck, "ppt/media/a.jpg", "ppt/media/a.jpg", "ppt/media/a.jpg-r180")

	text := ooxmltest.Docx(wordPicture("rId1", "")).AddBytes("word/media/a.jpg", "image/jpeg", data)
	text.Rel("word/document.xml", ooxmltest.RelImage, "media/a.jpg")
	check("a text", text, "word/media/a.jpg")

	book := ooxmltest.Xlsx(ooxmltest.Sheet{Name: "S", Data: xlRow(1, xlStr("A1", "cell")), Extra: `<drawing r:id="rId1"/>`})
	book.Rel(firstSheet, relBase+"drawing", "../drawings/drawing1.xml")
	book.Add("xl/drawings/drawing1.xml", ctDrawing, drawingHeader+`<xdr:oneCellAnchor><xdr:from><xdr:col>0</xdr:col><xdr:colOff>0</xdr:colOff><xdr:row>1</xdr:row><xdr:rowOff>0</xdr:rowOff></xdr:from><xdr:ext cx="100" cy="100"/>`+
		`<xdr:pic><xdr:nvPicPr><xdr:cNvPr id="3" name="p"/><xdr:cNvPicPr/></xdr:nvPicPr><xdr:blipFill><a:blip r:embed="rId1"/></xdr:blipFill><xdr:spPr/></xdr:pic><xdr:clientData/></xdr:oneCellAnchor></xdr:wsDr>`)
	book.Rel("xl/drawings/drawing1.xml", ooxmltest.RelImage, "../media/a.jpg")
	book.AddBytes("xl/media/a.jpg", "image/jpeg", data)
	check("a sheet", book, "xl/media/a.jpg")

	// A drawing: on a page, and on the page behind two others.
	const shape = `<Shape ID="1" Type="Foreign"><Cell N="PinX" V="2"/><Cell N="PinY" V="2"/><Cell N="Width" V="2"/><Cell N="Height" V="2"/><ForeignData ForeignType="Bitmap"><Rel r:id="pic1"/></ForeignData></Shape>`
	for name, d := range map[string]struct {
		pages []ooxmltest.VisioPage
		part  string
		want  []string
	}{
		"a page":            {[]ooxmltest.VisioPage{{Name: "P", Shapes: shape}}, "visio/pages/page1.xml", []string{"visio/media/a.jpg"}},
		"a page behind two": {[]ooxmltest.VisioPage{{Name: "P", Back: "2"}, {Name: "Q", Back: "2"}, {Name: "B", Background: true, Shapes: shape}}, "visio/pages/page3.xml", []string{"visio/media/a.jpg", "visio/media/a.jpg"}},
	} {
		pkg := ooxmltest.Visio{Pages: d.pages}.Package()
		pkg.RelID(d.part, "pic1", relBase+"image", "../media/a.jpg")
		pkg.AddBytes("visio/media/a.jpg", "image/jpeg", data)
		check(name, pkg, d.want...)
	}
}

// TestPictureAnyWorkers: many pictures of one part are the same, each with
// its data in the same block, and so are the warnings, for any number of
// workers and under any limit.
func TestPictureAnyWorkers(t *testing.T) {
	stored := make([][]byte, 5)
	for i := range stored {
		g := make(grid, 30+10*i)
		for y := range g {
			row := make([]byte, 50)
			for x := range row {
				row[x] = 'a' + byte((x*x*7+y*13+x*y*i)%26)
			}
			g[y] = string(row)
		}
		stored[i] = g.png(t)
	}
	stored[4] = stored[4][:len(stored[4])-30]
	var body strings.Builder
	for i := range 20 {
		turn := ""
		if i%3 > 0 {
			turn = fmt.Sprintf(` rot="%d"`, i%3*5400000)
		}
		body.WriteString(strings.Replace(wordPicture(fmt.Sprintf("rId%d", 1+i%5), turn), "</pic:blipFill>", fmt.Sprintf(`<a:srcRect l="%d"/></pic:blipFill>`, i%4*10000), 1))
	}
	pkg := ooxmltest.Docx(body.String())
	for i, data := range stored {
		name := fmt.Sprintf("media/%d.png", i)
		pkg.AddBytes("word/"+name, "image/png", data)
		pkg.Rel("word/document.xml", ooxmltest.RelImage, name)
	}
	data := pkg.Bytes()
	for _, limit := range []int64{0, 60_000, 20_000, 12_000} {
		var first []byte
		for _, workers := range []int{1, 2, 7} {
			doc := extractWith(t, data, gofastcore.Options{Images: gofastcore.ImagesData, Workers: workers, Limits: gofastcore.Limits{MaxDecodedBytes: limit}})
			js, err := json.Marshal(doc)
			if err != nil {
				t.Fatal(err)
			}
			if first == nil {
				first = js
			} else if !bytes.Equal(first, js) {
				t.Errorf("limit %d: %d workers give another document", limit, workers)
			}
			if limit == 0 && len(images(doc)) != 20 {
				t.Errorf("%d images", len(images(doc)))
			}
		}
	}
}

// TestPictureInLastPart: a picture of the last part, which is still
// being made when all is read, is there, and so is its part.
func TestPictureInLastPart(t *testing.T) {
	pkg := ooxmltest.Pptx(ooxmltest.Slide{}, ooxmltest.Slide{}, ooxmltest.Slide{Shapes: slidePicture(2, "rId2", ` rot="5400000"`)}).
		AddBytes("ppt/media/a.png", "image/png", pngBytes(t, 700, 500))
	pkg.Rel("ppt/slides/slide3.xml", ooxmltest.RelImage, "../media/a.png")
	data := pkg.Bytes()
	for _, workers := range []int{1, 4} {
		opts := gofastcore.Options{Images: gofastcore.ImagesData, Workers: workers}
		check := func(how string, parts ...gofastcore.Part) {
			t.Helper()
			got := images(&gofastcore.Document{Parts: parts})
			if len(got) != 1 || got[0].ID != "ppt/media/a.png-r90" || got[0].Data == nil || parts[len(parts)-1].Number != 3 {
				t.Errorf("%s, %d workers: %d parts, images %+v", how, workers, len(parts), got)
			}
		}
		check("Extract", extractWith(t, data, opts).Parts...)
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
		check("Parts", parts...)
		part, err := f.Part(context.Background(), 3)
		if err != nil {
			t.Fatal(err)
		}
		check("Part", part)
		f.Close()
	}
}

// TestPicturePartsLeft: a loop over the parts that is left early, or whose
// context ends in it, gets no part after that, with pictures being made.
func TestPicturePartsLeft(t *testing.T) {
	slides := make([]ooxmltest.Slide, 12)
	for i := range slides {
		slides[i].Shapes = slidePicture(2, "rId2", ` rot="5400000"`)
	}
	pkg := ooxmltest.Pptx(slides...)
	for i := range slides {
		name := fmt.Sprintf("media/%d.png", i)
		pkg.AddBytes("ppt/"+name, "image/png", pngBytes(t, 100+i, 80))
		pkg.Rel(fmt.Sprintf("ppt/slides/slide%d.xml", i+1), ooxmltest.RelImage, "../"+name)
	}
	data := pkg.Bytes()
	for _, workers := range []int{1, 4} {
		for _, c := range []struct {
			at        int
			cancelled bool
		}{{3, false}, {3, true}, {len(slides), true}} {
			f, err := gofastooxml.OpenBytes(data, &gofastcore.Options{Images: gofastcore.ImagesData, Workers: workers})
			if err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithCancel(context.Background())
			n, failed := 0, error(nil)
			for part, err := range f.Parts(ctx) {
				if failed != nil {
					t.Fatal("a part after the error")
				}
				if failed = err; err != nil {
					continue
				}
				if n++; part.Number != n || len(part.Blocks) == 0 || part.Blocks[0].Image.Width != 80 || part.Blocks[0].Image.Data == nil {
					t.Errorf("part %d is %d", n, part.Number)
				}
				if n == c.at && c.cancelled {
					cancel()
				} else if n == c.at {
					break
				}
			}
			// Ended in the last part, there is nothing left to give up.
			if cancel(); n != c.at || (c.cancelled && c.at < len(slides)) != errors.Is(failed, context.Canceled) {
				t.Errorf("%d workers, %+v: %d parts, %v", workers, c, n, failed)
			}
			f.Close()
		}
	}
}

// TestPictureAsShownCancelled: the end of the context while a picture is
// turned ends the reading.
func TestPictureAsShownCancelled(t *testing.T) {
	pkg := ooxmltest.Pptx(ooxmltest.Slide{Shapes: slidePicture(2, "rId2", ` rot="5400000"`)}).AddBytes("ppt/media/image1.png", "image/png", pngBytes(t, 800, 600))
	pkg.Rel("ppt/slides/slide1.xml", ooxmltest.RelImage, "../media/image1.png")
	data := pkg.Bytes()
	ctx := &countedContext{Context: context.Background(), after: 1 << 30}
	if _, err := gofastooxml.Extract(ctx, bytes.NewReader(data), int64(len(data)), &gofastcore.Options{Images: gofastcore.ImagesData, Workers: 1}); err != nil {
		t.Fatal(err)
	}
	// The last looks are those of the writing of the picture.
	for _, left := range []int64{3, 10} {
		ctx := &countedContext{Context: context.Background(), after: ctx.n.Load() - left}
		doc, err := gofastooxml.Extract(ctx, bytes.NewReader(data), int64(len(data)), &gofastcore.Options{Images: gofastcore.ImagesData, Workers: 1})
		if !errors.Is(err, context.Canceled) {
			t.Errorf("ended %d looks before the end: %v, document %v", left, err, doc != nil)
		}
	}
}

// countedContext ends after a number of looks at it (Err).
type countedContext struct {
	context.Context
	n     atomic.Int64
	after int64
}

func (c *countedContext) Err() error {
	if c.n.Add(1) > c.after {
		return context.Canceled
	}
	return nil
}
