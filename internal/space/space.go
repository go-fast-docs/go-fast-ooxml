// Package space is the white space of text as a file holds it, before it
// is cleaned: what unicode.IsSpace reports, but for U+0085. Unicode makes
// U+0085 (NEL) white space, and Go's TrimSpace and Fields take it as
// such; the series reads it as the windows-1252 character of its value,
// the ellipsis, as it reads every code point from U+0080 to U+009F
// (go-fast-core's README, Text conventions), so it is text, at the ends
// of a value as inside it. Text that go-fast-core's clean or blocktext
// has cleaned holds no U+0085, and the standard functions serve there.
package space

import (
	"bytes"
	"strings"
	"unicode"
)

// nel is U+0085 in UTF-8.
const nel = "\u0085"

// Is reports whether r is white space: unicode.IsSpace, but for U+0085.
func Is(r rune) bool { return r != 0x85 && unicode.IsSpace(r) }

// Trim returns b without the white space at its ends, as bytes.TrimSpace
// does, but a U+0085 there is kept, with what stands between it and the
// text.
func Trim(b []byte) []byte {
	t := bytes.TrimSpace(b)
	if len(t) == len(b) || !bytes.Contains(b, []byte(nel)) {
		return t
	}
	return bytes.TrimFunc(b, Is)
}

// TrimString is Trim for a string.
func TrimString(s string) string {
	t := strings.TrimSpace(s)
	if len(t) == len(s) || !strings.Contains(s, nel) {
		return t
	}
	return strings.TrimFunc(s, Is)
}

// Fields splits s at white space, as strings.Fields does, but a U+0085
// is part of a field.
func Fields(s string) []string {
	if !strings.Contains(s, nel) {
		return strings.Fields(s)
	}
	return strings.FieldsFunc(s, Is)
}
