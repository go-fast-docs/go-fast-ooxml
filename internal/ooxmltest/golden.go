// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package ooxmltest

import (
	"flag"
	"os"
	"path/filepath"
	"testing"
)

var update = flag.Bool("update", false, "rewrite golden files with the current output")

// Updating reports whether the test run was asked to rewrite stored results
// (golden files, recorded baselines) instead of comparing with them.
func Updating() bool { return *update }

func clip(b []byte) []byte {
	const limit = 2000
	if len(b) > limit {
		return append(append([]byte{}, b[:limit]...), "\n[...]"...)
	}
	return b
}

// Root returns the repository root, found by walking up from the working
// directory to the directory that holds go.mod.
func Root(t testing.TB) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found above the working directory")
		}
		dir = parent
	}
}
