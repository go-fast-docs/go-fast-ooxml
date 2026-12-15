package warn

import (
	"strings"
	"sync"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/clean"
)

// Every bound has a message, which names the bound's number and a unit.
func TestEveryCapHasAMessage(t *testing.T) {
	for c := Cap(0); c < numCaps; c++ {
		info := caps[c]
		if info.what == "" || info.one == "" || info.many == "" {
			t.Errorf("cap %d has no message", c)
		}
		if !strings.ContainsAny(info.what, "0123456789") {
			t.Errorf("cap %d does not say its bound: %q", c, info.what)
		}
	}
}

// The warnings come once per bound, in the order the bounds were met,
// with the counts added up, and a unit in the singular for one.
func TestLostSaysEachBoundOnce(t *testing.T) {
	var l Lost
	l.Add(CapFieldCode, 1)
	l.Add(CapListLabel, 2)
	l.Add(CapFieldCode, 2)
	l.Add(CapVariables, 0) // nothing left out: nothing said
	var o Lost
	o.Add(CapSlides, 1)
	l.Merge(&o)
	ws := l.Warnings()
	want := []string{
		"field codes longer than 65536 bytes were cut there (3 fields)",
		"list labels longer than 64 bytes were cut there (2 labels)",
		"slides past 65536 were not read (1 slide)",
	}
	if len(ws) != len(want) {
		t.Fatalf("%v", ws)
	}
	for i, w := range ws {
		if w.Message != want[i] || w.Code != gofastcore.WarnLimitExceeded || w.Severity != gofastcore.SeverityError {
			t.Errorf("%d: %+v", i, w)
		}
	}
	var p gofastcore.Part
	if !l.Say(&p) || len(p.Warnings) != 3 || l.Any() || l.Say(&p) {
		t.Errorf("said %v, then %v", p.Warnings, l.Any())
	}
	var none *Lost
	none.Add(CapSlides, 1) // a nil Lost counts nothing
	if none.Any() || none.Warnings() != nil {
		t.Error("a nil Lost said something")
	}
}

// What parts share may be read by any of them at once.
func TestLostConcurrently(t *testing.T) {
	var l Lost
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 1000 {
				l.Add(CapChartSeries, 1)
			}
		}()
	}
	wg.Wait()
	if n := l.Count(CapChartSeries); n != 8000 {
		t.Errorf("%d", n)
	}
}

// A warning that could repeat is one, with how many and the first eight.
func TestNamesMessage(t *testing.T) {
	var n Names
	if n.Message("part", "parts") != "" {
		t.Error("said with nothing counted")
	}
	n.AddOnce("a")
	if got := n.Message("part", "parts"); got != "1 part (a)" {
		t.Errorf("%q", got)
	}
	for _, s := range []string{"a", "b", "a", "c", "d", "e", "f", "g", "h", "i", "j"} {
		n.AddOnce(s)
	}
	if got := n.Message("part", "parts"); got != "10 parts (a, b, c, d, e, f, g, h, and 2 more)" {
		t.Errorf("%q", got)
	}
	for range 3 {
		n.Add("x") // every one counted, each name listed once
	}
	if got := n.Message("reference", "references"); got != "3 references (x, and 2 more)" {
		t.Errorf("%q", got)
	}
}

// TestCutNamesCountedAsWritten: a name is cut where go-fast-core's
// bounded functions say it is, on the bytes of the name as written, and
// the bytes left out are counted as written. A name of code points from
// U+0080 to U+009F is written half as long again as it is read: within
// the bound as read, it is cut, and was not counted; past it, more is
// left out than the bytes read past the bound. A name whose bytes past
// the bound are control characters, which cleaning removes, is not cut,
// and was counted.
func TestCutNamesCountedAsWritten(t *testing.T) {
	c1 := func(n int) string { return strings.Repeat("\u0080", n) }
	for _, c := range []struct {
		what  string
		name  string
		bytes int64 // left out; 0: not cut
	}{
		{"plain, within the bound", strings.Repeat("a", MaxName), 0},
		{"plain, 76 past the bound", strings.Repeat("a", MaxName+76), 76},
		// 1,400 code points: 2,800 bytes read, 4,200 written, 4,095 kept.
		{"U+0080, within the bound as read", c1(1400), 105},
		// 3,000 code points: 6,000 bytes read, 9,000 written, 4,095 kept.
		{"U+0080, past the bound", c1(3000), 4905},
		{"control characters past the bound", strings.Repeat("a", MaxName-10) + strings.Repeat("\u0001", 200), 0},
		{"white space past the bound", strings.Repeat("a", MaxName) + strings.Repeat(" ", 50), 0},
	} {
		if got := Over(c.name); got != c.bytes {
			t.Errorf("%s: Over = %d, want %d", c.what, got, c.bytes)
		}
		for which, f := range map[string]func(*Lost, string) string{"Name": (*Lost).Name, "Label": (*Lost).Label} {
			var l Lost
			if kept := f(&l, c.name); len(kept) > MaxName {
				t.Errorf("%s: %s kept %d bytes", c.what, which, len(kept))
			}
			var n int64
			if c.bytes > 0 {
				n = 1
			}
			if l.n[CapName] != n || l.bytes[CapName] != c.bytes {
				t.Errorf("%s: %s counted %d names and %d bytes, want %d and %d", c.what, which, l.n[CapName], l.bytes[CapName], n, c.bytes)
			}
		}
	}
	// An address: 9,019 bytes written, of which 8,191 are kept (the 19
	// of its start and 2,724 characters of three bytes).
	var l Lost
	addr := "http://example.com/" + c1(3000)
	if kept := l.Address(addr); len(kept) > MaxAddress {
		t.Errorf("address of %d bytes kept", len(kept))
	}
	if want := int64(9019 - 8191); l.n[CapAddress] != 1 || l.bytes[CapAddress] != want {
		t.Errorf("address: counted %d and %d bytes, want 1 and %d", l.n[CapAddress], l.bytes[CapAddress], want)
	}
}

// TestLostCarriesWhatCleaningCounted: what Cleaned counts is said after
// the bounds' warnings, in go-fast-core's words, goes with Merge and
// Take, and Say reports a bound only.
func TestLostCarriesWhatCleaningCounted(t *testing.T) {
	var l, o Lost
	o.Cleaned(clean.Counts{Removed: 2, Mapped: 3, Replaced: 1})
	l.Merge(&o)
	l.Cleaned(clean.Counts{Mapped: 1})
	if !l.Any() {
		t.Fatal("nothing counted")
	}
	ws := l.Warnings()
	if len(ws) != 2 ||
		ws[0].Code != gofastcore.WarnTextControlCharactersRemoved || ws[0].Severity != gofastcore.SeverityInfo ||
		ws[0].Message != gofastcore.ControlCharactersRemovedMessage(2, "names and values") ||
		ws[1].Code != gofastcore.WarnTextC1ReadAsWindows1252 || ws[1].Severity != gofastcore.SeverityWarning ||
		ws[1].Message != gofastcore.C1ReadAsWindows1252Message(4, 1, "names and values") {
		t.Errorf("warnings: %+v", ws)
	}
	var p gofastcore.Part
	if l.Say(&p) {
		t.Error("Say reports a bound where none left anything out")
	}
	if len(p.Warnings) != 2 || l.Any() {
		t.Errorf("after Say: %+v, any %v", p.Warnings, l.Any())
	}
	l.Cleaned(clean.Counts{Mapped: 5})
	if got := l.TakeCleaned(); got != (clean.Counts{Mapped: 5}) || l.Any() {
		t.Errorf("TakeCleaned: %+v, any %v", got, l.Any())
	}
}
