// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package unit

import (
	"strconv"
	"testing"
	"unsafe"
)

// TestResultSize: every part read allocates a Result, and Go gives one of
// 289 bytes 320.
func TestResultSize(t *testing.T) {
	if size := unsafe.Sizeof(Result{}); strconv.IntSize == 64 && size > 288 {
		t.Errorf("a Result has %d bytes, more than 288", size)
	}
}
