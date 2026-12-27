// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package sml

import (
	"context"
	"errors"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/clean"
	"github.com/go-fast-docs/go-fast-core/grid"
	"github.com/go-fast-docs/go-fast-ooxml/internal/opc"
	"github.com/go-fast-docs/go-fast-ooxml/internal/unit"
)

// Rows reads the cells of the sheet with the given index a band of rows
// at a time, and hands each band to yield as a part of its own: the same
// kind, number and name as the sheet's, holding the tables that the
// band's cells make. It stops when yield returns false.
//
// What is held at any time is one band, so a sheet of any length is read
// in the memory a band takes. The price is that the sheet's part is read
// twice (once for what applies to all rows: hidden columns and merged
// cells), that a table which runs over the end of a
// band is cut there (what follows in the next band is marked as
// continuing it), and that only cells are read: the tables a sheet
// declares are not looked up, and comments, shapes and pictures are left
// to the reading of the whole sheet. The limits on cells and text do not
// apply, since nothing accumulates; the decompression budget does.
//
// Rows that the file gives out of order are sorted within a band, as
// they are within a sheet read whole, and not across bands: that would
// take holding the sheet. So a cell that a damaged file gives twice,
// which the whole sheet has once (the first), is in each band it falls
// in.
//
// At least one part is handed on, also for a sheet with no cells: it is
// where the sheet's warnings are.
func (b *Book) Rows(ctx context.Context, index, band int, yield func(gofastcore.Part) bool) *unit.Tally {
	if len(b.refs) == 0 {
		yield(b.Read(ctx, 0).Part)
		return &unit.Tally{}
	}
	// sh.part gathers what is said of the sheet as a whole (it could not
	// be read, it was cut short); each band is a part made from it.
	sh, readable := b.wb.start(ctx, index, b.refs[index], b.budget)
	emitted, stopped := false, false
	// text is whether a band handed on so far holds text. With
	// Options.Cells a band may hold only tables of cells that show
	// nothing; a sheet of such bands alone has no text, as without
	// Options.Cells, and its last band says so.
	text := false
	// below is where the last table handed on ends, if a table was the
	// last block handed on: a table that begins the next band right
	// under it, over the same columns, is the same table carried on.
	var below grid.Rect
	open := false
	hand := func(last bool) bool {
		blocks := sh.arrange(sh.tablesOf(nil))
		// The cells are in the tables now, and the band is done with.
		sh.g.Cells, sh.g.HiddenRows, sh.g.Unsorted, sh.nextRow = sh.g.Cells[:0], sh.g.HiddenRows[:0], false, 0
		sh.details, sh.detailsUnsorted, sh.blanks = sh.details[:0], false, 0 // shared formulas are kept: a later band may use them
		sh.reads, sh.once = sh.reads[:0], sh.once.list()
		if len(blocks) == 0 && !last {
			return true
		}
		if has, _ := sh.hasText(blocks); has {
			text = true
		}
		if n := len(blocks); n > 0 {
			first, firstOK := parseRange([]byte(blocks[0].Loc.Range))
			if open && firstOK && first.R0 == below.R1+1 && first.C0 == below.C0 && first.C1 == below.C1 {
				blocks[0].Continued = true
			}
			below, open = parseRange([]byte(blocks[n-1].Loc.Range))
		}
		whole := sh.part
		band := gofastcore.Part{Kind: whole.Kind, Number: whole.Number, Name: whole.Name, Display: whole.Display, Blocks: blocks}
		if last {
			sh.limits()
			whole = sh.part
			// What was counted since the band before (a formula stored
			// without a result gives no cell, so rows of such formulas
			// make a band without blocks) is still to be said.
			counted := sh.noValue > 0 || sh.g.Split > 0 || sh.cleaned != (clean.Counts{}) || sh.unmapped > 0
			if len(blocks) == 0 && emitted && len(whole.Warnings) == 0 && text && !counted {
				return true // nothing more to hand on, and nothing to say
			}
			band.Warnings = append([]gofastcore.Warning(nil), whole.Warnings...)
		}
		sh.part = band
		// The last band says of a sheet without text that it has none;
		// no band before it can. Every band says what was counted while
		// its rows were read, the last one also where it has no blocks.
		sh.close(text || !last, false)
		band, sh.part = sh.part, whole
		sh.noValue, sh.g.Split, sh.cleaned, sh.unmapped, sh.pending = 0, 0, clean.Counts{}, 0, 0
		emitted = true
		if !yield(band) {
			stopped = true
		}
		return !stopped
	}
	if readable {
		for _, pass := range []int{passAround, passRows} {
			sh.pass = pass
			if pass == passRows {
				sh.band, sh.emit = max(band, 1), func() bool { return hand(false) }
			}
			opened, err := sh.readOwn(true)
			sh.s.Release()
			if !opened {
				sh.failed(err)
				break
			}
			if pass == passAround && !errors.Is(err, opc.ErrBudget) {
				// A part that breaks off is met again where it breaks
				// off when its rows are read, and reported then: the
				// rows before that place are still to be had.
				err = nil
			}
			sh.failed(err)
			if err != nil || sh.budget || sh.g.Cut != "" {
				break // what is said about it goes on the last band
			}
		}
	}
	if !stopped {
		hand(true)
	}
	return &sh.result().Tally
}
