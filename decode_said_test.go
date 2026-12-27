// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastooxml_test

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"path"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/cfb/cfbtest"
	"github.com/go-fast-docs/go-fast-ooxml"
	"github.com/go-fast-docs/go-fast-ooxml/internal/ooxmltest"
)

// limitedDocs are small documents of each format that hold what a limit
// can meet: several parts, stored data, a picture, two embedded files and
// one wrapped in an OLE object.
func limitedDocs(t *testing.T) map[string][]byte {
	rows := func(n int) string {
		var b strings.Builder
		for r := 1; r <= n; r++ {
			fmt.Fprintf(&b, `<row r="%d">%s</row>`, r, ooxmltest.InlineCell(fmt.Sprintf("A%d", r), "some text in a cell"))
		}
		return b.String()
	}
	docs := map[string]*ooxmltest.Package{
		"xlsx": ooxmltest.Xlsx(ooxmltest.Sheet{Name: "One", Data: rows(40)}, ooxmltest.Sheet{Name: "Two", Data: rows(40)}, ooxmltest.Sheet{Name: "Three", Data: rows(40)}),
		"pptx": ooxmltest.Pptx(ooxmltest.Slide{Shapes: ooxmltest.TextShape(2, 10, 10, 300, 50, "The first slide")}, ooxmltest.Slide{Shapes: ooxmltest.TextShape(2, 10, 10, 300, 50, "The second slide") + picture(3, "rId90", "A picture", 10, 100, 50, 50, "")}),
		"vsdx": ooxmltest.Visio{Pages: []ooxmltest.VisioPage{{Name: "A", Shapes: ooxmltest.VisioShape(1, 1, 1, 2, 1, ooxmltest.VisioText("The first page"))},
			{Name: "B", Shapes: ooxmltest.VisioShape(1, 1, 1, 2, 1, ooxmltest.VisioText("The second page"))}}}.Package(),
		"docx": ooxmltest.Docx(ooxmltest.Para("The body of the document") + ooxmltest.Para("and its second paragraph")),
	}
	withStored(docs["xlsx"], "xl/workbook.xml")
	withStored(docs["pptx"], "ppt/presentation.xml")
	withStored(docs["vsdx"], "visio/document.xml")
	withStored(docs["docx"], "word/document.xml")
	docs["pptx"].RelID("ppt/slides/slide2.xml", "rId90", ooxmltest.RelImage, "../media/image1.png")
	docs["pptx"].AddBytes("ppt/media/image1.png", "image/png", pngBytes(t, 4, 3))
	inner := ooxmltest.Docx(ooxmltest.Para("The body of an embedded document")).Bytes()
	for name, from := range map[string]string{"xlsx": "xl/worksheets/sheet2.xml", "pptx": "ppt/slides/slide1.xml", "docx": "word/document.xml"} {
		for _, file := range []string{"a.docx", "b.docx"} {
			to := strings.SplitN(from, "/", 2)[0] + "/embeddings/" + file
			docs[name].Rel(from, ooxmltest.RelPackage, "/"+to)
			docs[name].AddBytes(to, "application/vnd.openxmlformats-officedocument.wordprocessingml.document", inner)
		}
		to := strings.SplitN(from, "/", 2)[0] + "/embeddings/object.bin"
		docs[name].Rel(from, ooxmltest.RelOLEObject, "/"+to)
		docs[name].AddBytes(to, "application/vnd.openxmlformats-officedocument.oleObject", cfbtest.Compound(map[string][]byte{"Package": inner}))
	}
	out := map[string][]byte{}
	for name, p := range docs {
		out[name] = p.Bytes()
	}
	return out
}

