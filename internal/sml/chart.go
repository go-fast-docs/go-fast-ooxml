// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package sml

import (
	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/grid"
	"github.com/go-fast-docs/go-fast-ooxml/internal/chart"
	"github.com/go-fast-docs/go-fast-ooxml/internal/diagram"
	"github.com/go-fast-docs/go-fast-ooxml/internal/dml"
	"github.com/go-fast-docs/go-fast-ooxml/internal/opc"
	"github.com/go-fast-docs/go-fast-ooxml/internal/warn"
)

// chart reads a chart drawn on the sheet: a caption with its title and
// tables of its data, at the cell its frame is anchored to. cut reports
// that the text budget ran out.
func (sh *sheet) chart(name string, out []grid.Placed, row, col int32, frame string, unseen bool) ([]grid.Placed, bool) {
	c, err := chart.Read(sh.wb.pkg, name, sh.wb.opts.Rounded)
	sh.noteErr(name, err)
	if c == nil {
		return out, false
	}
	sh.external += c.External
	sh.noteErr(opc.RelsName(name), c.RelsErr)
	sh.noteErr(opc.RelsName(c.Shapes), c.ShapesRelsErr)
	sh.noteErr(c.Shapes, c.ShapesErr)
	for kind, n := range c.Unread {
		sh.unread[kind] += n
	}
	sh.charts = append(sh.charts, c.Rels...)
	sh.lost.Merge(&c.Lost)
	c.InWorkbook = true // its series name this workbook's cells
	blocks, _, cut := c.Blocks(sh.g.Room, frame)
	sh.cleaned.Add(c.Cleaned)
	for _, b := range blocks {
		if unseen {
			b.SetDisplayWhole(gofastcore.DisplayHidden)
		}
		if row >= 0 {
			b.Loc.Range = grid.CellName(row, col)
		}
		out = append(out, grid.Placed{Row: max(row, 0), Col: max(col, 0), Block: b})
	}
	return out, cut
}

// diagram reads a SmartArt diagram drawn on the sheet: the text of its
// nodes as list items, at the cell its frame is anchored to. cut reports
// that the text budget ran out.
func (sh *sheet) diagram(name string, rels map[string]opc.Rel, pal *dml.Palette, out []grid.Placed, row, col int32, unseen bool) ([]grid.Placed, bool) {
	d, err := diagram.Read(sh.wb.pkg, name, rels, pal)
	sh.noteErr(name, err)
	if d == nil {
		return out, false
	}
	sh.noteErr(opc.RelsName(name), d.RelsErr)
	sh.external += d.External
	sh.lost.Merge(&d.Lost)
	blocks, _, cut := d.Blocks(sh.g.Room)
	sh.cleaned.Add(d.Cleaned)
	for _, b := range blocks {
		if unseen {
			b.SetDisplayWhole(gofastcore.DisplayHidden)
		}
		b.Loc.Range = grid.CellName(row, col)
		out = append(out, grid.Placed{Row: row, Col: col, Block: b})
	}
	// What the actions of its text do, read as text after it.
	sh.actions += d.Programs
	sh.count(warn.UnreadActions, d.NotText)
	for _, b := range d.Actions {
		b.Loc.Range = grid.CellName(row, col)
		out = append(out, grid.Placed{Row: row, Col: col, Block: b})
	}
	return out, cut
}
