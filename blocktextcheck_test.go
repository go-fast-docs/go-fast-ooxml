// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

//go:build blocktextcheck

package gofastooxml_test

// blocktextCheck is set when blocktext checks the text given to
// AppendClean, which allocates.
const blocktextCheck = true