// streamedDoc is the document as a caller of Open puts it together.
func streamedDoc(ctx context.Context, data []byte, opts *gofastcore.Options) (*gofastcore.Document, error) {
	f, err := new(gofastooxml.Extractor).OpenBytes(data, opts)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	doc := gofastcore.New(f.Source().Format)
	doc.Source, doc.Metadata, doc.Outline = f.Source(), f.Metadata(), f.Outline()
	for part, err := range f.Parts(ctx) {
		if err != nil {
			return nil, err
		}
		doc.Parts = append(doc.Parts, part)
	}
	if doc.Children, err = f.Children(ctx); err != nil {
		return nil, err
	}
	doc.Warnings = f.Warnings()
	return doc, nil
}

// A document that a limit cut says so (limit.exceeded), whatever the
// limit cut first, read whole or a part at a time, with one worker or
// several: at every limit from one too small to open the file to one that
// cuts nothing.
func TestLimitAlwaysSaid(t *testing.T) {
	for name, data := range limitedDocs(t) {
		whole, err := extractData(t.Context(), data, &gofastcore.Options{Child: childExtractor, Images: gofastcore.ImagesMeta})
		if err != nil {
			t.Fatal(err)
		}
		want := jsonOf(t, whole)
		for _, kind := range []string{"decoded", "text"} {
			cut := 0
			for limit := int64(1); limit < 40_000; limit += 1 + limit/15 {
				opts := func(workers int) *gofastcore.Options {
					o := &gofastcore.Options{Workers: workers, Child: childExtractor, Images: gofastcore.ImagesMeta}
					if kind == "decoded" {
						o.Limits.MaxDecodedBytes = limit
					} else {
						o.Limits.MaxTextBytes = limit
					}
					return o
				}
				doc, err := extractData(t.Context(), data, opts(1))
				if err != nil {
					if !errors.Is(err, gofastcore.ErrLimitExceeded) {
						t.Errorf("%s, %s limit %d: %v", name, kind, limit, err)
					}
					continue
				}
				got := jsonOf(t, doc)
				if strings.Contains(got, gofastcore.WarnInputStreamDamaged) {
					t.Errorf("%s, %s limit %d: what the limit cut is called damaged:\n%s", name, kind, limit, got)
				}
				if got != want {
					cut++
					if !saysLimit(doc) {
						t.Errorf("%s, %s limit %d: cut, and nothing says so:\n%s", name, kind, limit, got)
					}
				}
				for _, workers := range []int{1, 4} {
					parts, err := streamedDoc(t.Context(), data, opts(workers))
					if err != nil {
						t.Fatal(err)
					}
					if s := jsonOf(t, parts); s != got {
						t.Errorf("%s, %s limit %d, %d workers: a part at a time\n%s\nwhole\n%s", name, kind, limit, workers, s, got)
					}
				}
				if t.Failed() {
					return
				}
			}
			if cut == 0 {
				t.Errorf("%s: no %s limit cut the document", name, kind)
			}
		}
	}
}

func extractData(ctx context.Context, data []byte, opts *gofastcore.Options) (*gofastcore.Document, error) {
	return new(gofastooxml.Extractor).Extract(ctx, bytes.NewReader(data), int64(len(data)), opts)
}

// saysLimit reports whether the document itself says that a limit cut it,
// or one of its parts, or the document embedded in it that it cut.
func saysLimit(doc *gofastcore.Document) bool {
	return (&gofastcore.Part{Warnings: doc.Warnings}).Has(gofastcore.WarnLimitExceeded) ||
		slices.ContainsFunc(doc.Parts, func(p gofastcore.Part) bool { return p.Has(gofastcore.WarnLimitExceeded) }) ||
		slices.ContainsFunc(doc.Children, saysLimit)
}

