// Package perf holds the one wall-clock budget assertion tests are allowed to
// make. The spec's performance scenarios pin budgets of the uninstrumented
// binary; under a race-instrumented build the detector's slowdown makes
// wall-clock a measure of instrumentation, not of the code, so Within stands
// down there and the plain test job remains the place every budget is
// asserted. Only imported from _test.go files.
package perf

import (
	"testing"
	"time"
)

// maxAttempts bounds how many times Within samples fn before declaring the
// budget blown.
const maxAttempts = 5

// Within runs fn and asserts it finished inside budget. In a race-instrumented
// build the elapsed time is logged and the assertion is skipped.
//
// Samples on a shared, concurrently-loaded test runner can overshoot the
// budget from scheduling contention alone rather than from the code being
// slow, and contention can outlast a single retry. An overshoot is therefore
// re-sampled up to maxAttempts times in total and the assertion passes if any
// sample meets the budget (best-of-N): a transient outlier is ignored, while
// code that is genuinely over budget misses on every sample and still fails.
func Within(t *testing.T, budget time.Duration, fn func()) {
	t.Helper()
	best := measure(fn)
	if RaceEnabled {
		t.Logf("perf: %s elapsed (budget %s) — not asserted under the race detector", best, budget)
		return
	}
	samples := []time.Duration{best}
	for len(samples) < maxAttempts && best > budget {
		elapsed := measure(fn)
		samples = append(samples, elapsed)
		best = min(best, elapsed)
	}
	if best > budget {
		t.Fatalf("perf: want completion under %s, best of %d samples took %s (samples %v)", budget, len(samples), best, samples)
	}
}

func measure(fn func()) time.Duration {
	start := time.Now()
	fn()
	return time.Since(start)
}
