package latency_test

import (
	"fmt"
	"math"
	"slices"
)

// slowdownLimit is how many times as slow as on the commit before a call's median may be. The same code came to between
// 0.91 and 1.08 times in 756 comparisons on GitHub's runners (#1376).
const slowdownLimit = 1.5

// comparison is one call's times on the commit before and on head, from the same machine.
type comparison struct {
	call       string
	base, head sample
}

func (c comparison) times() float64 {
	return float64(c.head.percentile(50)) / float64(c.base.percentile(50))
}

// mayTake is how many times as slow the call may be.
func (c comparison) mayTake(accepted []acceptedSlowdown) float64 {
	for _, a := range accepted {
		if a.Call == c.call {
			return a.Times
		}
	}
	return slowdownLimit
}

func (c comparison) isTooSlow(accepted []acceptedSlowdown) bool {
	return float64(c.head.percentile(50)) > c.mayTake(accepted)*float64(c.base.percentile(50))
}

func (c comparison) String() string {
	return fmt.Sprintf("median %.2f ms, %.2f times the %.2f ms", milliseconds(c.head.percentile(50)), c.times(), milliseconds(c.base.percentile(50)))
}

// entry is what accepts the slowdown, once its reason is filled in. It leaves room for the next runner to measure a little
// more, and differs from the entries that are in the file, because one that is on the commit before counts no longer.
func (c comparison) entry(inFile []acceptedSlowdown) string {
	tenths := math.Ceil(c.times() * 12)
	for slices.ContainsFunc(inFile, func(a acceptedSlowdown) bool { return a.Call == c.call && a.Times == tenths/10 }) {
		tenths++
	}
	return fmt.Sprintf("{%q: %q, %q: %.1f, %q: %q}", "call", c.call, "times", tenths/10, "reason", reasonToFill)
}

func (c comparison) whatToDo(inFile []acceptedSlowdown) string {
	return "Time it again here with mise run noshow-latency-compare. If the change needs the time, accept it in this change with an entry in " +
		latencyPackage + "/" + acceptedSlowdownsFile + ":\n  " + c.entry(inFile)
}
