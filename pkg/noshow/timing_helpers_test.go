package noshow_test

import (
	"context"
	"time"
)

// timingRuns is how many runs a timing spec may take to come in under its limit.
const timingRuns = 3

// leastUnder measures until a figure is under limit, at most timingRuns times, and returns the least one. A machine
// that stalls adds to one run and not to the next, while time the run's own code takes is in every one (#1503).
func leastUnder(limit time.Duration, measure func() time.Duration) time.Duration {
	least := measure()
	for run := 1; run < timingRuns && least >= limit; run++ {
		least = min(least, measure())
	}
	return least
}

// longestGap is the longest time run spends between two looks at the context it is given. Each check is made after
// every run, outside the time measured, so the result of a run that is timed again is still checked.
func longestGap(run func(ctx context.Context), checks ...func()) time.Duration {
	return leastUnder(longestCheckGap, func() time.Duration {
		ctx := newGapContext()
		run(ctx)
		gap := ctx.longestUntilNow()
		runEach(checks)
		return gap
	})
}

// runTime is how long run takes, for a spec that wants it under limit. It makes each check as longestGap does.
func runTime(limit time.Duration, run func(), checks ...func()) time.Duration {
	return leastUnder(limit, func() time.Duration {
		start := time.Now()
		run()
		took := time.Since(start)
		runEach(checks)
		return took
	})
}

func runEach(checks []func()) {
	for _, check := range checks {
		check()
	}
}
