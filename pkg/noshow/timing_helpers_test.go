package noshow_test

import (
	"context"
	"time"
)

// leastUnder takes the figure of one run.
func leastUnder(_ time.Duration, measure func() time.Duration) time.Duration {
	return measure()
}

// longestGap is the longest time run spends between two looks at the context it is given.
func longestGap(run func(ctx context.Context)) time.Duration {
	return leastUnder(longestCheckGap, func() time.Duration {
		ctx := newGapContext()
		run(ctx)
		return ctx.longestUntilNow()
	})
}

// runTime is how long run takes, for a spec that wants it under limit.
func runTime(limit time.Duration, run func()) time.Duration {
	return leastUnder(limit, func() time.Duration {
		start := time.Now()
		run()
		return time.Since(start)
	})
}
