// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastooxml

import (
	"bytes"
	"context"
	"image"
	"image/png"
	"sync/atomic"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/picture"
	"github.com/go-fast-docs/go-fast-ooxml/internal/ooxmltest"
	"github.com/go-fast-docs/go-fast-ooxml/internal/unit"
)

// heavySheets is a source of sheets that weigh much and are read at once,
// the first with a picture that is turned, which takes its time. It counts
// the sheets read and not yet handed on.
type heavySheets struct {
	n       int
	picture []byte
	marks   picture.Marks
	held    atomic.Int64
	most    atomic.Int64
}

const heavySheet = 20 << 20

func (s *heavySheets) Len() int                                   { return s.n }
func (s *heavySheets) Stored() int                                { return -1 }
func (s *heavySheets) Noun() string                               { return "sheets" }
func (s *heavySheets) Begin()                                     {}
func (s *heavySheets) Limited() bool                              { return false }
func (s *heavySheets) Summary([]*unit.Tally) []gofastcore.Warning { return nil }
func (s *heavySheets) Weight(int) int64                           { return heavySheet }

func (s *heavySheets) Read(ctx context.Context, index int) *unit.Result {
	res := &unit.Result{Part: gofastcore.Part{Kind: gofastcore.PartSheet, Number: index + 1}, Marks: &s.marks}
	if index == 0 {
		img := &gofastcore.Image{ID: "a.png", MIME: "image/png", Data: s.picture, Width: 2000, Height: 1500}
		s.marks.Place(img, "png", picture.Cut{}, picture.Up)
		res.Part.Blocks = []gofastcore.Block{{Kind: gofastcore.KindImage, Image: img}}
	}
	held := s.held.Add(1)
	for most := s.most.Load(); held > most && !s.most.CompareAndSwap(most, held); most = s.most.Load() {
	}
	return res
}

// TestSheetsBehindAPicture: the sheets that wait behind a picture that is
// still being made are no more than the bounds on reading ahead say, and
// all come, in order.
func TestSheetsBehindAPicture(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 2000, 1500))
	for i := range img.Pix {
		img.Pix[i] = byte(i*i>>7) | 1
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	for _, workers := range []int{1, 2, 8} {
		src := &heavySheets{n: 60, picture: b.Bytes()}
		f, err := OpenBytes(ooxmltest.Xlsx(ooxmltest.Sheet{Name: "S"}).Bytes(), &gofastcore.Options{Images: gofastcore.ImagesData, Workers: workers})
		if err != nil {
			t.Fatal(err)
		}
		f.sess.src, f.parts, f.stored = src, src.n, -1
		n := 0
		for part, err := range f.Parts(context.Background()) {
			if err != nil {
				t.Fatal(err)
			}
			src.held.Add(-1)
			if n++; part.Number != n {
				t.Fatalf("%d workers: part %d is %d", workers, n, part.Number)
			}
		}
		// Those read ahead, four a worker, and those that wait, with the one
		// that is too many.
		most := int64(4*workers + maxHeld/heavySheet + 1)
		if got := src.most.Load(); n != src.n || got > most {
			t.Errorf("%d workers: %d sheets handed on, up to %d read and not handed on, want %d at the most", workers, n, got, most)
		}
	}
}
