// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package vsd

import (
	"context"
	"sort"
	"strings"
	"sync"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/clean"
	"github.com/go-fast-docs/go-fast-core/loss"
	"github.com/go-fast-docs/go-fast-core/metafile"
	"github.com/go-fast-docs/go-fast-core/xmlscan"
	"github.com/go-fast-docs/go-fast-ooxml/internal/ns"
	"github.com/go-fast-docs/go-fast-ooxml/internal/warn"
)

// backEntry keeps what a background page puts on every page that has it
// behind it, read once: nil until then.
type backEntry struct {
	mu   sync.Mutex
	page *backPage
}

// backPage is what a background page puts on every page that has it behind
// it.
type backPage struct {
	blocks   []gofastcore.Block
	bytes    int
	lost     loss.Lost
	damaged  []string
	unread   map[string]int
	sawImage bool
	drawn    metafile.Remarks
	external int  // its places that refer outside the file, counted once
	scripts  int  // its links to an address that runs a script, counted once
	cut      bool // the limit on text cut it off
}

// back returns what the background page with the given index puts on the
// pages in front of it: its shapes in reading order, their text a header
// if it starts in the upper half of the background page, a footer if in
// the lower, and their pictures and shape data as they are. Its own
// background pages are not in it. Once ctx is done what it returns is not all
// of it, and is not kept.
func (d *drawing) back(ctx context.Context, index int) *backPage {
	ref := &d.pages[index]
	d.mu.Lock()
	entry := d.backs[ref.id]
	if entry == nil {
		entry = &backEntry{}
		d.backs[ref.id] = entry
	}
	d.mu.Unlock()
	entry.mu.Lock()
	defer entry.mu.Unlock()
	if entry.page != nil {
		return entry.page
	}
	e := &backPage{}
	if ref.target != "" && d.pkg.Has(ref.target) {
		// It is read once, whatever page is first to have it behind, and
		// charged to each page that shows it (e.bytes); what it may hold
		// is bounded as a page's is, by a budget of the limit on text of
		// its own, so that where it is cut off does not depend on the
		// page that reads it.
		bp := &page{d: d, ctx: ctx}
		_, room := gofastcore.WithTextBudgetFor(context.Background(), gofastcore.Limits{MaxTextBytes: d.textLimit}, 0)
		bp.reset(ref, room)
		bp.content(ref)
		e.cut = bp.full || bp.held
		e.blocks = bp.arrange()
		for i := range e.blocks {
			b := &e.blocks[i]
			if b.Kind == gofastcore.KindImage {
				if b.Image != nil {
					e.bytes += len(b.Image.Href) // as a link's address counts
				}
				continue
			}
			if b.Attrs[gofastcore.AttrNoteType] == gofastcore.NotePictureText {
				continue // counted where it stays (metafile.Texts)
			}
			if b.Table != nil {
				// Shape data stays a table where it is.
				e.bytes += gofastcore.BlockCost
				for _, r := range b.Table.Rows {
					e.bytes += gofastcore.RowCost
					for _, c := range r {
						e.bytes += gofastcore.CellCost + len(c)
					}
				}
				continue
			}
			b.Kind, b.Marker = gofastcore.KindFooter, ""
			if half := bp.height / 2; bp.height <= 0 || b.Loc.BBox.Y0 < half {
				b.Kind = gofastcore.KindHeader
			}
			e.bytes += len(b.Text)
		}
		e.lost.Merge(&bp.lost)
		e.drawn = bp.drawn
		e.damaged, e.unread, e.sawImage, e.external, e.scripts = bp.damaged, bp.unread, bp.sawImage, bp.external, bp.scripts
	}
	if ctx.Err() == nil {
		d.mu.Lock()
		entry.page = e
		d.mu.Unlock()
	}
	return e
}

// background appends what the page's background pages put on it: the
// one behind it, then the one behind that, in turn.
func (pg *page) background(blocks []gofastcore.Block, ref *pageRef) []gofastcore.Block {
	d := pg.d
	seen := map[int64]bool{ref.id: true}
	for b, hops := ref.backPage, 0; b >= 0; hops++ {
		index, ok := d.byID[b]
		if !ok {
			break
		}
		if seen[b] || hops >= maxBackPages {
			pg.lost.Add(warn.CapBackPages, 1)
			break
		}
		seen[b] = true
		e := d.back(pg.ctx, index)
		pg.held = pg.held || e.cut
		pg.damaged = append(pg.damaged, e.damaged...)
		pg.lost.Merge(&e.lost)
		pg.sawImage = pg.sawImage || e.sawImage
		pg.drawn.Join(&e.drawn)
		switch n := int64(len(e.blocks)); {
		case n == 0:
		case d.repeated.Add(-n) < 0:
			d.repeated.Add(n)
			pg.repeat = true
		case !pg.room.Take(e.bytes):
			pg.full = true
		default:
			for _, blk := range e.blocks {
				if blk.Image != nil {
					blk.Image = d.marks.Copy(blk.Image)
				}
				if blk.Table != nil {
					t := *blk.Table
					blk.Table = &t
				}
				blocks = append(blocks, blk)
			}
		}
		b = d.pages[index].backPage
	}
	return blocks
}

