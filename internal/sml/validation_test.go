// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package sml

import "testing"

// The ranges of a validation (sqref) are split at white space, and a
// U+0085, which the series reads as the windows-1252 ellipsis, is not
// white space: "A1" and U+0085 and "B2" is one reference, which names no
// cell, not two.
func TestRangesNotSplitAtU0085(t *testing.T) {
	var sh sheet
	if got := sh.appendRanges(nil, []byte(" A1 B2:C3\tD4\n")); len(got) != 3 {
		t.Errorf("%d ranges, want 3: %v", len(got), got)
	}
	if got := sh.appendRanges(nil, []byte("A1\u0085B2")); len(got) != 0 {
		t.Errorf("%d ranges, want none: %v", len(got), got)
	}
}
