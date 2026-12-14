package space

import (
	"bytes"
	"reflect"
	"strings"
	"testing"
)

// TestU0085IsNotWhiteSpace: U+0085 is kept at the ends of a value and
// inside a field, and every other value is trimmed and split as the
// standard functions do it.
func TestU0085IsNotWhiteSpace(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{" \u0085 ", "\u0085"},
		{"\u0085a\u0085", "\u0085a\u0085"},
		{" \u00a0\u0085 a \u0085\u2003\n", "\u0085 a \u0085"},
		{"\u0085", "\u0085"},
		{" \t\n", ""},
		{"", ""},
	} {
		if got := string(Trim([]byte(c.in))); got != c.want {
			t.Errorf("Trim(%q) = %q, want %q", c.in, got, c.want)
		}
		if got := TrimString(c.in); got != c.want {
			t.Errorf("TrimString(%q) = %q, want %q", c.in, got, c.want)
		}
	}
	for _, s := range []string{"", "a", " a b ", "\u00a0a\u2003", "a\u0084b", "\xc2", "a\xff ", " \u3000x\u3000 ", "\r\n x \v\f"} {
		if got, want := Trim([]byte(s)), bytes.TrimSpace([]byte(s)); !bytes.Equal(got, want) {
			t.Errorf("Trim(%q) = %q, bytes.TrimSpace gives %q", s, got, want)
		}
		if got, want := TrimString(s), strings.TrimSpace(s); got != want {
			t.Errorf("TrimString(%q) = %q, strings.TrimSpace gives %q", s, got, want)
		}
		if got, want := Fields(s), strings.Fields(s); !reflect.DeepEqual(got, want) {
			t.Errorf("Fields(%q) = %q, strings.Fields gives %q", s, got, want)
		}
	}
	if got, want := Fields("HYPERLINK  \"a\u0085b\"\u00a0c"), []string{"HYPERLINK", "\"a\u0085b\"", "c"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Fields = %q, want %q", got, want)
	}
	if Is(0x85) || !Is(' ') || !Is(0xa0) || !Is(0x2028) || Is('a') {
		t.Error("Is")
	}
}
