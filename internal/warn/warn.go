// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

// Package warn holds what the readers share in saying what a document
// lost: the library's fixed bounds and the limit.exceeded warnings that
// say what they left out, the end of a reading at the text limit
// (ErrText), and the library's own code ooxml.table_flattened, documented where the public
// package declares it. What counts them is go-fast-core's package loss.
package warn

import (
	"errors"

	"strconv"

	"github.com/go-fast-docs/go-fast-core"
)

const (
	TableFlattened = "ooxml.table_flattened"
)

// ErrText is what a reader ends a scan with when the document has taken
// all the text it may hold (gofastcore.Limits.MaxTextBytes).
var ErrText = errors.New(gofastcore.TextLimitMessage(""))

// CharRefs is the message of gofastcore.WarnTextUnmappedGlyphs for n
// character references to no character XML allows, each read as U+FFFD.
func CharRefs(n int) string {
	if n == 1 {
		return "1 character reference names no character (&#0;, a surrogate or a number past U+10FFFF) and is read as U+FFFD"
	}
	return strconv.Itoa(n) + " character references name no character (&#0;, a surrogate or a number past U+10FFFF) and are read as U+FFFD"
}

// InvalidUTF8 is the message of gofastcore.WarnTextUnmappedGlyphs for n
// bytes of UTF-8 input that are not part of a character, each read as
// U+FFFD.
func InvalidUTF8(n int) string {
	if n == 1 {
		return "1 byte sequence is not valid UTF-8 and is read as U+FFFD"
	}
	return strconv.Itoa(n) + " byte sequences are not valid UTF-8 and are read as U+FFFD"
}

// TrackedChanges is the message of gofastcore.WarnTextTrackedChanges for
// a part with inserted insertions and deleted deletions, each count
// worded for one or for more.
func TrackedChanges(inserted, deleted int) string {
	return counted(inserted, "insertion", "insertions") + ", " +
		counted(deleted, "deletion", "deletions") +
		"; text is given with all changes accepted"
}

// counted is n followed by one when n is 1, by many otherwise.
func counted(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return strconv.Itoa(n) + " " + many
}
