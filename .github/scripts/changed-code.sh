#!/usr/bin/env bash
# Copyright 2025-2026 Andrew O'Shei
# SPDX-License-Identifier: Apache-2.0
#
# Says whether a change touches anything but documents: prints "true" or
# "false". A pull request that changes only documents and benchmark
# records (a release: the changelog, SECURITY.md, the records of bench/)
# sits on code that passed every check as the change before it, and the
# tests and the fuzzing need not run a second time on the same code.
#
#   changed-code.sh <base> <head>
#
# Anything that is not known to be a document is code, and so is a change
# whose files cannot be listed: when in doubt, everything runs.
#
# Unlike the other libraries of the series, docs/speed.md and
# bench/comparison.md are code here, and so is bench/accuracy.json: tests
# read them (docs_test.go holds the comparison table of docs/speed.md to
# bench/comparison.md, fixtures_test.go reads bench/accuracy.json), so a
# change of one of them runs the tests.
set -uo pipefail
base=${1:-} head=${2:-HEAD}
if [ -z "$base" ] || ! git cat-file -e "$base^{commit}" 2>/dev/null || ! git cat-file -e "$head^{commit}" 2>/dev/null; then
	echo true
	exit 0
fi
if ! files=$(git diff --name-only "$base" "$head" 2>/dev/null) || [ -z "$files" ]; then
	echo true
	exit 0
fi
while IFS= read -r f; do
	case $f in
	docs/speed.md | bench/comparison.md)
		echo true
		exit 0
		;;
	*.md | bench/baseline.json | bench/comparison.json | bench/soak.json | bench/encrypted.txt | bench/excel.txt | bench/powerpoint.txt | bench/word.txt | bench/xmlscan.txt | LICENSE | NOTICE) ;;
	*)
		echo true
		exit 0
		;;
	esac
done <<<"$files"
echo false