// comment is a comment on a page.
type comment struct {
	author, date, text string
	shape              int64        // the shape it is on, or -1 for the page
	cleaned            clean.Counts // what cleaning counted in text
}

// maxCommentAuthors bounds the authors of comments that are kept.
const maxCommentAuthors = warn.MaxCommentAuthors

// readComments reads the drawing's comments, by the page they are on.
func (d *drawing) readComments() {
	d.comments = map[int64][]comment{}
	authors := map[string]string{}
	n := 0
	d.load(d.comment, func(s *xmlscan.Scanner) {
		for s.Next() != xmlscan.EOF {
			if s.Kind() != xmlscan.Start {
				continue
			}
			switch {
			case s.Depth() <= 2 && s.Space() == ns.Visio && (s.Depth() == 1 || string(s.Local()) == "AuthorList" || string(s.Local()) == "CommentList"):
			case s.Is(ns.Visio, "AuthorEntry"):
				id, _ := s.Attr(xmlscan.NoSpace, "ID")
				name, _ := s.Attr(xmlscan.NoSpace, "Name")
				if len(authors) < maxCommentAuthors {
					authors[string(id)] = clean.Name(string(name))
				} else {
					d.lost.Add(warn.CapCommentAuthors, 1)
				}
				s.Skip()
			case s.Is(ns.Visio, "CommentEntry"):
				page := intAttr(s, "PageID", -1)
				author, _ := s.Attr(xmlscan.NoSpace, "AuthorID")
				date, _ := s.Attr(xmlscan.NoSpace, "Date")
				c := comment{author: authors[string(author)], date: clean.Label(string(date)), shape: intAttr(s, "ShapeID", -1)}
				var text []byte
				depth := s.Depth()
				for s.Next() != xmlscan.EOF && s.Depth() >= depth {
					if s.Kind() == xmlscan.Text {
						text = append(text, s.Text()...)
					}
				}
				c.text, c.cleaned = clean.StringCounts(text, clean.Prose)
				if c.text == "" {
					d.lost.Cleaned(c.cleaned) // nothing is left of it: no page gives it
				}
				if c.text != "" && n < warn.MaxComments {
					d.comments[page] = append(d.comments[page], c)
					n++
				}
			default:
				s.Skip()
			}
		}
	})
}

// comments adds the comments on the page with the given ID, as notes.
// The page's own blocks are blocks[:own]. A comment on a shape that gave
// blocks follows that shape's blocks (core's rule 9); one on the page,
// or on a shape that gave none, follows the page's content.
func (pg *page) comments(blocks []gofastcore.Block, id int64, own int) []gofastcore.Block {
	d := pg.d
	if d.comment == "" {
		return blocks
	}
	d.commentOnce.Do(d.readComments)
	type anchored struct {
		at    int // the place in the page's own blocks it goes before
		block gofastcore.Block
	}
	var placed []anchored
	for _, c := range d.comments[id] {
		b := gofastcore.Block{Kind: gofastcore.KindNote, Text: c.text, Attrs: map[string]string{gofastcore.AttrNoteType: gofastcore.NoteComment}}
		if c.author != "" {
			b.Attrs[gofastcore.AttrAuthor] = c.author
		}
		if c.date != "" && !strings.ContainsAny(c.date, "\n") {
			b.Attrs[gofastcore.AttrDate] = c.date
		}
		if !pg.room.Take(len(b.Text)) {
			pg.full = true
			break
		}
		pg.cleaned.Add(c.cleaned)
		if end, ok := pg.ends[c.shape]; ok && c.shape >= 0 && end > 0 && end <= own {
			placed = append(placed, anchored{at: end, block: b})
			continue
		}
		blocks = append(blocks, b)
	}
	if len(placed) == 0 {
		return blocks
	}
	// In the order of their places, and at one place in the order they
	// are written.
	sort.SliceStable(placed, func(i, j int) bool { return placed[i].at < placed[j].at })
	out := make([]gofastcore.Block, 0, len(blocks)+len(placed))
	k := 0
	for i := 0; i <= own; i++ {
		for ; k < len(placed) && placed[k].at == i; k++ {
			out = append(out, placed[k].block)
		}
		if i < own {
			out = append(out, blocks[i])
		}
	}
	return append(out, blocks[own:]...)
}
