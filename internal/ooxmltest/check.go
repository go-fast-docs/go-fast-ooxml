// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package ooxmltest

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
)

// CheckDocument applies the invariants every document extracted by this
// library must satisfy, whatever the input:
//
//   - it passes gofastcore's Validate;
//   - its JSON form decodes back to an equal document;
//   - its format is one this library produces;
//   - a part without text carries exactly one of part.failed, part.no_text
//     and part.image_only, and a part with text carries neither
//     part.no_text nor part.image_only. A sheet's table of cells that
//     show nothing (Options.Cells) is not text.
//
// Embedded documents are checked for the first two only, since another
// extractor may have produced them.
func CheckDocument(t testing.TB, doc *gofastcore.Document) {
	t.Helper()
	if doc == nil {
		t.Fatal("nil document")
	}
	if err := doc.Validate(); err != nil {
		t.Errorf("Validate: %v", err)
	}
	data, err := json.Marshal(doc)
	if err != nil {
		t.Fatalf("document does not marshal: %v", err)
	}
	back := new(gofastcore.Document)
	if err := json.Unmarshal(data, back); err != nil {
		t.Fatalf("JSON does not decode: %v", err)
	}
	if !reflect.DeepEqual(back, doc) {
		again, _ := json.Marshal(back)
		t.Errorf("JSON round trip changed the document\n first: %s\nsecond: %s", clip(data), clip(again))
	}

	switch doc.Source.Format {
	case "docx", "xlsx", "pptx", "vsdx", "spreadsheetml", "wordml":
	default:
		t.Errorf("source.format %q is not one of docx, xlsx, pptx, vsdx, spreadsheetml, wordml", doc.Source.Format)
	}

	for i := range doc.Parts {
		p := &doc.Parts[i]
		hasText := false
		for j := range p.Blocks {
			// A reader's marks on blocks are its own and never reach
			// the output.
			for k := range p.Blocks[j].Attrs {
				if strings.ContainsRune(k, 0) {
					t.Errorf("part %d block %d: a mark of the reader's own is left in its attributes: %q", p.Number, j, k)
				}
			}
		}
		for j := range p.Blocks {
			b := &p.Blocks[j]
			if b.Kind != gofastcore.KindImage && !pictureNote(b) && (b.Text != "" || b.Table != nil) && !(p.Kind == gofastcore.PartSheet && showsNothing(b.Table)) {
				hasText = true
				break
			}
		}
		n := 0
		for _, code := range []string{gofastcore.WarnPartFailed, gofastcore.WarnPartNoText, gofastcore.WarnPartImageOnly} {
			if p.Has(code) {
				n++
			}
		}
		switch {
		case hasText && (p.Has(gofastcore.WarnPartNoText) || p.Has(gofastcore.WarnPartImageOnly)):
			t.Errorf("part %d has text and a no-text warning", p.Number)
		case !hasText && n != 1:
			t.Errorf("part %d has no text and %d of part.failed, part.no_text, part.image_only; want exactly one", p.Number, n)
		}
	}
}

// showsNothing reports whether t is a sheet's table of cells that show
// nothing (Options.Cells): no cell has text, and the table has the
// entries of its cells. It is not text of the sheet: a sheet of such
// tables alone is part.no_text, as it is without Options.Cells.
func showsNothing(t *gofastcore.Table) bool {
	if t == nil || len(t.Cells) == 0 {
		return false
	}
	for _, row := range t.Rows {
		for _, cell := range row {
			if cell != "" {
				return false
			}
		}
	}
	return true
}

// pictureNote reports whether b is a note of a picture: the text drawn in it
// (picture_text), or what Options.ImagesNone keeps of it, its alternative
// text, a note of type attribute named after the attribute or value that
// holds it (media.AltNote; the names are written out here, as this package
// checks the library from outside).
// It stands for the picture: a part of pictures alone is part.image_only
// whatever Options.Images is, with these notes or without.
func pictureNote(b *gofastcore.Block) bool {
	if b.Kind != gofastcore.KindNote || b.Attrs[gofastcore.AttrNoteType] != gofastcore.NoteAttribute {
		return b.Kind == gofastcore.KindNote && b.Attrs[gofastcore.AttrNoteType] == gofastcore.NotePictureText
	}
	switch b.Attrs["attribute"] {
	case "descr", "title", "alt", "o:title", "Text":
		return true
	}
	return false
}
