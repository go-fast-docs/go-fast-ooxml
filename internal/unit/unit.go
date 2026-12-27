// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

// Package unit is what the readers of the four formats have in common
// when a document is read a part at a time: a Word document's one body,
// a workbook's sheets, a presentation's slides, a drawing's pages.
package unit

import (
	"context"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/clean"
	"github.com/go-fast-docs/go-fast-core/metafile"
	"github.com/go-fast-docs/go-fast-core/numbering"
	"github.com/go-fast-docs/go-fast-core/picture"
	"github.com/go-fast-docs/go-fast-ooxml/internal/opc"
)

// Result is what reading one part gives: the part, and what reading it
// found out about the document as a whole.
type Result struct {
	Part gofastcore.Part
	// Marks says which of the part's pictures are cropped, turned or
	// mirrored, or are JPEGs of printing inks; nil where none can be.
	Marks *picture.Marks
	// Drawings is what there is to say of the drawings of Windows (WMF,
	// EMF) that the part shows; nil where that is nothing.
	Drawings *metafile.Remarks
	Tally
}

// Drawn returns what there is to say of the drawings in r, for Drawings.
func Drawn(r *metafile.Remarks) *metafile.Remarks {
	if r.Empty() {
		return nil // and nothing is allocated, as for nearly every part
	}
	drawn := *r
	return &drawn
}

// Tally is what reading one part found out about the document as a
// whole. It is small, and is kept when the part itself has been handed
// on.
type Tally struct {
	// Unread counts content of kinds that are not read: sound and video
	// clips, dialog sheets, formulas of a binary workbook not read back.
	Unread map[string]int
	// Damaged names the supporting parts that could not be read to
	// their end.
	Damaged []string
	// External counts references to things outside the file other than
	// hyperlinks; Programs, actions that start a program, open a file or
	// run a macro (in a Word document, its DDE fields); Actions, such
	// actions of a Word document's or a workbook's drawings; FormMacros,
	// the macros a Word document's form fields run on entry or exit;
	// MacroButtons, its MACROBUTTON fields, which run a macro when
	// clicked; ScriptLinks, its HYPERLINK fields whose address runs a
	// script (javascript:, vbscript:); PrintFields, its PRINT fields,
	// which send code to the printer.
	//
	// They are kept in 32 bits, so that a Tally is no larger for having
	// Sheet, nor a Result, which every part read allocates, for having
	// Marks, Drawings and Linked: 288 bytes, a size that Go allocates.
	External, Programs, Actions                        int32
	FormMacros, ScriptLinks, MacroButtons, PrintFields int32
	// Part is the number of the part read, which embeds the files its
	// Rels name (their Source.Origin). It is the eighth of 32 bits, so
	// that nothing is left empty between them and Rels.
	Part int32
	// Rels is the part's relationships, which name the files embedded
	// in it.
	Rels []opc.Rel
	// Macros says the part is a sheet of macros.
	Macros bool
	// Limited says a limit cut the reading short, in this part or in
	// something it shares with others. What was read up to a limit
	// depends on what else was being read at the time, so a document
	// with a part so marked is read again, in order.
	Limited bool
	// Over says that the decompression budget had run out by the end of
	// the reading, and Told that a warning of the part says so: where a
	// document has the one and no part the other, the document says it.
	// Both are the caller's to set.
	Over, Told bool
	// Linked says that some of the part's blocks have media.ObjectAttr.
	Linked bool
	// Warnings are warnings about the document that the reader has
	// made itself, and Children the embedded files it has extracted. A
	// reader that leaves both to the caller sets neither.
	Warnings []gofastcore.Warning
	Children []*gofastcore.Document
	// Unknown counts the automatic numbers of the part's list items
	// (DrawingML's a:buAutoNum) that are in a scheme not known and were
	// written in digits; nil where there is none. The document says
	// them once, of its parts in their order (UnknownSchemes).
	Unknown *numbering.UnknownFormats
	// Sheet is what cleaning counted in what a workbook's sheet gives
	// that is said on the document; nil where it counted nothing.
	Sheet *SheetCleaned
}

// SheetCleaned is what cleaning counted in what a sheet gives and the
// document says, once for all its parts (internal/sml).
type SheetCleaned struct {
	Name clean.Counts // in the sheet's name
	// Given are the shared strings the sheet gives that cleaning changed:
	// each is counted once for the document.
	Given []int32
}

// UnknownSchemes is the document's warning of the automatic numbers its
// parts counted in schemes not known (Tally.Unknown), joined in the
// order of the parts, so that it is the same whatever the number of
// workers: text.numbering_format_unknown, in go-fast-core's words. ok is
// false where there is none.
func UnknownSchemes(tallies []*Tally) (w gofastcore.Warning, ok bool) {
	var all numbering.UnknownFormats
	for _, t := range tallies {
		if t.Unknown != nil {
			all.AddAll(t.Unknown)
		}
	}
	msg := all.Message()
	if msg == "" {
		return w, false
	}
	return gofastcore.Warning{Code: gofastcore.WarnTextNumberingFormatUnknown, Severity: gofastcore.SeverityWarning, Message: msg}, true
}

// Source is a document opened by the reader of its format. All its
// methods are safe for concurrent use.
type Source interface {
	// Len returns the number of parts.
	Len() int
	// Stored returns the index of the stored part (gofastcore.PartStored),
	// which is the last, or -1 if the document has none.
	Stored() int
	// Noun names a part of this format, in the plural: "sheets".
	Noun() string
	// Begin starts a pass over the document: the limits count from here.
	Begin()
	// Read reads the part with the given index, from 0. It always returns
	// a part: one that could not be read says so in its warnings.
	Read(ctx context.Context, index int) *Result
	// Limited reports whether a limit has cut short anything the parts
	// share since the source was opened.
	Limited() bool
	// Summary turns what was found out while the parts were read into
	// warnings about the document. tallies are those of the parts read,
	// in the order of the parts.
	Summary(tallies []*Tally) []gofastcore.Warning
}
