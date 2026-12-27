// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package wml

import "github.com/go-fast-docs/go-fast-core/fieldcode"

// symbolField puts the character of a SYMBOL field whose result holds no
// text in the text where the field stands, as go-fast-rtf does: Word
// writes such a field with an empty result, or with none, so the
// character is in the instruction alone. It is written as text typed
// there would be: in the run of the field's end mark, with that run's
// formatting, display reasons and link; a w:fldSimple, which has no run
// of its own, gives it with none.
func (p *parser) symbolField(code []byte) {
	// A WordprocessingML document states no code page of its own, where an
	// RTF file's \ansicpg does: the byte of a field that names no other
	// reading is windows-1252.
	text, _, missed, ok := fieldcode.Symbol(string(code), 1252)
	if !ok {
		return
	}
	p.r.unmapped += missed
	p.write([]byte(text))
}
