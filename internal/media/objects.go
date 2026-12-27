// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package media

import (
	"bytes"
	"errors"
	"io"
	"maps"
	"path"
	"strconv"
	"sync"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-ooxml/internal/ns"
	"github.com/go-fast-docs/go-fast-ooxml/internal/opc"
	"github.com/go-fast-docs/go-fast-ooxml/internal/warn"
)

// ObjectAttr holds the member of the embedded file whose picture a block
// is, until the files have their numbers (Numbers, the Word reader): it
// never reaches the output.
const ObjectAttr = "\x00object"

// Objects answers, for the pictures of embedded files, whether the file is
// read (Reads), once for each. Its zero value is ready for use, by several
// goroutines.
type Objects struct {
	mu sync.Mutex
	of map[string]bool
}

// Reads reports whether the file embedded as the member target, of which a
// picture says what it looks like, is one that Options.Child can be expected
// to read (Options.ReadsChild). The text drawn in the picture is then in
// the child, and is not given twice; the label of an icon is not in it, and
// is given without asking (metafile.Info.Icon). The file is decompressed for it, once
// more than for the child, but only where a picture with text asks.
func (o *Objects) Reads(pkg *opc.Package, opts *gofastcore.Options, target string) bool {
	if opts.Child == nil || opts.ChildReads == nil || !pkg.Has(target) {
		return false
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	if reads, ok := o.of[target]; ok {
		return reads
	}
	rc, err := pkg.Open(target)
	if err != nil {
		return false
	}
	data, err := io.ReadAll(rc)
	rc.Close()
	if err != nil {
		return false // damaged, or the limit was reached: the text is given
	}
	// What data holds is no larger than it, and is not held against what is
	// left of the budget: how much that is depends on what the other workers
	// have read, and the answer must not.
	name, mime, data, equation, over := unwrap(pkg.Label(path.Base(pkg.Written(target))), pkg.Label(pkg.ContentType(target)), data, int64(len(data)))
	reads := !equation && !over && opts.ReadsChild(name, mime, bytes.NewReader(data), int64(len(data)))
	if o.of == nil {
		o.of = map[string]bool{}
	}
	o.of[target] = reads
	return reads
}

// Numbers gives their numbers to the files that the parts of a document
// embed, as Embedded will hand them on, for the pictures that say what they
// look like (AttrChild). It is given the parts in their order, and looks at
// the files only once a picture asks. The zero Numbers is ready for use.
type Numbers struct {
	waiting [][]opc.Rel    // of the parts given and not yet looked at
	number  map[string]int // by member; 0 for what is no child
	n       int
}

// Part takes the relationships of a part, and where linked says that some
// of its blocks have ObjectAttr, puts the numbers in its place.
func (l *Numbers) Part(pkg *opc.Package, part *gofastcore.Part, rels []opc.Rel, linked bool) {
	for _, rel := range rels {
		if !rel.External && ns.IsRel(rel.Type, ns.RelOLEObject, ns.RelPackage, ns.RelAltChunk, ns.RelControl) {
			l.waiting = append(l.waiting, rels)
			break
		}
	}
	if !linked {
		return
	}
	for _, rels := range l.waiting {
		l.count(pkg, rels)
	}
	l.waiting = l.waiting[:0]
	for i := range part.Blocks {
		b := &part.Blocks[i]
		target, ok := b.Attrs[ObjectAttr]
		if !ok {
			continue
		}
		// A layout's block is on several slides, with one map.
		b.Attrs = maps.Clone(b.Attrs)
		delete(b.Attrs, ObjectAttr)
		if n := l.number[target]; n > 0 {
			b.Attrs[gofastcore.AttrChild] = strconv.Itoa(n)
		}
		if len(b.Attrs) == 0 {
			b.Attrs = nil
		}
	}
}

// count numbers the files of one part, in the way of Embedded.
func (l *Numbers) count(pkg *opc.Package, rels []opc.Rel) {
	var damaged []string
	rels, _ = controls(pkg, rels, &damaged)
	for _, rel := range rels {
		if rel.External || !ns.IsRel(rel.Type, ns.RelOLEObject, ns.RelPackage, ns.RelAltChunk, ns.RelActiveXBinary) {
			continue
		}
		if _, seen := l.number[rel.Target]; seen || !pkg.Has(rel.Target) {
			continue
		}
		if l.number == nil {
			l.number = map[string]int{}
		}
		l.number[rel.Target] = 0
		if l.n < warn.MaxObjects && isChild(pkg, rel) {
			l.n++
			l.number[rel.Target] = l.n
		}
	}
}

// isChild reports whether Embedded hands on the file rel names: not an
// equation, nor a member that cannot be opened.
func isChild(pkg *opc.Package, rel opc.Rel) bool {
	rc, err := pkg.Open(rel.Target)
	if err != nil {
		return errors.Is(err, opc.ErrBudget) // it is listed then
	}
	defer rc.Close()
	if !ns.IsRel(rel.Type, ns.RelOLEObject, ns.RelActiveXBinary) {
		return true
	}
	// As in Reads, nothing is held against what is left of the budget.
	l, size := &lazyAt{r: rc}, pkg.Size(rel.Target)
	if _, _, _, equation, ok := nameObject(l, "", "", size, func(int64) int64 { return size }); ok {
		return !equation
	}
	data, err := l.all()
	if err != nil && errors.Is(err, opc.ErrBudget) {
		return true
	}
	_, _, _, equation, _ := unwrap("", "", data, int64(len(data)))
	return !equation
}
