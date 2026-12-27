// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package vsd

import (
	"bytes"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-ooxml/internal/ooxmltest"
	"github.com/go-fast-docs/go-fast-ooxml/internal/opc"
)

// What the shapes of a drawing may hold before it shows them is bounded by
// the limit on text of the document, which grows with the size of the file
// where the caller set none.
func TestTextLimitGrowsWithTheFile(t *testing.T) {
	data := ooxmltest.Visio{Pages: []ooxmltest.VisioPage{{Name: "P"}}}.Package().Bytes()
	pkg, err := opc.Open(bytes.NewReader(data), int64(len(data)), opc.Limits{MaxDecodedBytes: 1 << 20})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		opts *gofastcore.Options
		size int64
		want int64
	}{
		{nil, 1 << 20, 264 << 20},
		{&gofastcore.Options{}, 100 << 20, 1056 << 20},
		{&gofastcore.Options{Limits: gofastcore.Limits{MaxTextBytes: 1000}}, 100 << 20, 1000},
	} {
		d := Open(pkg, "visio/document.xml", c.opts, Config{MaxCells: 1, Size: c.size}).d
		if d.textLimit != c.want || d.shared.limit != c.want {
			t.Errorf("%d bytes: a limit of %d and %d for what is shared, want %d", c.size, d.textLimit, d.shared.limit, c.want)
		}
	}
}
