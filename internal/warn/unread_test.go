// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package warn

import (
	"testing"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/metafile"
)

// TestUnreadDrawings: what is not read of the drawings of Windows has the
// words of go-fast-core's metafile, for one and for more.
func TestUnreadDrawings(t *testing.T) {
	var r metafile.Remarks
	for i, info := range []metafile.Info{{PlusOnly: true}, {Damaged: true}, {Unreadable: true}} {
		r.Add(string(rune('a'+i)), &info)
	}
	for _, u := range r.Unread() {
		if u.N != 1 {
			t.Errorf("%q is counted %d times, want once", u.One, u.N)
		}
		for n := 1; n < 3; n++ {
			u.N = n
			if got, want := Unread(map[string]int{u.One: n}), gofastcore.UnreadContentMessage([]gofastcore.Unread{u}); got != want {
				t.Errorf("%q, want %q", got, want)
			}
		}
	}
}
