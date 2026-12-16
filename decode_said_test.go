package gofastooxml_test

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"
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
			var wg sync.WaitGroup
			for g := range 8 {
				wg.Go(func() {
					for range 5 {
						switch g % 4 {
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
