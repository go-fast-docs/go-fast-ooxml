package wml

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/go-fast-docs/go-fast-core/charset"
	"github.com/go-fast-docs/go-fast-core/symbol"
)

// symbolField puts the character of a SYMBOL field whose result holds no
// text in the text where the field stands, as go-fast-rtf does: Word
// writes such a field with an empty result, or with none, so the
// character is in the instruction alone. It is written as text typed
// there would be: in the run of the field's end mark, with that run's
// formatting, display reasons and link; a w:fldSimple, which has no run
// of its own, gives it with none.
func (p *parser) symbolField(code []byte) {
	text, missed, ok := symbolFieldText(string(code))
	if !ok {
		return
	}
	p.r.unmapped += missed
	p.write([]byte(text))
}

// symbolFieldText reads the instruction of a SYMBOL field ([ECMA-376]
// part 1, 17.16.5, SYMBOL): the character's code, in decimal or in
// hexadecimal after "0x", and its switches. It gives the character the
// field shows, as go-fast-rtf's function of the same name does:
//
//   - with \f naming a font core's symbol knows (Symbol, Wingdings,
//     Wingdings 2, Wingdings 3, Webdings), the character the font draws
//     for the code, a code of 0x20 to 0xFF or of 0xF020 to 0xF0FF by its
//     low byte (symbol.Code), as text typed in the font is read; a code
//     the font gives no character for is U+FFFD, counted in
//     text.unmapped_glyphs;
//   - else with \u, the Unicode character of that code point;
//   - else with \j, the character the code is in code page 932
//     (Shift-JIS), one byte or two;
//   - else (\a, or no switch), the character the code, a byte, is in
//     windows-1252: a WordprocessingML document states no code page of
//     its own, where an RTF file's \ansicpg does.
//
// \h (the line's height) and \s (the size) say nothing of the character.
// ok is false where the instruction gives no character: no code that can
// be read, or one that is not a byte where a byte is asked for. missed
// characters of text are U+FFFD.
func symbolFieldText(code string) (text string, missed int, ok bool) {
	words := fieldWords(code)
	var (
		font                    string
		num                     int64 = -1
		unicode, ansi, shiftJIS bool
	)
	for i := 1; i < len(words); i++ {
		w := words[i]
		if len(w) == 2 && w[0] == '\\' {
			switch w[1] | 0x20 {
			case 'f':
				if i+1 < len(words) {
					font = words[i+1]
					i++
				}
			case 's':
				i++
			case 'u':
				unicode = true
			case 'a':
				ansi = true
			case 'j':
				shiftJIS = true
			}
			continue
		}
		if num < 0 {
			base, digits := 10, w
			if len(w) > 2 && w[0] == '0' && w[1]|0x20 == 'x' {
				base, digits = 16, w[2:]
			}
			n, err := strconv.ParseUint(digits, base, 32)
			if err != nil {
				return "", 0, false
			}
			num = int64(n)
		}
	}
	if num < 0 {
		return "", 0, false
	}
	if sym := symbol.ByName(font); sym != symbol.None && num <= 0xFFFF {
		if b, isCode := symbol.Code(rune(num)); isCode {
			if c, mapped := sym.Rune(b); mapped {
				return string(c), 0, true
			}
			return string(utf8.RuneError), 1, true
		}
	}
	cp := 1252
	switch {
	case unicode:
		switch {
		case num >= 0xD800 && num < 0xE000:
			return string(utf8.RuneError), 1, true // half of a pair alone
		case num > 0x10FFFF:
			return string(utf8.RuneError), 0, true
		}
		return string(rune(num)), 0, true
	case shiftJIS && !ansi:
		cp = 932
	}
	var raw []byte
	switch {
	case num <= 0xFF:
		raw = []byte{byte(num)}
	case cp == 932 && num <= 0xFFFF:
		raw = []byte{byte(num >> 8), byte(num)}
	default:
		return "", 0, false
	}
	text, missed = charset.DecodeCodePage(cp, raw)
	return text, missed, true
}

// fieldWords splits a field instruction into its words; a quoted string
// is one word, without its quotes, and a doubled backslash in it is one.
func fieldWords(code string) []string {
	var out []string
	var cur strings.Builder
	in, any := false, false
	for i := 0; i < len(code); i++ {
		c := code[i]
		switch {
		case c == '"':
			in, any = !in, true
		case c == '\\' && in && i+1 < len(code) && code[i+1] == '\\':
			cur.WriteByte('\\')
			i++
		case (c == ' ' || c == '\t' || c == '\n') && !in:
			if any {
				out = append(out, cur.String())
				cur.Reset()
				any = false
			}
		default:
			cur.WriteByte(c)
			any = true
		}
		if len(out) > 64 {
			break
		}
	}
	if any {
		out = append(out, cur.String())
	}
	return out
}
