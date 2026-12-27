// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package wml

import (
	"context"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/clean"
	"github.com/go-fast-docs/go-fast-core/xmlscan"
	"github.com/go-fast-docs/go-fast-ooxml/internal/ns"
	"github.com/go-fast-docs/go-fast-ooxml/internal/opc"
	"github.com/go-fast-docs/go-fast-ooxml/internal/stored"
	"github.com/go-fast-docs/go-fast-ooxml/internal/unit"
	"github.com/go-fast-docs/go-fast-ooxml/internal/warn"
)

// What a Word document holds that is shown on no page: its document
// variables (names and values that fields and macros read, kept in the
// settings), the code of its VBA project, custom XML data, and data after
// the end of the archive. They are
// given in the document's stored part, with no display reason: the file
// declares nothing about their display.

// maxVariables bounds the document variables read.
const maxVariables = warn.MaxVariables

// findStored names what the stored part is read from: the settings part,
// if it has document variables, the glossary document, if a building
// block has text, and the package's VBA project, custom XML data and
// data after the end of the archive. relsErr is what stopped the main
// part's relationships being read to their end, those read before it
// used.
func findStored(pkg *opc.Package, main string) (settings string, extra stored.Source, glossary string, relsErr error) {
	rels, relsErr := pkg.Rels(main)
	extra = stored.Find(pkg, rels)
	glossary = findGlossary(pkg, rels)
	for _, rel := range rels {
		if rel.External || !ns.IsRel(rel.Type, ns.RelSettings) || !pkg.Has(rel.Target) {
			continue
		}
		var s xmlscan.Scanner
		c, err := pkg.Scan(rel.Target, &s, scanOptions)
		if err != nil {
			continue
		}
		found := false
		for {
			for s.Next() != xmlscan.EOF && !found {
				if s.Kind() == xmlscan.Start && s.Depth() == 2 {
					found = s.Is(ns.Word, "docVars")
					s.Skip()
				}
			}
			if !pkg.Again(c) {
				break
			}
		}
		c.Close()
		if found {
			return rel.Target, extra, glossary, relsErr
		}
	}
	return "", extra, glossary, relsErr
}

// readStored reads the stored part, which is numbered 2.
func (b *Body) readStored(ctx context.Context) *unit.Result {
	p := stored.NewPart(ctx, 2)
	// What it is read from is found through the main part's
	// relationships: what stopped them being read is said with it, and
	// with the body, which reads them too (Summary names a part once).
	p.Note(opc.RelsName(b.main), b.relsErr)
	if b.settings != "" {
		var s xmlscan.Scanner
		c, err := b.pkg.Scan(b.settings, &s, scanOptions)
		if err != nil {
			p.Note(b.settings, err)
		} else {
			n := 0
			for {
				for !p.Full() {
					at := s.Offset()
					k := s.Next()
					for isMarkup(k) {
						k = s.Next()
					}
					if k == xmlscan.EOF {
						break
					}
					if s.Kind() != xmlscan.Start || !s.Is(ns.Word, "docVar") || s.Depth() != 3 {
						continue
					}
					if n >= maxVariables {
						p.Lost.Add(warn.CapVariables, 1)
						continue
					}
					n++
					name, _ := s.Attr(ns.Word, "name")
					label := p.Lost.Name(warn.CapName, string(name))
					val, _ := s.Attr(ns.Word, "val")
					value, n := clean.StringCounts(val, clean.Prose)
					if value == "" {
						p.Lost.Cleaned(n) // nothing is left of it: no block gives it
					}
					text := label + ": " + value
					switch {
					case value == "" && label == "":
						continue
					case value == "":
						text = label
					case label == "":
						text = value
					}
					// Its place: the bytes of its element (w:docVar) in
					// the settings part.
					s.Skip()
					if p.Add(gofastcore.Block{Kind: gofastcore.KindParagraph, Text: text, Loc: b.pkg.PartLoc(b.settings, at, s.Offset()),
						Attrs: map[string]string{gofastcore.AttrStored: gofastcore.StoredDocumentVariable, gofastcore.AttrName: label}}) && value != "" {
						p.Lost.Cleaned(n)
					}
				}
				if !b.pkg.Again(c) {
					break
				}
			}
			c.Close()
			p.Note(b.settings, s.Err())
		}
	}
	res := &unit.Result{Marks: &b.marks}
	if b.glossary != "" && !p.Full() {
		b.buildingBlocks(ctx, p, res)
	}
	b.extra.Properties(b.pkg, p)
	b.extra.Macros(ctx, b.pkg, p)
	b.extra.XML(ctx, b.pkg, p)
	b.extra.AfterEnd(b.pkg, p)
	res.Limited = p.Finish()
	res.Part, res.Damaged = p.Part, p.Damaged
	res.Unread = p.AddUnread(res.Unread)
	return res
}
