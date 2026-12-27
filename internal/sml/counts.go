// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package sml

import (
	"slices"
	"sort"

	"github.com/go-fast-docs/go-fast-core/clean"
	"github.com/go-fast-docs/go-fast-ooxml/internal/unit"
)

// What cleaning changed in a text is counted for text that is given, and
// once. A workbook's text is read before it is known whether it is: the
// shared strings before any sheet, a cell before its row is known to fit
// and a table to hold it. So what cleaning counted is kept with the text,
// for the few texts that have any, and counted where a block gives it:
//
//   - a shared string once for the document, however many cells give it:
//     each part says which it gives (unit.SheetCleaned), and Summary
//     counts them;
//   - the text of a cell that is its own, and its formula, where a table
//     gives the cell (cell.read, detail.read).
//
// As go-fast-msbin, but for the names a formula uses, which go-fast-msbin
// counts once for the document, as its shared strings: here a formula is
// text of the file with its names in it, counted whole with each cell
// that gives it, and so are the names of a binary workbook's
// (xlsb.FormulaCounts), so that the two forms of one workbook count the
// same.

// counts32 is clean.Counts in 32 bits each, of one string.
type counts32 struct{ removed, mapped, replaced uint32 }

func (c *counts32) add(n clean.Counts) {
	c.removed += uint32(n.Removed)
	c.mapped += uint32(n.Mapped)
	c.replaced += uint32(n.Replaced)
}

func (c counts32) counts() clean.Counts {
	return clean.Counts{Removed: int(c.removed), Mapped: int(c.mapped), Replaced: int(c.replaced)}
}

// dirtyString is what cleaning counted in a shared string, for one it
// changed. A workbook can have tens of millions of shared strings, so it
// is small.
type dirtyString struct {
	index uint32 // the number of the string
	counts32
}

// dirtyOf returns the place in t.dirty of the shared string with the
// given number, plus one; 0 for one cleaning changed nothing in.
func (t *stringTable) dirtyOf(index int) int32 {
	i := sort.Search(len(t.dirty), func(i int) bool { return int(t.dirty[i].index) >= index })
	if i < len(t.dirty) && int(t.dirty[i].index) == index {
		return int32(i) + 1
	}
	return 0
}

// keepDirty keeps what cleaning counted in the shared string about to be
// added, which is past those kept before it.
func (t *stringTable) keepDirty(n clean.Counts) {
	if n == (clean.Counts{}) {
		return
	}
	d := dirtyString{index: uint32(len(t.ends))}
	d.add(n)
	t.dirty = append(t.dirty, d)
}

// given is the shared strings a part gives that cleaning changed, by
// their place in stringTable.dirty plus one.
type given []int32

// list returns what was given, each once.
func (g given) list() []int32 {
	slices.Sort(g)
	return slices.Clone(slices.Compact(g)) // a string is often in many cells
}

// given returns what cleaning counted in the shared strings that the
// parts give.
func (t *stringTable) given(tallies []*unit.Tally) (n clean.Counts) {
	if t == nil || len(t.dirty) == 0 {
		return n
	}
	seen := make([]bool, len(t.dirty))
	for _, tally := range tallies {
		if tally.Sheet == nil {
			continue
		}
		for _, i := range tally.Sheet.Given {
			if !seen[i-1] {
				seen[i-1] = true
				n.Add(t.dirty[i-1].counts())
			}
		}
	}
	return n
}

// sheetCleaned returns what cleaning counted in the sheet that the
// document says (unit.SheetCleaned), or nil for nothing.
func (sh *sheet) sheetCleaned() *unit.SheetCleaned {
	given := sh.once.list()
	if len(given) == 0 && sh.nameCleaned == (clean.Counts{}) {
		return nil
	}
	return &unit.SheetCleaned{Name: sh.nameCleaned, Given: given}
}

// cellRead is what cleaning counted in a text of a cell, and the shared
// string it is, by its place in stringTable.dirty plus one, or 0.
type cellRead struct {
	counts32
	shared int32
}

// readCounted keeps what cleaning counted in a cell's text or formula, and
// returns its number (cell.read, detail.read), 0 where it counted nothing.
func (sh *sheet) readCounted(n clean.Counts) int32 {
	if n == (clean.Counts{}) {
		return 0
	}
	r := cellRead{}
	r.add(n)
	sh.reads = append(sh.reads, r)
	return int32(len(sh.reads))
}

// countsOf returns what cleaning counted that is kept under a number.
func (sh *sheet) countsOf(read int32) counts32 {
	if read == 0 {
		return counts32{}
	}
	return sh.reads[read-1].counts32
}

// giveRead counts what is kept under a number: a table gives the text.
func (sh *sheet) giveRead(read int32) {
	if read == 0 {
		return
	}
	r := &sh.reads[read-1]
	sh.cleaned.Add(r.counts())
	if r.shared != 0 {
		sh.once = append(sh.once, r.shared)
	}
}
