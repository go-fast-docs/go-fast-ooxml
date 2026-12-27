// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package sml

import (
	"testing"

	"github.com/go-fast-docs/go-fast-core/clean"
)

// trimNumber gives what go-fast-core's clean gives, whatever the cell's
// value is.
func TestTrimNumber(t *testing.T) {
	ends := []string{"", " ", "\t", "\n", "\x00", "!", "7", "~", "\x7f", "\u0085", " ", " ", "　", "é", "\x85", "\xff"}
	for _, a := range ends {
		for _, mid := range []string{"", "1", "1 2", "1.5E-3", "\u0085"} {
			for _, b := range ends {
				raw := []byte(a + mid + b)
				if got, want := string(trimNumber(raw)), string(clean.TrimSpaceBytes(raw)); got != want {
					t.Errorf("%q: %q, want %q", raw, got, want)
				}
			}
		}
	}
}
