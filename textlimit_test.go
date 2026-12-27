// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastooxml_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"
	"unsafe"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/limittest"
	"github.com/go-fast-docs/go-fast-ooxml"
	"github.com/go-fast-docs/go-fast-ooxml/internal/ooxmltest"
)

// documentText returns the bytes of text a document holds, in its blocks
// and the cells of its tables, each counted as often as it occurs, with
// the documents embedded in it.
func documentText(doc *gofastcore.Document) (n int) {
	doc.Walk(func(d *gofastcore.Document, _ int) bool {
		for _, b := range d.AllBlocks() {
			n += len(b.Text)
			if b.Table != nil {
				for _, row := range b.Table.Rows {
					for _, cell := range row {
						n += len(cell)
					}
				}
			}
		}
		return true
	})
	return n
}

// documentCost returns what a document takes from the text budget by
// core's rule: its text and the text of its tables' cells, link targets,
// gofastcore.BlockCost for every block and, for a table, gofastcore.RowCost
// for every row, gofastcore.CellCost for every cell and
// gofastcore.DetailCost and its strings for every cell's detail
// (limittest.TableCost), with the documents embedded in it.
func documentCost(doc *gofastcore.Document) (n int) {
	doc.Walk(func(d *gofastcore.Document, _ int) bool {
		for _, b := range d.AllBlocks() {
			n += gofastcore.BlockCost + len(b.Text) + len(b.Attrs["href"])
			if b.Image != nil {
				n += len(b.Image.Href)
			}
			for _, sp := range b.Spans {
				n += len(sp.Href)
			}
			if b.Table != nil {
				n += int(limittest.TableCost(b.Table)) - gofastcore.BlockCost
			}
		}
		return true
	})
	return n
}

// cutForText reports whether a part of the document says it was cut off
// at the limit on text.
func cutForText(doc *gofastcore.Document) bool {
	for _, p := range doc.Parts {
		for _, w := range p.Warnings {
			if w.Code == gofastcore.WarnLimitExceeded && strings.Contains(w.Message, "limit on text") {
				return true
			}
		}
	}
	return false
}

// A document holds no more text than Limits.MaxTextBytes, whatever the
// format and wherever the text is, and says where it was cut off. Below
// the limit nothing changes. The result is the same for any number of
// workers.
func TestTextLimit(t *testing.T) {
	sentence := strings.Repeat("The quarterly figures were revised. ", 5) // 180 bytes
	var body, cells strings.Builder
	for i := range 400 {
		body.WriteString(ooxmltest.Para(fmt.Sprintf("%d. %s", i, sentence)))
	}
	body.WriteString(`<w:tbl>`)
	for i := range 200 {
		body.WriteString(`<w:tr><w:tc>` + ooxmltest.Para(fmt.Sprintf("%d", i)) + `</w:tc><w:tc>` + ooxmltest.Para(sentence) + `</w:tc></w:tr>`)
	}
	body.WriteString(`</w:tbl>`)
	for r := 1; r <= 400; r++ {
		cells.WriteString(xlRow(r, xlStr(fmt.Sprintf("A%d", r), sentence), xlNum(fmt.Sprintf("B%d", r), "42")))
	}
	slides := make([]ooxmltest.Slide, 60)
	for i := range slides {
		slides[i].Shapes = ooxmltest.Shape(2, ph("title", -1), "", ooxmltest.TextBody(dpara("", plain(fmt.Sprintf("Slide %d", i+1))))) +
			box(3, 10, 100, 600, 300, "", dpara("", plain(sentence)), dpara("", plain(sentence)), dpara("", plain(sentence))) +
			tableFrame(4, 10, 420, 600, 60, "", trow(tc(sentence), tc(sentence)))
		slides[i].Notes = noteShapes(dpara("", plain(sentence)))
	}
	for name, data := range map[string][]byte{
		"Word":       ooxmltest.Docx(body.String()).Bytes(),
		"Excel":      ooxmltest.Xlsx(ooxmltest.Sheet{Name: "A", Data: cells.String()}, ooxmltest.Sheet{Name: "B", Data: cells.String()}, ooxmltest.Sheet{Name: "C", Data: cells.String()}).Bytes(),
		"PowerPoint": deck(slides...).Bytes(),
	} {
		whole, err := extract(t, data, &gofastcore.Options{Workers: 1})
		if err != nil {
			t.Fatal(err)
		}
		all := documentCost(whole)
		if cutForText(whole) || all < 50_000 {
			t.Fatalf("%s: %d bytes of text with the default limit, cut %v", name, all, cutForText(whole))
		}
		for _, limit := range []int{1, 500, 10_000, all / 2, all - 1, all, -1} {
			var first string
			for _, workers := range []int{1, 2, 8} {
				doc, err := extract(t, data, &gofastcore.Options{Workers: workers, Limits: gofastcore.Limits{MaxTextBytes: int64(limit)}})
				if err != nil {
					t.Fatalf("%s, limit %d: %v", name, limit, err)
				}
				ooxmltest.CheckDocument(t, doc)
				got := documentCost(doc)
				switch {
				case limit < 0 || limit >= all:
					if got != all || cutForText(doc) {
						t.Errorf("%s, limit %d: %d bytes of %d, cut %v", name, limit, got, all, cutForText(doc))
					}
				case got > limit || !cutForText(doc):
					t.Errorf("%s, limit %d: %d bytes taken, cut %v", name, limit, got, cutForText(doc))
				case limit >= 10_000 && got < limit/2:
					t.Errorf("%s, limit %d: only %d bytes taken", name, limit, got)
				}
				if json := asJSON(t, doc); first == "" {
					first = json
				} else if json != first {
					t.Errorf("%s, limit %d: the document differs with %d workers", name, limit, workers)
				}
			}
		}
	}
}

// One paragraph can be the whole of a document. It is not read to its
// end before it is counted.
func TestTextLimitWithinOneParagraph(t *testing.T) {
	var runs strings.Builder
	for range 4000 {
		runs.WriteString(run(text(strings.Repeat("word ", 100))))
	}
	data := ooxmltest.Docx(para(runs.String()) + ooxmltest.Para("after")).Bytes()
	doc, err := extract(t, data, &gofastcore.Options{Limits: gofastcore.Limits{MaxTextBytes: 100_000}})
	if err != nil {
		t.Fatal(err)
	}
	ooxmltest.CheckDocument(t, doc)
	if got := documentCost(doc); got > 100_000 || !cutForText(doc) {
		t.Errorf("%d bytes of text, cut %v", got, cutForText(doc))
	}
}

