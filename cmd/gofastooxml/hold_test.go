// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// tempDir makes dir the place of temporary files, on every system.
func tempDir(t *testing.T, dir string) {
	for _, name := range []string{"TMPDIR", "TMP", "TEMP"} {
		t.Setenv(name, dir)
	}
}

// A small limit on what is held in memory, for one test.
func holdInMemory(t *testing.T, n int) {
	old := heldInMemory
	heldInMemory = n
	t.Cleanup(func() { heldInMemory = old })
}

// A file whose output cannot be held fails, says why and what to do, and
// writes nothing; the next file is read. The same files with their output
// in a temporary file, or written as they are read, give the same bytes.
func TestHeldOutputFails(t *testing.T) {
	large, small := fixture(t, "basic-pptx.pptx"), fixture(t, "tables.docx")
	bad := filepath.Join(t.TempDir(), "bad")
	if err := os.WriteFile(bad, []byte("no document"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, format := range []string{"json", "markdown", "html", "text"} {
		one, _, _ := command(t, "-quiet", "-timeout", "0", "-format", format, small, small)
		two, _, _ := command(t, "-quiet", "-timeout", "0", "-format", format, large, large)
		if len(one) >= len(two) || len(one) == 0 {
			t.Fatalf("%s: %d and %d bytes", format, len(one), len(two))
		}
		alone, _, _ := command(t, "-quiet", "-timeout", "0", "-format", format, bad, small)
		holdInMemory(t, max(len(one)/2+1, len(alone)))
		whole, _, status := command(t, "-quiet", "-timeout", "0", "-format", format, large, small)
		if status != 0 {
			t.Fatalf("%s: status %d", format, status)
		}
		tempDir(t, t.TempDir())
		if got, errs, status := command(t, "-quiet", "-format", format, large, small); got != whole || errs != "" || status != 0 {
			t.Errorf("%s in a temporary file: status %d, %q, not the same output", format, status, errs)
		}
		tempDir(t, filepath.Join(t.TempDir(), "none"))
		got, errs, status := command(t, "-quiet", "-format", format, large, small)
		if status != 1 || !strings.HasPrefix(errs, large+": ") || !strings.Contains(errs, "-timeout 0") || strings.Count(errs, "\n") != 1 {
			t.Errorf("%s with no temporary folder: status %d, %q", format, status, errs)
		}
		if got != alone {
			t.Errorf("%s with no temporary folder: %q, want what a file that cannot be read leaves: %q", format, got, alone)
		}
		if got == "" || format != "html" && !strings.HasSuffix(one, got) {
			t.Errorf("%s with no temporary folder: %q, want the second file alone", format, got)
		}
	}
}