func jsonOf(t *testing.T, doc *gofastcore.Document) string {
	t.Helper()
	var b bytes.Buffer
	if err := doc.WriteJSON(&b, nil); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

// heldReader holds whoever reads the bytes of the first range until the
// last byte of the second has been read.
type heldReader struct {
	*bytes.Reader
	held, until [2]int64
	open        chan struct{}
	once        sync.Once
}

func (r *heldReader) ReadAt(b []byte, off int64) (int, error) {
	end := off + int64(len(b))
	if off < r.held[1] && end > r.held[0] {
		<-r.open
	}
	n, err := r.Reader.ReadAt(b, off)
	if off < r.until[1] && end >= r.until[1] {
		r.once.Do(func() { close(r.open) })
	}
	return n, err
}

// memberBytes is where the compressed bytes of a member of a zip archive
// are.
func memberBytes(t *testing.T, data []byte, name string) [2]int64 {
	t.Helper()
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range z.File {
		if m.Name == name {
			off, err := m.DataOffset()
			if err != nil {
				t.Fatal(err)
			}
			return [2]int64{off, off + int64(m.CompressedSize64)}
		}
	}
	t.Fatalf("no member %s", name)
	return [2]int64{}
}

// oddSheets is a workbook whose first sheet goes over a limit of 600,000
// decoded bytes; each of the six small ones after it has a name XML does
// not allow, which the document warns of.
func oddSheets() []byte {
	var long strings.Builder
	for r := 1; r <= 20_000; r++ {
		fmt.Fprintf(&long, `<row r="%d">%s</row>`, r, ooxmltest.InlineCell(fmt.Sprintf("A%d", r), "some text"))
	}
	sheets := []ooxmltest.Sheet{{Name: "Long", Data: long.String()}}
	for i := range 6 {
		sheets = append(sheets, ooxmltest.Sheet{Name: fmt.Sprint("S", i), Data: `<row r="1">` + ooxmltest.InlineCell("A1", "x") + `</row><a%b/>`})
	}
	return ooxmltest.Xlsx(sheets...).Bytes()
}

// What the reading that a limit made the library give up had met counts
// for nothing in the warnings. The worker that reads the long first sheet
// is held until the last of the small ones is read, so that the others
// have read at least four of them when it meets the limit.
func TestGivenUpReadingCountsNothing(t *testing.T) {
	data := oddSheets()
	limits := gofastcore.Limits{MaxDecodedBytes: 600_000}
	one, err := extractData(t.Context(), data, &gofastcore.Options{Workers: 1, Limits: limits})
	if err != nil {
		t.Fatal(err)
	}
	r := &heldReader{Reader: bytes.NewReader(data), open: make(chan struct{}),
		held: memberBytes(t, data, "xl/worksheets/sheet1.xml"), until: memberBytes(t, data, "xl/worksheets/sheet7.xml")}
	many, err := new(gofastooxml.Extractor).Extract(t.Context(), r, int64(len(data)), &gofastcore.Options{Workers: 3, Limits: limits})
	if err != nil {
		t.Fatal(err)
	}
	if a, b := jsonOf(t, one), jsonOf(t, many); a != b {
		t.Fatalf("with 3 workers\n%s\nwith 1\n%s", b, a)
	}
}

// What one reading of a File found is not said for another: a part that
// is within the limit by itself comes whole after a reading of all parts
// that was cut, and once every part has been read so, nothing says any
// more that a limit was reached.
func TestLimitOfOneReading(t *testing.T) {
	for name, data := range limitedDocs(t) {
		whole, err := extractData(t.Context(), data, &gofastcore.Options{Child: childExtractor, Images: gofastcore.ImagesMeta})
		if err != nil {
			t.Fatal(err)
		}
		// The least limit that each part is within by itself, and the
		// document is not.
		for limit := int64(1000); ; limit += 200 {
			opts := &gofastcore.Options{Workers: 4, Limits: gofastcore.Limits{MaxDecodedBytes: limit}, Child: childExtractor, Images: gofastcore.ImagesMeta}
			f, err := gofastooxml.OpenBytes(data, opts)
			if err != nil {
				continue
			}
			var parts []gofastcore.Part
			for n := 1; n <= f.NumParts(); n++ {
				p, err := f.Part(t.Context(), n)
				if err != nil {
					t.Fatal(err)
				}
				parts = append(parts, p)
			}
			if f.NumParts() != len(whole.Parts) || asJSON(t, parts) != asJSON(t, whole.Parts) {
				continue // a part is cut by itself
			}
			alone := fmt.Sprint(f.Warnings())
			cut, err := f.Document(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			if !saysLimit(cut) {
				t.Fatalf("%s, limit %d: each part is within it, and so is the document", name, limit)
			}
			again, err := f.Document(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			if a, b := jsonOf(t, cut), jsonOf(t, again); a != b {
				t.Errorf("%s, limit %d: read again\n%s\nfirst\n%s", name, limit, b, a)
			}
			for n := 1; n <= f.NumParts(); n++ {
				p, err := f.Part(t.Context(), n)
				if err != nil {
					t.Fatal(err)
				}
				if a, b := asJSON(t, whole.Parts[n-1]), asJSON(t, p); a != b {
					t.Errorf("%s, limit %d: part %d after a reading that was cut\n%s\nwhole\n%s", name, limit, n, b, a)
				}
			}
			if got := fmt.Sprint(f.Warnings()); got != alone {
				t.Errorf("%s, limit %d: every part was read whole, and the document warns\n%s\nwant\n%s", name, limit, got, alone)
			}
			break
		}
	}
}

// A loop over Parts that is left early says nothing of what had been read
// ahead by then, and Children before it, within it and after it have the
// whole limit; after a loop run to its end, twice too, they have what it
// left. It is the same for any number of workers, and what is cut is said
// to be.
func TestChildrenBeforeBetweenAfter(t *testing.T) {
	for name, data := range limitedDocs(t) {
		if name == "vsdx" || name == "docx" {
			continue // no embedded files, and one part
		}
		whole, err := extractData(t.Context(), data, &gofastcore.Options{Child: childExtractor})
		if err != nil {
			t.Fatal(err)
		}
		inner := asJSON(t, whole.Children[0].Parts)
		states := 0
		for limit := int64(1000); limit < 40_000; limit += 900 {
			var first []string
			for _, workers := range []int{1, 4} {
				f, err := gofastooxml.OpenBytes(data, &gofastcore.Options{Workers: workers, Limits: gofastcore.Limits{MaxDecodedBytes: limit}, Child: childExtractor, Images: gofastcore.ImagesMeta})
				if err != nil {
					break
				}
				var got []string
				read := map[int]gofastcore.Part{} // the latest reading of each part
				children := func() {
					out, err := f.Children(t.Context())
					if err != nil {
						t.Fatal(err)
					}
					ws := f.Warnings()
					got = append(got, asJSON(t, out)+fmt.Sprint(ws))
					if !saysLimit(&gofastcore.Document{Warnings: ws, Parts: slices.Collect(maps.Values(read))}) && slices.ContainsFunc(out, func(c *gofastcore.Document) bool { return asJSON(t, c.Parts) != inner }) {
						t.Errorf("%s, limit %d, %d workers: cut, and nothing says so:\n%s", name, limit, workers, got[len(got)-1])
					}
				}
				loop := func(stop int, body func()) {
					n := 0
					for p, err := range f.Parts(t.Context()) {
						if err != nil {
							t.Fatal(err)
						}
						got = append(got, asJSON(t, p))
						read[p.Number] = p
						body()
						if n++; n == stop {
							break
						}
					}
				}
				children()
				loop(2, func() {})
				children()
				loop(0, children)
				for range 2 {
					loop(0, func() {})
					children()
				}
				if first == nil {
					first = got
					states++
				} else if !slices.Equal(first, got) {
					t.Errorf("%s, limit %d: with %d workers\n%s\nwith 1\n%s", name, limit, workers, strings.Join(got, "\n"), strings.Join(first, "\n"))
				}
			}
			if t.Failed() {
				return
			}
		}
		if states < 10 {
			t.Errorf("%s: %d limits opened the file", name, states)
		}
	}
}

// Passes that run on one File at the same time are each cut where they
// are alone, and say it, and the others do not.
func TestLimitOfPassesAtOnce(t *testing.T) {
	for name, data := range limitedDocs(t) {
		for limit := int64(4000); limit < 40_000; limit += 4000 {
			opts := &gofastcore.Options{Workers: 2, Limits: gofastcore.Limits{MaxDecodedBytes: limit}, Child: childExtractor, Images: gofastcore.ImagesMeta}
			f, err := gofastooxml.OpenBytes(data, opts)
			if err != nil {
				continue
			}
			want, err := f.Document(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			full, err := extractData(t.Context(), data, &gofastcore.Options{Child: childExtractor, Images: gofastcore.ImagesMeta})
			if err != nil {
				t.Fatal(err)
			}
			whole := asJSON(t, full.Children)
			var alone []string
			for n := 1; n <= f.NumParts(); n++ {
				p, err := f.Part(t.Context(), n)
				if err != nil {
					t.Fatal(err)
				}
				alone = append(alone, asJSON(t, p))
			}
			// The rows of sheet n, with what went wrong.
			rows := func(n int) string {
				var parts []gofastcore.Part
				for p, err := range f.Rows(t.Context(), n, 10) {
					if err != nil {
						return err.Error()
					}
					parts = append(parts, p)
				}
				return asJSON(t, parts)
			}
			var bands []string
			for n := range f.Sheets() {
				bands = append(bands, rows(n+1))
			}
			var wg sync.WaitGroup
			for g := range 10 {
				wg.Go(func() {
					for range 5 {
						switch g % 5 {
						case 3:
							for n := range bands {
								if rows(n+1) != bands[n] {
									t.Errorf("%s, limit %d: Rows(%d) differs", name, limit, n+1)
									return
								}
							}
						case 0:
							n := 0
							for p, err := range f.Parts(t.Context()) {
								if err != nil || asJSON(t, p) != asJSON(t, want.Parts[n]) {
									t.Errorf("%s, limit %d: part %d of Parts differs (%v)", name, limit, n+1, err)
									return
								}
								n++
							}
						case 1:
							doc, err := f.Document(t.Context())
							if err != nil || asJSON(t, doc.Parts) != asJSON(t, want.Parts) || !saysLimit(doc) && asJSON(t, doc.Children) != whole {
								t.Errorf("%s, limit %d: Document differs (%v)", name, limit, err)
								return
							}
						case 2:
							if _, err := f.Children(t.Context()); err != nil {
								t.Errorf("%s, limit %d: Children: %v", name, limit, err)
								return
							}
							f.Warnings()
						default:
							for n := range alone {
								p, err := f.Part(t.Context(), n+1)
								if err != nil || asJSON(t, p) != alone[n] {
									t.Errorf("%s, limit %d: Part(%d) differs (%v)", name, limit, n+1, err)
									return
								}
							}
						}
					}
				})
			}
			wg.Wait()
			// What was said of them is gone with the next reading.
			doc, err := f.Document(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			if asJSON(t, doc.Parts) != asJSON(t, want.Parts) || !saysLimit(doc) && asJSON(t, doc.Children) != whole {
				t.Errorf("%s, limit %d: after passes at once\n%s\nbefore\n%s", name, limit, jsonOf(t, doc), jsonOf(t, want))
			}
			if t.Failed() {
				return
			}
		}
	}
}

// chain is a file with another embedded in it, that with another, and so
// on: kinds names them from the outermost. The innermost has long text. A
// "box" is a file of another library, which knows nothing of this one's
// readings; "one slide", "one sheet" and "one body" have a single part,
// the others two.
func chain(kinds ...string) []byte {
	return chainAround(ooxmltest.Docx(strings.Repeat(ooxmltest.Para("Some words of the innermost document"), 3000)).Bytes(), kinds...)
}

// chainAround is a chain around data.
func chainAround(data []byte, kinds ...string) []byte {
	for _, kind := range slices.Backward(kinds) {
		if kind == "box" {
			data = append([]byte("BOX "), data...)
			continue
		}
		p, from, main := ooxmltest.Docx(ooxmltest.Para("outer")), "word/document.xml", "word/document.xml"
		switch kind {
		case "one slide":
			p = ooxmltest.Pptx(ooxmltest.Slide{Shapes: ooxmltest.TextShape(2, 10, 10, 300, 50, "one")})
			from, main = "ppt/slides/slide1.xml", "ppt/presentation.xml"
		case "one sheet":
			p = ooxmltest.Xlsx(ooxmltest.Sheet{Name: "A"})
			from, main = "xl/worksheets/sheet1.xml", "xl/workbook.xml"
		case "pptx":
			p = ooxmltest.Pptx(ooxmltest.Slide{Shapes: ooxmltest.TextShape(2, 10, 10, 300, 50, "one")}, ooxmltest.Slide{Shapes: ooxmltest.TextShape(2, 10, 10, 300, 50, "two")})
			from, main = "ppt/slides/slide1.xml", "ppt/presentation.xml"
		}
		if !strings.HasPrefix(kind, "one ") {
			withStored(p, main)
		}
		member := path.Dir(main) + "/embeddings/e.bin"
		p.Rel(from, ooxmltest.RelPackage, "/"+member)
		p.AddBytes(member, "application/octet-stream", data)
		data = p.Bytes()
		switch kind {
		case "flat":
			data, _ = ooxmltest.FlatOPC(data)
		case "locked":
			data = ooxmltest.Encrypt(data, "s3cret", ooxmltest.Encryption{SpinCount: 10})
		}
	}
	return data
}

// The files of a chain, each embedded in the one before, are each read
// twice at most when a limit is met, with any number of workers: not
// twice by every file they are in.
func TestChainReadTwiceAtMost(t *testing.T) {
	for _, kinds := range [][]string{
		{"docx"},
		{"docx", "docx", "docx", "docx", "docx", "docx", "docx", "docx"},
		{"docx", "pptx", "docx", "pptx", "docx", "pptx", "docx"},
		{"pptx", "docx", "docx", "pptx", "pptx", "docx", "docx"},
		{"docx", "flat", "docx", "flat", "docx"},
		{"docx", "box", "docx", "box", "docx", "box", "docx"},
		{"locked", "locked", "locked", "locked"},
	} {
		data := chain(kinds...)
		for _, limits := range []gofastcore.Limits{
			{MaxDepth: 20, MaxTextBytes: 60_000},
			{MaxDepth: 20, MaxDecodedBytes: int64(3*len(data) + 200_000)},
		} {
			var want string
			for _, workers := range []int{1, 2, 8} {
				var mu sync.Mutex
				calls := map[int]int{} // by depth
				opts := &gofastcore.Options{Workers: workers, Password: "s3cret", Limits: limits}
				opts.Child = func(ctx context.Context, name, mime string, r io.ReaderAt, size int64, o *gofastcore.Options) (*gofastcore.Document, error) {
					mu.Lock()
					calls[o.Depth]++
					mu.Unlock()
					var head [4]byte
					if r.ReadAt(head[:], 0); string(head[:]) == "BOX " {
						doc := gofastcore.New("box")
						doc.Children = []*gofastcore.Document{o.ExtractChild(ctx, "inner", "", io.NewSectionReader(r, 4, size-4), size-4)}
						return doc, nil
					}
					return gofastooxml.Extract(ctx, r, size, o)
				}
				doc, err := extractData(t.Context(), data, opts)
				if err != nil {
					t.Fatal(kinds, err)
				}
				if workers == 1 {
					want = jsonOf(t, doc)
					if !strings.Contains(want, gofastcore.WarnLimitExceeded) {
						t.Errorf("%v, %+v: no limit was met", kinds, limits)
					}
				} else if jsonOf(t, doc) != want {
					t.Errorf("%v, %+v: %d workers give another document than one", kinds, limits, workers)
				}
				for depth, n := range calls {
					if most := min(workers, 2); n > most {
						t.Errorf("%v, %+v, %d workers: the file at depth %d was read %d times, want %d at most", kinds, limits, workers, depth, n, most)
					}
				}
			}
		}
	}
}

// A file of one part, which one worker reads whatever Options.Workers
// says, has the file it is embedded in read again too when a limit cuts
// what it embeds: the same is cut for any number of workers.
func TestChainCutAlike(t *testing.T) {
	inner := ooxmltest.Docx(strings.Repeat(ooxmltest.Para("Some words of the innermost document"), 300)).Bytes()
	for _, kind := range []string{"one slide", "one sheet", "one body"} {
		for _, kinds := range [][]string{{"docx", kind}, {"docx", kind, kind}, {"pptx", "docx", kind}} {
			data := chainAround(inner, kinds...)
			for limit := int64(200); limit < 20_000; limit += 1 + limit/10 {
				var want string
				for _, workers := range []int{1, 8} {
					doc, err := extractData(t.Context(), data, &gofastcore.Options{Workers: workers, Child: childExtractor,
						Limits: gofastcore.Limits{MaxDepth: 5, MaxTextBytes: limit}})
					if err != nil {
						t.Fatal(kinds, err)
					}
					if got := jsonOf(t, doc); workers == 1 {
						want = got
					} else if got != want {
						t.Errorf("%v, %d bytes of text: 8 workers give\n%.500s\none\n%.500s", kinds, limit, got, want)
					}
				}
			}
		}
	}
}

// A document says what was found in its own parts, not what reading other
// parts of the same File found before; File.Warnings says all of it.
func TestDocumentSaysItsOwn(t *testing.T) {
	data := oddSheets()
	for name, o := range map[string]gofastcore.Options{
		"cut before the odd sheets": {Limits: gofastcore.Limits{MaxDecodedBytes: 600_000}},
		"a range without them":      {Parts: gofastcore.PartRange{First: 1, Last: 1}},
		"the first part alone":      {Limits: gofastcore.Limits{MaxParts: 1}},
	} {
		for _, workers := range []int{1, 4} {
			opts := o
			opts.Workers = workers
			alone, err := extractData(t.Context(), data, &opts)
			if err != nil {
				t.Fatal(err)
			}
			f, err := gofastooxml.OpenBytes(data, &opts)
			if err != nil {
				t.Fatal(err)
			}
			for number := 2; number <= 7; number++ {
				if _, err := f.Part(t.Context(), number); err != nil {
					t.Fatal(err)
				}
			}
			for range 2 {
				doc, err := f.Document(t.Context())
				if err != nil {
					t.Fatal(err)
				}
				if a, b := jsonOf(t, alone), jsonOf(t, doc); a != b {
					t.Errorf("%s, %d workers: after Part(2) to Part(7)\n%.1500s\nalone\n%.1500s", name, workers, b, a)
				}
			}
			if ws := (gofastcore.Part{Warnings: f.Warnings()}); !ws.Has(gofastcore.WarnInputRepaired) {
				t.Errorf("%s, %d workers: File.Warnings no longer says what Part(2) to Part(7) found: %v", name, workers, ws.Warnings)
			}
		}
	}
}

// Rows within a loop over Parts and the loop leave each other alone: each
// has the limit on decoded bytes to itself.
func TestRowsWithinParts(t *testing.T) {
	data := limitedDocs(t)["xlsx"]
	for _, workers := range []int{1, 4} {
		for limit := int64(2000); limit < 40_000; limit += 1000 {
			opts := &gofastcore.Options{Workers: workers, Limits: gofastcore.Limits{MaxDecodedBytes: limit}}
			rows := func(f *gofastooxml.File) string {
				var doc gofastcore.Document
				for part, err := range f.Rows(t.Context(), 3, 10) {
					if err != nil {
						return err.Error()
					}
					doc.Parts = append(doc.Parts, part)
				}
				return jsonOf(t, &doc)
			}
			parts := func(f *gofastooxml.File, within func()) string {
				var doc gofastcore.Document
				for part, err := range f.Parts(t.Context()) {
					if err != nil {
						return err.Error()
					}
					doc.Parts = append(doc.Parts, part)
					within()
				}
				return jsonOf(t, &doc)
			}
			var files [3]*gofastooxml.File
			for i := range files {
				var err error
				if files[i], err = gofastooxml.OpenBytes(data, opts); err != nil {
					break
				}
			}
			if files[2] == nil {
				continue // the limit is too small to open it
			}
			wantParts, wantRows := parts(files[0], func() {}), rows(files[1])
			got := parts(files[2], func() {
				if got := rows(files[2]); got != wantRows {
					t.Errorf("%d workers, limit %d: Rows within a loop over Parts gives\n%.500s\nalone\n%.500s", workers, limit, got, wantRows)
				}
			})
			if got != wantParts {
				t.Errorf("%d workers, limit %d: Parts with Rows within the loop gives\n%.500s\nalone\n%.500s", workers, limit, got, wantParts)
			}
		}
	}
}

// openings counts the reads of one byte of the file, of which every
// opening of it makes the same number.
type openings struct {
	*bytes.Reader
	at int64
	n  atomic.Int64
}

func (r *openings) ReadAt(b []byte, off int64) (int, error) {
	if off <= r.at && r.at < off+int64(len(b)) {
		r.n.Add(1)
	}
	return r.Reader.ReadAt(b, off)
}

// What was opened for Rows while another pass ran is used again: as many
// openings are made as there are passes at once, and when none runs the
// File keeps one besides its own.
func TestRowsOpenOnce(t *testing.T) {
	row := func(s string) string { return `<row r="1">` + ooxmltest.InlineCell("A1", s) + `</row>` }
	p := ooxmltest.Xlsx(ooxmltest.Sheet{Name: "One", Data: row("a")}, ooxmltest.Sheet{Name: "Two", Data: row("b")}, ooxmltest.Sheet{Name: "Three", Data: row("c")})
	p.Rel("xl/workbook.xml", "http://schemas.openxmlformats.org/officeDocument/2006/relationships/sharedStrings", "/xl/sharedStrings.xml")
	p.Add("xl/sharedStrings.xml", "application/vnd.openxmlformats-officedocument.spreadsheetml.sharedStrings+xml",
		`<sst xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><si><t>shared</t></si></sst>`)
	data := p.Bytes()
	for _, workers := range []int{1, 4} {
		r := &openings{Reader: bytes.NewReader(data), at: memberBytes(t, data, "xl/sharedStrings.xml")[0]}
		f, err := gofastooxml.OpenReaderAt(r, int64(len(data)), &gofastcore.Options{Workers: workers})
		if err != nil {
			t.Fatal(err)
		}
		once := r.n.Load()
		want := func(what string, n int64) {
			t.Helper()
			if got := r.n.Load(); once == 0 || got != n*once {
				t.Errorf("%d workers, %s: %d reads, %d an opening, want %d openings", workers, what, got, once, n)
			}
		}
		// nested runs deep calls of Rows, each within the one before.
		var nested func(deep int)
		nested = func(deep int) {
			if deep == 0 {
				return
			}
			for _, err := range f.Rows(t.Context(), deep, 10) {
				if err != nil {
					t.Fatal(err)
				}
				nested(deep - 1)
			}
		}
		within := func(deep int) {
			for _, err := range f.Parts(t.Context()) {
				if err != nil {
					t.Fatal(err)
				}
				nested(deep)
			}
		}
		nested(1)
		want("Rows alone", 1)
		within(1)
		within(1)
		want("Rows within two loops over Parts", 2)
		within(3)
		want("three at once within a loop", 4)
		nested(2)
		want("two at once afterwards", 4)
		nested(3)
		want("three at once, of which two have an opening", 5)
	}
}