// What a layout and a master put on every slide is stored once and
// written with every slide. It counts each time.
func TestTextLimitCountsWhatEverySlideRepeats(t *testing.T) {
	long := strings.Repeat("Confidential: not for distribution outside the company. ", 200) // 11 KB
	slides := make([]ooxmltest.Slide, 300)
	for i := range slides {
		slides[i].Shapes = ooxmltest.Shape(2, ph("title", -1), "", ooxmltest.TextBody(dpara("", plain(fmt.Sprintf("Slide %d", i+1)))))
	}
	pkg := deck(slides...)
	pkg.Master("", testMaster()+box(40, 10, 500, 700, 30, "", dpara("", plain(long))), "", testTxStyles)
	data := pkg.Bytes()
	whole, err := extract(t, data, nil)
	if err != nil {
		t.Fatal(err)
	}
	if all := documentText(whole); all < 3_000_000 {
		t.Fatalf("the file of %d bytes holds %d bytes of text", len(data), all)
	}
	var first string
	for _, workers := range []int{1, 8} {
		doc, err := extract(t, data, &gofastcore.Options{Workers: workers, Limits: gofastcore.Limits{MaxTextBytes: 1 << 20}})
		if err != nil {
			t.Fatal(err)
		}
		ooxmltest.CheckDocument(t, doc)
		if got := documentCost(doc); got > 1<<20 || got < 1<<19 || !cutForText(doc) {
			t.Errorf("%d workers: %d bytes of text, cut %v", workers, got, cutForText(doc))
		}
		if json := asJSON(t, doc); first == "" {
			first = json
		} else if json != first {
			t.Errorf("the document differs with %d workers", workers)
		}
	}
}

