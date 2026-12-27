// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastooxml_test

import (
	"testing"
	"time"
)

// costFloor: a hostile input read in less than this, at its full size,
// passes however its time compares: times this short are mostly noise.
const costFloor = 20 * time.Millisecond

// costsAtMost fails the test if worst takes more than k times as long as
// ref. The two are timed in turn and the best time of each counts, of at
// least three rounds and, where that is over k, of up to ten: a busy
// machine can only make a round slower, so that more rounds come closer to
// the work itself, and work that is over k times stays over it in all of
// them. Each time is of as many runs as take
// 25 ms, so that a coarse clock (Windows') does not decide it. What is bounded is the work, not the
// seconds. ref is an ordinary input of the same size, or the same input at
// a quarter of the size, in which case a k of 8 says the cost is linear
// (4 times the work for 4 times the input) and not quadratic (16 times).
// A hang is still caught, by a limit of minutes.
func costsAtMost(t *testing.T, k float64, what string, ref, worst func()) {
	t.Helper()
	var bestRef, bestWorst time.Duration
	over := func() bool { return bestWorst > costFloor && float64(bestWorst) > k*float64(bestRef) }
	within(t, 5*time.Minute, what, func() {
		for i := 0; i < 3 || i < 10 && over(); i++ {
			if d := timed(ref); i == 0 || d < bestRef {
				bestRef = d
			}
			if d := timed(worst); i == 0 || d < bestWorst {
				bestWorst = d
			}
		}
	})
	t.Logf("%s: %v, %.1f times the reference (%v)", what, bestWorst.Round(time.Millisecond), float64(bestWorst)/float64(bestRef), bestRef.Round(time.Millisecond))
	if over() {
		t.Errorf("%s: %v, %.1f times as long as the reference (%v); at most %g times", what, bestWorst.Round(time.Millisecond), float64(bestWorst)/float64(bestRef), bestRef.Round(time.Millisecond), k)
	}
}

// timed returns the time f takes, as the mean of as many runs as take
// 25 ms.
func timed(f func()) time.Duration {
	f() // untimed, so that each side's memory is as warm as the other's
	start, n := time.Now(), 0
	for n == 0 || time.Since(start) < 25*time.Millisecond {
		f()
		n++
	}
	return time.Since(start) / time.Duration(n)
}
