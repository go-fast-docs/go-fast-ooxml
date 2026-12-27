// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-ooxml"
	"github.com/go-fast-docs/go-fast-ooxml/internal/ooxmltest"
)

// look is an EMF drawing that draws the word "label": the picture that
// stands for an embedded document.
const look = "AQAAAGQAAAAAAAAAAAAAAGMAAABPAAAAAAAAAAAAAADsCQAA8AcAACBFTUYAAAEA0AAAAAMAAAAQAAAAAAAAAAAAAAAAAAAA6AMAAOgDAAD+AAAA/gAAAAAAAAAAAAAAAAAAAFQAAABYAAAAAAAAAAAAAABkAAAAUAAAAAEAAAAAAIA/AACAPwIAAAAAAAAABQAAAEwAAAAAAAAAAAAAAAAAAAD//////////wAAAABsAGEAYgBlAGwAAAAOAAAAFAAAAAAAAAAAAAAAFAAAAA=="

// TestPreviewText: the text drawn in the picture of an embedded document is
// not given where the document is read and written, and is given where
// -children=false leaves the document out.
func TestPreviewText(t *testing.T) {
	picture, err := base64.StdEncoding.DecodeString(look)
	if err != nil {
		t.Fatal(err)
	}
	word := ooxmltest.Docx(`<w:p><w:r><w:object><v:shape xmlns:v="urn:schemas-microsoft-com:vml" id="_x0000_i1025"><v:imagedata r:id="rId1"/></v:shape>` +
		`<o:OLEObject xmlns:o="urn:schemas-microsoft-com:office:office" Type="Embed" ProgID="Word.Document.12" ShapeID="_x0000_i1025" r:id="rId2"/></w:object></w:r></w:p>`)
	word.Rel("word/document.xml", ooxmltest.RelImage, "media/image1.emf")
	word.Rel("word/document.xml", ooxmltest.RelPackage, "embeddings/inner.docx")
	word.AddBytes("word/media/image1.emf", "image/x-emf", picture)
	word.AddBytes("word/embeddings/inner.docx", "application/vnd.openxmlformats-officedocument.wordprocessingml.document", ooxmltest.Docx(`<w:p><w:r><w:t>inside</w:t></w:r></w:p>`).Bytes())
	outer := word.Bytes()

	path := filepath.Join(t.TempDir(), "outer.docx")
	if err := os.WriteFile(path, outer, 0o600); err != nil {
		t.Fatal(err)
	}
	for args, labels := range map[string]int{"-format=json": 0, "-format=text": 0, "-format=text -children=separate": 0, "-format=text -children=false": 1, "-format=json -children=false": 0} {
		var out, errs bytes.Buffer
		if status := run(context.Background(), append(strings.Fields("-quiet "+args), path), &out, &errs); status != 0 {
			t.Fatalf("%s: status %d: %s", args, status, errs.String())
		}
		if n := strings.Count(out.String(), "label"); n != labels {
			t.Errorf("%s: the text of the picture is there %d times, want %d:\n%s", args, n, labels, out.String())
		}
		if inner := strings.Contains(out.String(), "inside"); inner != (args != "-format=text -children=false") {
			t.Errorf("%s: the text of the embedded document: %v", args, inner)
		}
	}
}

// TestReads: what the command says of an embedded file beforehand
// (Options.ChildReads) is whether it reads it.
func TestReads(t *testing.T) {
	plain := ooxmltest.Docx(`<w:p><w:r><w:t>inside</w:t></w:r></w:p>`).Bytes()
	encrypted := ooxmltest.Encrypt(plain, "secret", ooxmltest.Encryption{})
	extractor := &gofastooxml.Extractor{}
	for _, c := range []struct {
		name     string
		data     []byte
		password string
		want     bool
	}{
		{"a document", plain, "", true},
		{"an encrypted one", encrypted, "", false},
		{"an encrypted one, with its password", encrypted, "secret", true},
		{"an encrypted one, with another password", encrypted, "other", false},
		{"one cut off", plain[:len(plain)/4], "", false},
		{"a PDF", []byte("%PDF-1.7 and so on"), "", false},
		{"a PDF that a document follows", append([]byte("%PDF-1.7 and so on"), plain...), "", false},
		{"nothing", nil, "", false},
	} {
		opts := gofastcore.Options{Password: c.password}
		r, size := bytes.NewReader(c.data), int64(len(c.data))
		if got := reads(extractor, opts)(c.name, "", r, size); got != c.want {
			t.Errorf("%s: %v", c.name, got)
		}
		// It is what children then does.
		if _, err := children(extractor)(context.Background(), c.name, "", r, size, &opts); (err == nil) != c.want {
			t.Errorf("%s: %v", c.name, err)
		}
	}
	if reads(extractor, gofastcore.Options{})("a.docx", "", nil, 0) {
		t.Error("without the bytes it cannot be told")
	}
}
