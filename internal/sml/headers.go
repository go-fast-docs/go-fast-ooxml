// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package sml

import (
	"bytes"
	"strings"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/clean"
	"github.com/go-fast-docs/go-fast-core/headercode"
	"github.com/go-fast-docs/go-fast-core/xmlscan"
	"github.com/go-fast-docs/go-fast-ooxml/internal/ns"
)

// A sheet's page headers and footers (headerFooter: oddHeader, oddFooter,
// evenHeader, evenFooter, firstHeader, firstFooter) are what it prints at
// the top and the bottom of each page. They are header and footer blocks
// of the sheet's part, the headers before its cells and the footers
// after, as a Word document's are, which the renderers leave out unless
// asked for. Their text is written in a code of its own, which
// go-fast-core's headercode reads.

// pageText is a header or footer of a sheet.
type pageText struct {
	kind    gofastcore.Kind
	text    string
	cleaned clean.Counts // what cleaning counted in it, counted where a block gives it
	hidden  bool         // the sheet does not use it: an even page's where odd and even pages do not differ
	// from and end are the bytes of its element in the sheet's part.
	from, end int64
}

// readHeaderFooter reads headerFooter, whose Start is current.
func (sh *sheet) readHeaderFooter(s *xmlscan.Scanner) {
	differOddEven, differFirst := false, false
	if v, ok := s.Attr(xmlscan.NoSpace, "differentOddEven"); ok {
		differOddEven = isTrue(v)
	}
	if v, ok := s.Attr(xmlscan.NoSpace, "differentFirst"); ok {
		differFirst = isTrue(v)
	}
	depth := s.Depth()
	for {
		at := s.Offset()
		k := s.Next()
		for k == xmlscan.Comment || k == xmlscan.PI || k == xmlscan.Doctype {
			// Given only by a part read with Markup (opc's Again): read
			// past, so that the place is the one a reading without it
			// gives.
			k = s.Next()
		}
		if k == xmlscan.EOF || s.Depth() < depth {
			break
		}
		if s.Kind() != xmlscan.Start || s.Space() != ns.Sheet {
			continue
		}
		local := string(s.Local())
		t := pageText{from: at}
		switch local {
		case "oddHeader", "evenHeader", "firstHeader":
			t.kind = gofastcore.KindHeader
		case "oddFooter", "evenFooter", "firstFooter":
			t.kind = gofastcore.KindFooter
		default:
			s.Skip()
			continue
		}
		t.hidden = strings.HasPrefix(local, "even") && !differOddEven || strings.HasPrefix(local, "first") && !differFirst
		// The text is an ST_Xstring, as a cell's is: _x000D_ is a line end
		// and _x005F_ an underscore that would otherwise start an escape.
		sh.raw = s.AppendText(sh.raw[:0])
		if bytes.Contains(sh.raw, []byte("_x")) {
			var tmp [256]byte
			sh.raw = append(sh.raw[:0], unescape(tmp[:0], sh.raw)...)
		}
		text, n := clean.StringCounts([]byte(headercode.Text(string(sh.raw))), clean.Prose)
		if t.text, t.cleaned, t.end = text, n, s.Offset(); t.text != "" {
			sh.pageTexts = append(sh.pageTexts, t)
		} else {
			sh.cleaned.Add(n) // nothing is left of it: no block gives it
		}
	}
}

// pageBlocks returns the sheet's headers and footers as blocks, each
// taken from the text the document may hold.
func (sh *sheet) pageBlocks(kind gofastcore.Kind) []gofastcore.Block {
	var out []gofastcore.Block
	for _, t := range sh.pageTexts {
		if t.kind != kind {
			continue
		}
		if !sh.g.Room.Take(gofastcore.BlockCost + len(t.text)) {
			if sh.g.Cut == "" {
				sh.g.Cut = gofastcore.TextLimitMessage("")
			}
			break
		}
		sh.cleaned.Add(t.cleaned)
		// Its place: the bytes of its element (oddHeader, firstFooter)
		// in the sheet's part.
		b := gofastcore.Block{Kind: kind, Text: t.text, Loc: sh.wb.pkg.PartLoc(sh.name, t.from, t.end)}
		if t.hidden {
			b.SetDisplayWhole(gofastcore.DisplayHidden)
		}
		out = append(out, b)
	}
	return out
}