// The limit is on a document and the documents embedded in it together:
// each embedded file has what the document has left, and what it uses is
// gone for the next. Twenty workbooks that each expand to 200 KB cannot
// together take more than the document may.
func TestTextLimitIsSharedWithEmbeddedFiles(t *testing.T) {
	var rows strings.Builder
	for r := 1; r <= 200; r++ {
		rows.WriteString(xlRow(r, fmt.Sprintf(`<c r="A%d" t="s"><v>0</v></c>`, r)))
	}
	inner := ooxmltest.Xlsx(ooxmltest.Sheet{Name: "A", Data: rows.String()}).WithSharedStrings(strings.Repeat("x", 1000)).Bytes()
	pkg := ooxmltest.Docx(ooxmltest.Para(strings.Repeat("The report. ", 100)))
	const files = 20
	for i := range files {
		name := fmt.Sprintf("embeddings/book%d.xlsx", i)
		pkg.Rel("word/document.xml", ooxmltest.RelPackage, name)
		// The same workbook under another name: each is a file of its own.
		pkg.AddBytes("word/"+name, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", append(bytes.Clone(inner), make([]byte, i)...)[:len(inner)])
	}
	data := pkg.Bytes()
	child := func(ctx context.Context, name, mime string, r io.ReaderAt, size int64, o *gofastcore.Options) (*gofastcore.Document, error) {
		return gofastooxml.Extract(ctx, r, size, o)
	}
	whole, err := extract(t, data, &gofastcore.Options{Child: child})
	if err != nil {
		t.Fatal(err)
	}
	if all := documentText(whole); all != 1199+files*200_000 { // the paragraph, trimmed, and twenty workbooks
		t.Fatalf("with the default limit: %d bytes of text", all)
	}
	const limit = 1_000_000
	for _, workers := range []int{1, 8} {
		doc, err := extract(t, data, &gofastcore.Options{Child: child, Workers: workers, Limits: gofastcore.Limits{MaxTextBytes: limit}})
		if err != nil {
			t.Fatal(err)
		}
		ooxmltest.CheckDocument(t, doc)
		if got := documentCost(doc); got > limit || got < limit*9/10 {
			t.Errorf("%d workers: %d bytes taken by the document and its embedded files, limit %d", workers, got, limit)
		}
		// The first four are whole, the fifth is cut off where the text
		// ran out, and the rest are listed or empty, each saying why.
		for i, c := range doc.Children {
			got := documentText(c)
			switch {
			case i < 4 && (got != 200_000 || cutForText(c)):
				t.Errorf("embedded file %d: %d bytes, cut %v", i+1, got, cutForText(c))
			case i == 4 && (got == 0 || got >= 200_000 || !cutForText(c)):
				t.Errorf("embedded file 5: %d bytes, cut %v", got, cutForText(c))
			case i > 4 && got != 0:
				t.Errorf("embedded file %d: %d bytes after the text ran out", i+1, got)
			}
		}
		if len(doc.Children) != files {
			t.Errorf("%d embedded files listed", len(doc.Children))
		}
	}
	// A file handle counts afresh for each reading.
	f, err := gofastooxml.OpenBytes(data, &gofastcore.Options{Child: child, Limits: gofastcore.Limits{MaxTextBytes: limit}})
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	for reading := 1; reading <= 2; reading++ {
		doc, err := f.Document(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		if got := documentCost(doc); got > limit || got < limit*9/10 {
			t.Errorf("reading %d: %d bytes taken", reading, got)
		}
	}
}

// A document cut off by a limit may have files embedded in it, and a
// caller that extracts those. They are listed with the reason, and the
// child extractor is not called with nothing to read. (It was, and this
// library's own Extract, called so, did not survive it.)
func TestEmbeddedFilesOfADocumentCutOffByALimit(t *testing.T) {
	inner := ooxmltest.Xlsx(ooxmltest.Sheet{Name: "Inner", Data: xlRow(1, xlStr("A1", "inside"))}).Bytes()
	long := strings.Repeat("text ", 100)
	slide := ooxmltest.Slide{Shapes: box(2, 10, 10, 600, 300, "", dpara("", plain(long)), dpara("", plain("more")))}
	for name, c := range map[string]struct {
		pkg  *ooxmltest.Package
		from string
	}{
		"Word":       {ooxmltest.Docx(ooxmltest.Para(long) + ooxmltest.Para("more")), "word/document.xml"},
		"Excel":      {ooxmltest.Xlsx(ooxmltest.Sheet{Name: "S", Data: xlRow(1, xlStr("A1", long)) + xlRow(2, xlStr("A2", "more"))}), "xl/worksheets/sheet1.xml"},
		"PowerPoint": {deck(slide), "ppt/slides/slide1.xml"},
	} {
		dir, _, _ := strings.Cut(c.from, "/")
		c.pkg.Rel(c.from, ooxmltest.RelPackage, "/"+dir+"/embeddings/book.xlsx")
		c.pkg.AddBytes(dir+"/embeddings/book.xlsx", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", inner)
		data := c.pkg.Bytes()
		called := 0
		child := func(ctx context.Context, name, mime string, r io.ReaderAt, size int64, o *gofastcore.Options) (*gofastcore.Document, error) {
			called++
			if r == nil {
				t.Errorf("%s: the child extractor was called with nothing to read", name)
				return nil, fmt.Errorf("nothing to read")
			}
			return gofastooxml.Extract(ctx, r, size, o)
		}
		whole, err := extract(t, data, &gofastcore.Options{Child: child})
		if err != nil || len(whole.Children) != 1 || !strings.Contains(whole.Children[0].Text(), "inside") || called != 1 {
			t.Fatalf("%s, within the limits: %v, %d children, %d calls", name, err, len(whole.Children), called)
		}
		for _, limits := range []gofastcore.Limits{{MaxTextBytes: 50}, {MaxTextBytes: 400}, {MaxDecodedBytes: 2500}} {
			called = 0
			doc, err := extract(t, data, &gofastcore.Options{Child: child, Limits: limits})
			if err != nil {
				// The limit may stop the file before there is a document.
				if !errors.Is(err, gofastcore.ErrLimitExceeded) {
					t.Errorf("%s, %+v: %v", name, limits, err)
				}
				continue
			}
			ooxmltest.CheckDocument(t, doc)
			for _, c := range doc.Children {
				listed := len(c.Parts) == 0 && len(c.Warnings) == 1 && c.Warnings[0].Code == gofastcore.WarnChildNotExtracted && strings.Contains(c.Warnings[0].Message, "limit")
				if !listed && called == 0 {
					t.Errorf("%s, %+v: the embedded file has %d parts and warnings %v", name, limits, len(c.Parts), c.Warnings)
				}
			}
			// (A decompression limit this small may stop the part before
			// it is known what it embeds.)
			if n := len(doc.Children); n > 1 || n == 0 && limits.MaxTextBytes != 0 {
				t.Errorf("%s, %+v: %d embedded files listed", name, limits, n)
			}
			// Read a part at a time and then asked for, the embedded
			// files have what the parts left, as in the document read
			// whole: here nothing.
			f, err := gofastooxml.OpenBytes(data, &gofastcore.Options{Child: child, Limits: limits})
			if err != nil {
				t.Fatal(err)
			}
			for _, err := range f.Parts(context.Background()) {
				if err != nil {
					t.Fatal(err)
				}
			}
			children, err := f.Children(context.Background())
			got, _ := json.Marshal(children)
			want, _ := json.Marshal(doc.Children)
			if err != nil || string(got) != string(want) {
				t.Errorf("%s, %+v: after the parts, children %s, want %s (%v)", name, limits, got, want, err)
			}
		}
	}
	// And asked directly.
	if doc, err := gofastooxml.Extract(context.Background(), nil, 100, nil); doc != nil || !errors.Is(err, gofastcore.ErrMalformed) {
		t.Errorf("nothing to read: %v", err)
	}
}

// A file embedded in a slide before the one that meets the limit on text
// is listed, not read: the parts left nothing for it. The same holds
// when the slides are read a part at a time and the embedded files asked
// for after them.
func TestEmbeddedFilesAfterTheTextIsSpent(t *testing.T) {
	inner := ooxmltest.Xlsx(ooxmltest.Sheet{Name: "Inner", Data: xlRow(1, xlStr("A1", "inside"))}).Bytes()
	long := strings.Repeat("text ", 200)
	pkg := deck(ooxmltest.Slide{Shapes: box(2, 10, 10, 600, 300, "", dpara("", plain("first")))},
		ooxmltest.Slide{Shapes: box(2, 10, 10, 600, 300, "", dpara("", plain(long)))})
	pkg.Rel("ppt/slides/slide1.xml", ooxmltest.RelPackage, "../embeddings/book.xlsx")
	pkg.AddBytes("ppt/embeddings/book.xlsx", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", inner)
	child := func(ctx context.Context, name, mime string, r io.ReaderAt, size int64, o *gofastcore.Options) (*gofastcore.Document, error) {
		return gofastooxml.Extract(ctx, r, size, o)
	}
	opts := &gofastcore.Options{Child: child, Limits: gofastcore.Limits{MaxTextBytes: 600}, Workers: 1}
	doc, err := extract(t, pkg.Bytes(), opts)
	if err != nil || len(doc.Children) != 1 || doc.Children[0].Source.Format != "" {
		t.Fatalf("read whole: %v, children %+v", err, doc.Children)
	}
	f, err := gofastooxml.OpenBytes(pkg.Bytes(), opts)
	if err != nil {
		t.Fatal(err)
	}
	for _, err := range f.Parts(context.Background()) {
		if err != nil {
			t.Fatal(err)
		}
	}
	children, err := f.Children(context.Background())
	got, _ := json.Marshal(children)
	want, _ := json.Marshal(doc.Children)
	if err != nil || string(got) != string(want) {
		t.Errorf("after the parts, children %s, want %s (%v)", got, want, err)
	}
}

// The limit on decompressed bytes is a document's and its embedded
// files' together. Each of twenty workbooks here decompresses to half a
// megabyte and is well inside a limit of three; together they are not,
// and the ones the limit has no room for are not read.
func TestDecompressionLimitIsSharedWithEmbeddedFiles(t *testing.T) {
	var rows strings.Builder
	for r := 1; r <= 2500; r++ {
		rows.WriteString(xlRow(r, xlStr(fmt.Sprintf("A%d", r), strings.Repeat("a", 150))))
	}
	inner := ooxmltest.Xlsx(ooxmltest.Sheet{Name: "A", Data: rows.String()}).Bytes()
	pkg := ooxmltest.Docx(ooxmltest.Para("Twenty attachments."))
	const files = 20
	for i := range files {
		name := fmt.Sprintf("embeddings/book%d.xlsx", i)
		pkg.Rel("word/document.xml", ooxmltest.RelPackage, name)
		pkg.AddBytes("word/"+name, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", inner)
	}
	data := pkg.Bytes()
	read := func(doc *gofastcore.Document) (n int) {
		for _, c := range doc.Children {
			switch {
			case strings.Contains(c.Text(), "aaaa") && len(c.Warnings) == 0 && !c.Parts[0].Has(gofastcore.WarnLimitExceeded):
				n++
			case len(c.Warnings) == 0 && !c.Parts[0].Has(gofastcore.WarnLimitExceeded) && !c.Parts[0].Has(gofastcore.WarnPartFailed):
				t.Errorf("an embedded file neither read whole nor saying why not: %v, %v", c.Warnings, c.Parts[0].Warnings)
			}
		}
		return n
	}
	whole, err := extract(t, data, &gofastcore.Options{Child: childExtractor})
	if err != nil || len(whole.Children) != files || read(whole) != files {
		t.Fatalf("with the default limit: %v, %d of %d read", err, read(whole), files)
	}
	var first string
	for _, workers := range []int{1, 8} {
		doc, err := extract(t, data, &gofastcore.Options{Child: childExtractor, Workers: workers, Limits: gofastcore.Limits{MaxDecodedBytes: 3 << 20}})
		if err != nil {
			t.Fatal(err)
		}
		ooxmltest.CheckDocument(t, doc)
		if n := read(doc); len(doc.Children) != files || n < 2 || n > 7 {
			t.Errorf("%d workers: %d of %d embedded files read within 3 MB, each decompressing to about half a megabyte", workers, n, len(doc.Children))
		}
		if json := asJSON(t, doc); first == "" {
			first = json
		} else if json != first {
			t.Errorf("the document differs with %d workers", workers)
		}
	}
}

// documentLinks returns the bytes of the link targets a document holds,
// each counted as often as it is written.
func documentLinks(doc *gofastcore.Document) (n int) {
	for _, b := range doc.AllBlocks() {
		n += len(b.Attrs["href"])
		if b.Image != nil {
			n += len(b.Image.Href)
		}
		for _, sp := range b.Spans {
			n += len(sp.Href)
		}
	}
	return n
}

// The address of a link is stored once, with the relationships of a
// part, and written with every link to it: a file of a few kilobytes
// with thousands of links to one long address would otherwise write
// megabytes the limit on text never saw. Link targets count as text
// does: on the links of a text, also where every slide repeats a link of
// its master, on pictures that are linked and not in the file, and on
// where a picture links to (Image.Href). The result is the same for any
// number of workers.
func TestTextLimitCountsLinkTargets(t *testing.T) {
	address := "https://example.com/" + strings.Repeat("a", 2000)
	const links = 2000
	wordBody := func(pkg *ooxmltest.Package, body string) *ooxmltest.Package {
		return pkg.Add("word/document.xml", ooxmltest.CTDocument, `<w:document`+ooxmltest.WordNS+`><w:body>`+body+`</w:body></w:document>`)
	}
	relID := func(pkg *ooxmltest.Package, source, typ, id string) {
		for pkg.ExternalRel(source, typ, address) != id {
		}
	}

	// Word: a hundred paragraphs of twenty links.
	docx := ooxmltest.Docx("")
	link := docx.ExternalRel("word/document.xml", ooxmltest.RelHyperlink, address)
	var body strings.Builder
	for range links / 20 {
		var p strings.Builder
		for range 20 {
			p.WriteString(`<w:hyperlink r:id="` + link + `">` + run(text("here")) + `</w:hyperlink>` + run(text(" or ")))
		}
		body.WriteString(para(p.String()))
	}
	wordBody(docx, body.String())

	// Word: pictures that are somewhere else.
	linkedPictures := ooxmltest.Docx("")
	at := linkedPictures.ExternalRel("word/document.xml", ooxmltest.RelImage, address)
	body.Reset()
	for range links {
		body.WriteString(para(run(`<w:pict><v:shape alt="A picture"><v:imagedata r:id="` + at + `"/></v:shape></w:pict>`)))
	}
	wordBody(linkedPictures, body.String())

	// Word: pictures in links.
	pictureLinks := ooxmltest.Docx("")
	png := pngBytes(t, 2, 2)
	pictureLinks.AddBytes("word/media/image1.png", "image/png", png)
	image := pictureLinks.Rel("word/document.xml", ooxmltest.RelImage, "media/image1.png")
	link = pictureLinks.ExternalRel("word/document.xml", ooxmltest.RelHyperlink, address)
	body.Reset()
	for range links {
		body.WriteString(para(`<w:hyperlink r:id="` + link + `">` + run(`<w:pict><v:shape><v:imagedata r:id="`+image+`"/></v:shape></w:pict>`) + `</w:hyperlink>`))
	}
	wordBody(pictureLinks, body.String())

	// PowerPoint: a hundred slides of twenty links.
	linked := func(n int) string {
		runs := make([]string, 0, 2*n)
		for range n {
			runs = append(runs, drun("", `<a:hlinkClick r:id="rId7"/>`, "here"), plain(" or "))
		}
		return dpara("", runs...)
	}
	slides := make([]ooxmltest.Slide, links/20)
	for i := range slides {
		slides[i].Shapes = box(2, 10, 10, 600, 300, "", linked(20))
	}
	pptx := deck(slides...)
	for i := range slides {
		relID(pptx, fmt.Sprintf("ppt/slides/slide%d.xml", i+1), ooxmltest.RelHyperlink, "rId7")
	}

	// PowerPoint: twenty links on the master, shown by every slide.
	for i := range slides {
		slides[i].Shapes = ooxmltest.Shape(2, ph("title", -1), "", ooxmltest.TextBody(dpara("", plain(fmt.Sprintf("Slide %d", i+1)))))
	}
	repeated := deck(slides...)
	repeated.Master("", testMaster()+box(40, 10, 500, 700, 30, "", linked(20)), "", testTxStyles)
	relID(repeated, "ppt/slideMasters/slideMaster1.xml", ooxmltest.RelHyperlink, "rId7")

	// PowerPoint: pictures that are somewhere else.
	for i := range slides {
		var shapes strings.Builder
		for n := range 20 {
			shapes.WriteString(picture(10+n, "rId7", "A picture", 10, float64(10+20*n), 100, 15, ""))
		}
		slides[i].Shapes = shapes.String()
	}
	slidePictures := deck(slides...)
	for i := range slides {
		relID(slidePictures, fmt.Sprintf("ppt/slides/slide%d.xml", i+1), ooxmltest.RelImage, "rId7")
	}

	// PowerPoint: twenty pictures with a link on the master, shown by
	// every slide.
	var shapes strings.Builder
	for n := range 20 {
		shapes.WriteString(strings.Replace(picture(60+n, "rId8", "", 10, float64(10+20*n), 100, 15, ""), `"/><p:cNvPicPr/>`, `"><a:hlinkClick r:id="rId7"/></p:cNvPr><p:cNvPicPr/>`, 1))
	}
	masterPictures := deck(slides...)
	masterPictures.Master("", testMaster()+shapes.String(), "", testTxStyles)
	relID(masterPictures, "ppt/slideMasters/slideMaster1.xml", ooxmltest.RelHyperlink, "rId7")
	masterPictures.RelID("ppt/slideMasters/slideMaster1.xml", "rId8", ooxmltest.RelImage, "../media/image1.png")
	masterPictures.AddBytes("ppt/media/image1.png", "image/png", png)

	// Excel: pictures that are somewhere else.
	var drawing strings.Builder
	drawing.WriteString(drawingHeader)
	for n := range links {
		fmt.Fprintf(&drawing, `<xdr:twoCellAnchor><xdr:from><xdr:col>0</xdr:col><xdr:colOff>0</xdr:colOff><xdr:row>%d</xdr:row><xdr:rowOff>0</xdr:rowOff></xdr:from>`+
			`<xdr:to><xdr:col>1</xdr:col><xdr:colOff>0</xdr:colOff><xdr:row>%d</xdr:row><xdr:rowOff>0</xdr:rowOff></xdr:to>`+
			`<xdr:pic><xdr:nvPicPr><xdr:cNvPr id="%d" name="Picture" descr="A picture"/><xdr:cNvPicPr/></xdr:nvPicPr><xdr:blipFill><a:blip r:link="rId1"/></xdr:blipFill><xdr:spPr/></xdr:pic>`+
			`<xdr:clientData/></xdr:twoCellAnchor>`, n, n+1, n+2)
	}
	drawing.WriteString(`</xdr:wsDr>`)
	xlsx := ooxmltest.Xlsx(ooxmltest.Sheet{Name: "S", Data: xlRow(1, xlStr("A1", "cell")), Extra: `<drawing r:id="rId1"/>`})
	xlsx.Rel(firstSheet, relBase+"drawing", "../drawings/drawing1.xml")
	xlsx.Add("xl/drawings/drawing1.xml", ctDrawing, drawing.String())
	relID(xlsx, "xl/drawings/drawing1.xml", ooxmltest.RelImage, "rId1")

	// Excel: pictures with a link.
	withLinks := strings.ReplaceAll(strings.ReplaceAll(drawing.String(), `r:link="rId1"`, `r:embed="rId1"`), `descr="A picture"/>`, `descr="A picture"><a:hlinkClick r:id="rId2"/></xdr:cNvPr>`)
	xlsxLinks := ooxmltest.Xlsx(ooxmltest.Sheet{Name: "S", Data: xlRow(1, xlStr("A1", "cell")), Extra: `<drawing r:id="rId1"/>`})
	xlsxLinks.Rel(firstSheet, relBase+"drawing", "../drawings/drawing1.xml")
	xlsxLinks.Add("xl/drawings/drawing1.xml", ctDrawing, withLinks)
	xlsxLinks.Rel("xl/drawings/drawing1.xml", relBase+"image", "../media/image1.png")
	relID(xlsxLinks, "xl/drawings/drawing1.xml", ooxmltest.RelHyperlink, "rId2")
	xlsxLinks.AddBytes("xl/media/image1.png", "image/png", png)

	const limit = 1 << 20
	for _, c := range []struct {
		name  string
		data  []byte
		spans bool // the links are in spans, which are asked for (a picture's link is given without)
	}{
		{"Word", docx.Bytes(), true},
		{"Word, linked pictures", linkedPictures.Bytes(), false},
		{"Word, pictures in links", pictureLinks.Bytes(), false},
		{"PowerPoint", pptx.Bytes(), true},
		{"PowerPoint, on the master", repeated.Bytes(), true},
		{"PowerPoint, linked pictures", slidePictures.Bytes(), false},
		{"PowerPoint, pictures with a link on the master", masterPictures.Bytes(), false},
		{"Excel, linked pictures", xlsx.Bytes(), false},
		{"Excel, pictures with a link", xlsxLinks.Bytes(), false},
	} {
		whole, err := extract(t, c.data, &gofastcore.Options{Spans: c.spans})
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if all := documentLinks(whole); all != links*len(address) {
			t.Fatalf("%s: %d bytes of link targets, of %d", c.name, all, links*len(address))
		}
		if c.spans {
			// Without spans there are no links in the document, and
			// nothing of them is counted.
			if doc, err := extract(t, c.data, &gofastcore.Options{Limits: gofastcore.Limits{MaxTextBytes: limit}}); err != nil || cutForText(doc) || documentLinks(doc) != 0 {
				t.Errorf("%s, without spans: cut %v, %d bytes of link targets, %v", c.name, cutForText(doc), documentLinks(doc), err)
			}
		}
		var first string
		for _, workers := range []int{1, 8} {
			doc, err := extract(t, c.data, &gofastcore.Options{Spans: c.spans, Workers: workers, Limits: gofastcore.Limits{MaxTextBytes: limit}})
			if err != nil {
				t.Fatalf("%s: %v", c.name, err)
			}
			ooxmltest.CheckDocument(t, doc)
			if got := documentCost(doc); got > limit || got < limit/2 || !cutForText(doc) {
				t.Errorf("%s, %d workers: %d bytes of text and link targets, cut %v", c.name, workers, got, cutForText(doc))
			}
			if json := asJSON(t, doc); first == "" {
				first = json
			} else if json != first {
				t.Errorf("%s: the document differs with %d workers", c.name, workers)
			}
		}
	}
}

// An address is kept whole up to 8 KiB, which is longer than addresses
// are, and every link to it holds the same string: what a thousand links
// cost in memory is a thousand spans, not a thousand addresses.
func TestLongLinkTargets(t *testing.T) {
	long := "https://example.com/redirect?to=" + strings.Repeat("é", 1500) + "&token=" + strings.Repeat("0123456789abcdef", 60) // 3 999 bytes
	endless := "https://example.com/" + strings.Repeat("b", 20_000)
	pkg := ooxmltest.Docx("")
	first := pkg.ExternalRel("word/document.xml", ooxmltest.RelHyperlink, long)
	second := pkg.ExternalRel("word/document.xml", ooxmltest.RelHyperlink, endless)
	hyperlink := func(id, words string) string {
		return `<w:hyperlink r:id="` + id + `">` + run(text(words)) + `</w:hyperlink>`
	}
	pkg.Add("word/document.xml", ooxmltest.CTDocument, `<w:document`+ooxmltest.WordNS+`><w:body>`+
		para(run(text("See "))+hyperlink(first, "this")+run(text(" and "))+hyperlink(first, "this again")+run(text(" and "))+hyperlink(second, "that")+run(text(".")))+
		para(run(text("Or "))+run(`<w:fldChar w:fldCharType="begin"/>`)+run(`<w:instrText xml:space="preserve"> HYPERLINK "`+ooxmltest.EscapeXML(long)+`" </w:instrText>`)+
			run(`<w:fldChar w:fldCharType="separate"/>`)+run(text("a field"))+run(`<w:fldChar w:fldCharType="end"/>`)+run(text(".")))+
		`</w:body></w:document>`)
	doc := word(t, pkg, &gofastcore.Options{Spans: true})
	var targets []string
	for _, b := range doc.AllBlocks() {
		for _, sp := range b.Spans {
			if sp.Href != "" {
				targets = append(targets, sp.Href)
			}
		}
	}
	if len(targets) != 4 {
		t.Fatalf("%d links, of 4", len(targets))
	}
	if targets[0] != long || targets[1] != long || targets[3] != long {
		t.Errorf("a long address is not kept whole: %d, %d and %d bytes of %d", len(targets[0]), len(targets[1]), len(targets[3]), len(long))
	}
	if unsafe.StringData(targets[0]) != unsafe.StringData(targets[1]) {
		t.Error("two links to one address hold two copies of it")
	}
	if got := targets[2]; len(got) != 8<<10 || !strings.HasPrefix(endless, got) {
		t.Errorf("an address of %d bytes is kept as %d bytes", len(endless), len(got))
	}
}

// A table the text limit ends in keeps the rows read whole: the row
// being read when the limit is reached is left out, the table is given
// with the rows before it, and limit.exceeded says after which row it is
// cut off, in go-fast-xml's words. A Word table's location is then its
// element as far as the last row kept. A sheet, whose rows are read
// before its tables are made, says "is cut off after its row N" of a
// table that lost rows it had read, and "has its rows up to row N" of one
// whose rows read are all there. The result is the same for any number
// of workers.
func TestTextLimitInATable(t *testing.T) {
	const rows = 400
	cell := func(r, c int) string { return fmt.Sprintf("row %04d, cell %c, %s", r, 'a'+c, strings.Repeat("x", 30)) }
	var word, slide, sheet strings.Builder
	for r := 1; r <= rows; r++ {
		word.WriteString(`<w:tr>`)
		var cells, xcells []string
		for c := range 3 {
			word.WriteString(`<w:tc>` + ooxmltest.Para(cell(r, c)) + `</w:tc>`)
			cells = append(cells, tc(cell(r, c)))
			xcells = append(xcells, xlStr(fmt.Sprintf("%c%d", 'A'+c, r), cell(r, c)))
		}
		word.WriteString(`</w:tr>`)
		slide.WriteString(trow(cells...))
		sheet.WriteString(xlRow(r, xcells...))
	}
	docx := ooxmltest.Docx(ooxmltest.Para("Before the table.") + `<w:tbl>` + word.String() + `</w:tbl>` + ooxmltest.Para("After the table."))
	pptx := deck(ooxmltest.Slide{Shapes: box(2, 10, 10, 600, 40, "", dpara("", plain("Before the table."))) +
		tableFrame(3, 10, 60, 600, 300, "", slide.String()) + box(4, 10, 400, 600, 40, "", dpara("", plain("After the table.")))})
	xlsx := ooxmltest.Xlsx(ooxmltest.Sheet{Name: "S", Data: sheet.String()})
	const reached = "the limit on text (Limits.MaxTextBytes) was reached; "
	cutOff := func(n int) string { return fmt.Sprintf("the table is cut off after its row %d; ", n) }
	stopped := func(n int) string {
		return fmt.Sprintf("reading stopped inside a table, which has its rows up to row %d; rows after it, if the file has any, are not read; ", n)
	}
	// A row of the sheet takes RowCost, its three cells and their text;
	// the table's block BlockCost more.
	rowCost := gofastcore.RowCost + 3*(gofastcore.CellCost+len(cell(1, 0)))
	for _, c := range []struct {
		name   string
		data   []byte
		tail   string
		limits []int
		// want is the sentence about the table for n rows kept; nil
		// where the test works n out from the limit (the sheet).
		want []func(int) string
		kept []int
	}{
		{name: "Word", data: docx.Bytes(), tail: "the document is cut off there", limits: []int{3000, 8000, 20000, 40000}},
		{name: "PowerPoint", data: pptx.Bytes(), tail: "the slide is cut off there", limits: []int{3000, 8000, 20000, 40000}},
		// The rows read fill the limit to within the block's cost: the
		// table loses the last of them. Then with room for the block:
		// every row read is there.
		{name: "Excel", data: xlsx.Bytes(), tail: "the sheet is cut off there",
			limits: []int{100*rowCost + 100, 100*rowCost + gofastcore.BlockCost + 10},
			want:   []func(int) string{cutOff, stopped}, kept: []int{99, 100}},
	} {
		last := 0
		for i, limit := range c.limits {
			var first string
			for _, workers := range []int{1, 8} {
				doc, err := extract(t, c.data, &gofastcore.Options{Workers: workers, Limits: gofastcore.Limits{MaxTextBytes: int64(limit)}})
				if err != nil {
					t.Fatalf("%s, limit %d: %v", c.name, limit, err)
				}
				ooxmltest.CheckDocument(t, doc)
				if json := asJSON(t, doc); first == "" {
					first = json
				} else if json != first {
					t.Errorf("%s, limit %d: the document differs with %d workers", c.name, limit, workers)
				}
				if workers != 1 {
					continue
				}
				part := doc.Parts[0]
				var table *gofastcore.Block
				for k := range part.Blocks {
					switch b := &part.Blocks[k]; {
					case b.Table != nil:
						table = b
					case b.Text == "After the table.":
						t.Errorf("%s, limit %d: the paragraph after the table is read", c.name, limit)
					}
				}
				if table == nil {
					t.Errorf("%s, limit %d: no table: the rows read before the limit are dropped", c.name, limit)
					continue
				}
				n := len(table.Table.Rows)
				if n == 0 || n >= rows || n < last {
					t.Errorf("%s, limit %d: %d rows of %d (%d with a lower limit)", c.name, limit, n, rows, last)
				}
				last = n
				for r, row := range table.Table.Rows {
					if len(row) != 3 || row[0] != cell(r+1, 0) || row[1] != cell(r+1, 1) || row[2] != cell(r+1, 2) {
						t.Errorf("%s, limit %d: row %d is %q", c.name, limit, r+1, row)
						break
					}
				}
				if got := documentCost(doc); got > limit {
					t.Errorf("%s, limit %d: %d bytes taken", c.name, limit, got)
				}
				want := reached + cutOff(n) + c.tail
				if c.want != nil {
					want = reached + c.want[i](c.kept[i]) + c.tail
				}
				var got []string
				for _, w := range part.Warnings {
					if w.Code == gofastcore.WarnLimitExceeded {
						got = append(got, w.Message)
					}
				}
				if len(got) != 1 || got[0] != want {
					t.Errorf("%s, limit %d, %d rows: limit.exceeded %q, want %q", c.name, limit, n, got, want)
				}
				if c.name == "Word" {
					// Its bytes: the table's element as far as the last
					// row kept.
					xml, err := docx.Part("word/document.xml")
					if err != nil {
						t.Fatal(err)
					}
					l := table.Loc
					if l.Offset <= 0 || l.Offset+l.Length > int64(len(xml)) {
						t.Fatalf("Word, limit %d: table at %+v in %d bytes", limit, l, len(xml))
					}
					at := string(xml[l.Offset : l.Offset+l.Length])
					if !strings.HasPrefix(at, "<w:tbl><w:tr>") || !strings.HasSuffix(at, "</w:tr>") || strings.Count(at, "<w:tr>") != n {
						t.Errorf("Word, limit %d: the table's location holds %d rows of %d kept, from %.20q to %.20q", limit, strings.Count(at, "<w:tr>"), n, at, at[max(len(at)-20, 0):])
					}
					if rl := table.Table.RowLocs; len(rl) != n || rl[n-1].Offset+rl[n-1].Length != l.Offset+l.Length {
						t.Errorf("Word, limit %d: %d row locations for %d rows, the last not where the table's ends", limit, len(rl), n)
					}
				}
			}
		}
	}
}

// Two tables side by side on a sheet, cut at the text limit. While the
// rows are read, a row of the sheet is counted as a row of one table
// (RowCost once: which cells make tables is known only when the rows are
// read), so the reading stops once that count is past the limit, a
// little later than where the tables end: the tables are then made one
// after another within the limit, in the order of their places, the first
// with every row read, the other cut off where the limit is. Each is
// named in the warning with its last row.
func TestTextLimitInTwoTablesOfASheet(t *testing.T) {
	const text = "forty-eight bytes of text in each of the cells.."
	var sheet strings.Builder
	for r := 1; r <= 300; r++ {
		var cells []string
		for _, c := range "ABDEF" { // column C is empty: two tables
			cells = append(cells, xlStr(fmt.Sprintf("%c%d", c, r), text))
		}
		sheet.WriteString(xlRow(r, cells...))
	}
	// Room for 100 rows of both tables and the two blocks, not for the
	// 101st row: a row of the sheet is a row of each table.
	limit := 100*(2*gofastcore.RowCost+5*(gofastcore.CellCost+len(text))) + 2*gofastcore.BlockCost + 10
	doc := excel(t, ooxmltest.Xlsx(ooxmltest.Sheet{Name: "S", Data: sheet.String()}), &gofastcore.Options{Limits: gofastcore.Limits{MaxTextBytes: int64(limit)}})
	var got []string
	for _, b := range doc.Parts[0].Blocks {
		got = append(got, fmt.Sprintf("%s %s %d rows", b.Kind, b.Loc.Range, len(b.Table.Rows)))
	}
	for _, w := range doc.Parts[0].Warnings {
		got = append(got, w.Code+": "+w.Message)
	}
	want := []string{"table A1:B113 113 rows", "table D1:F90 90 rows",
		"limit.exceeded: the limit on text (Limits.MaxTextBytes) was reached; the table is cut off after its row 90; " +
			"reading stopped inside a table, which has its rows up to row 113; rows after it, if the file has any, are not read; the sheet is cut off there"}
	if cost := documentCost(doc); cost > limit {
		t.Errorf("the document takes %d bytes, more than the limit of %d", cost, limit)
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("got:\n %s\nwant:\n %s", strings.Join(got, "\n "), strings.Join(want, "\n "))
	}
}

// tablesUpToOneCut says where the tables of got are not those of whole up
// to one cut: each table the same as the table of whole at its place, the
// last one with its first rows, or fewer tables. It returns "" where they
// are.
func tablesUpToOneCut(whole, got *gofastcore.Part) string {
	if len(got.Blocks) > len(whole.Blocks) {
		return fmt.Sprintf("%d blocks, %d without the limit", len(got.Blocks), len(whole.Blocks))
	}
	for i := range got.Blocks {
		w, g := whole.Blocks[i], got.Blocks[i]
		if w.Table == nil || g.Table == nil {
			return fmt.Sprintf("block %d is no table", i)
		}
		if last := i == len(got.Blocks)-1; last && len(g.Table.Rows) < len(w.Table.Rows) {
			// The last table, cut: what it has is compared.
			w.Loc, g.Loc = gofastcore.Location{}, gofastcore.Location{}
			cut := *w.Table
			cut.Rows = cut.Rows[:len(g.Table.Rows)]
			cut.Cells = nil
			for _, c := range w.Table.Cells {
				if c.Row < len(cut.Rows) {
					cut.Cells = append(cut.Cells, c)
				}
			}
			w.Table = &cut
		}
		if a, b := fmt.Sprintf("%+v %+v", w.Loc, *w.Table), fmt.Sprintf("%+v %+v", g.Loc, *g.Table); a != b {
			return fmt.Sprintf("block %d is\n  %s\nand not\n  %s", i, b, a)
		}
	}
	return ""
}

// The tables of a sheet take the text limit in the order of their places,
// so that what is given is everything up to one cut: the tables before it
// whole, the one it falls in with its first rows, and none after it. They
// are found in another order: the declared ones first, then bands of rows
// from the last to the first, then, with Options.Cells, those of cells
// that show nothing.
func TestTablesOfASheetTakeTheLimitInOrder(t *testing.T) {
	var data strings.Builder
	for r := 1; r <= 60; r++ {
		row := func(cells ...string) { data.WriteString(xlRow(r, cells...)) }
		name := func(col string) string { return fmt.Sprintf("%s%d", col, r) }
		switch band := (r - 1) / 6; {
		case r%6 == 0: // an empty row below each band
		case band%3 == 2:
			// A formula with no result, with Options.Cells in a table of
			// its own.
			row(`<c r="` + name("B") + `"><f>1+1</f></c>`)
		case r%6 == 1 && band%3 == 1:
			// Tables side by side, of one row each.
			row(xlStr(name("A"), "left "+name("A")), xlStr(name("C"), "middle "+name("C")), xlStr(name("E"), "right "+name("E")))
		case band%3 == 1:
		default:
			row(xlStr(name("A"), "text "+name("A")), xlStr(name("B"), "more "+name("B")))
		}
	}
	pkg := ooxmltest.Xlsx(ooxmltest.Sheet{Name: "S", Data: data.String(), Extra: `<tableParts count="1"><tablePart r:id="rIdT"/></tableParts>`})
	pkg.RelID(firstSheet, "rIdT", relBase+"table", "../tables/table1.xml")
	pkg.Add("xl/tables/table1.xml", ctTable, `<table xmlns="`+ooxmltest.NSSheet+`" id="1" name="T" displayName="T" ref="A37:B41"/>`)
	for _, cells := range []bool{false, true} {
		read := func(limit int) *gofastcore.Document {
			return excel(t, pkg, &gofastcore.Options{Cells: cells, Limits: gofastcore.Limits{MaxTextBytes: int64(limit)}})
		}
		whole := read(0)
		tables := len(whole.Parts[0].Blocks)
		if want := map[bool]int{false: 4 + 3*3, true: 4 + 3*3 + 3}[cells]; tables != want {
			t.Fatalf("cells %v: %d tables, want %d", cells, tables, want)
		}
		seen := map[int]bool{}
		for limit, cost := 1, documentCost(whole); limit < cost; limit += 7 {
			doc := read(limit)
			seen[len(doc.Parts[0].Blocks)] = true
			if wrong := tablesUpToOneCut(&whole.Parts[0], &doc.Parts[0]); wrong != "" {
				t.Fatalf("cells %v, limit %d of %d: %s", cells, limit, cost, wrong)
			}
			if !cutForText(doc) {
				t.Errorf("cells %v, limit %d of %d: not said to be cut", cells, limit, cost)
			}
		}
		if len(seen) < tables {
			t.Errorf("cells %v: the limits gave %d different numbers of tables, of %d", cells, len(seen), tables)
		}
	}
}

// With Options.Cells, a row of cells takes the text limit before the
// cells that show nothing below it, and where there is no room for it,
// those of its own row are left out with it: what is given of the sheet
// is everything up to one cut. As go-fast-msbin's test of the same name.
func TestRowTakesTheLimitBeforeTheCellsBelowIt(t *testing.T) {
	var data strings.Builder
	nothing := func(ref string) string { return `<c r="` + ref + `"><f>1+1</f></c>` }
	for r := 1; r <= 4; r++ {
		cells := []string{xlStr(fmt.Sprintf("A%d", r), fmt.Sprintf("A%d %s", r, strings.Repeat("long text ", 20*r)))}
		if r == 4 {
			cells = append(cells, nothing("D4")) // beside the last row, in a table of its own
		}
		data.WriteString(xlRow(r, cells...))
	}
	for r := 6; r <= 40; r++ {
		data.WriteString(xlRow(r, nothing(fmt.Sprintf("A%d", r))))
	}
	pkg := ooxmltest.Xlsx(ooxmltest.Sheet{Name: "S", Data: data.String()})
	read := func(limit int) *gofastcore.Document {
		return excel(t, pkg, &gofastcore.Options{Cells: true, Limits: gofastcore.Limits{MaxTextBytes: int64(limit)}})
	}
	whole := read(0)
	if n := len(whole.Parts[0].Blocks); n != 3 {
		t.Fatalf("%d tables, want 3", n)
	}
	cost := int(documentCost(whole))
	for limit := 1; limit < cost; limit += 7 {
		if wrong := tablesUpToOneCut(&whole.Parts[0], &read(limit).Parts[0]); wrong != "" {
			t.Fatalf("limit %d of %d: %s", limit, cost, wrong)
		}
	}
}

// Where the reading of a sheet's rows stops at the text limit, less room
// is left than the next row takes, and nothing after it takes that room:
// no later sheet gives a table. As go-fast-msbin's test of the same name.
func TestNothingFollowsASheetTheLimitCuts(t *testing.T) {
	var rows strings.Builder
	for r := 1; r <= 4; r++ {
		rows.WriteString(xlRow(r, xlStr(fmt.Sprintf("A%d", r), strings.Repeat("long text ", 100))))
	}
	pkg := ooxmltest.Xlsx(ooxmltest.Sheet{Name: "Long", Data: rows.String()}, ooxmltest.Sheet{Name: "Short", Data: xlRow(1, xlNum("A1", "1"))})
	read := func(limit int) *gofastcore.Document {
		return excel(t, pkg, &gofastcore.Options{Limits: gofastcore.Limits{MaxTextBytes: int64(limit)}})
	}
	whole := read(0)
	first, cost := int(documentCost(&gofastcore.Document{Parts: whole.Parts[:1]})), int(documentCost(whole))
	for limit := 1; limit < cost; limit += 7 {
		doc := read(limit)
		if wrong := tablesUpToOneCut(&whole.Parts[0], &doc.Parts[0]); wrong != "" {
			t.Fatalf("limit %d of %d: %s", limit, cost, wrong)
		}
		if n := len(doc.Parts[1].Blocks); n > 0 && limit < first {
			t.Fatalf("limit %d of %d: the first sheet, which takes %d, is cut off, and the second gives %d tables", limit, cost, first, n)
		}
	}
}
