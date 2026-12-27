package latency_test

import (
	"fmt"
	"runtime"
	"slices"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// budget is how long a call may take, as section 6 of doctor's plan sets it (#1363).
type budget struct {
	p50, p95 time.Duration
	// ceiling is the limit where one and a half times the p95 is not it.
	ceiling time.Duration
	// secondSet is for a call that is over within a few milliseconds, where one stall of the runner is much of its time. A
	// miss then counts only when 20 more runs miss too.
	secondSet bool
}

var (
	editBudget     = budget{p50: 2 * time.Millisecond, p95: 5 * time.Millisecond, secondSet: true}
	fullScanBudget = budget{p50: 50 * time.Millisecond, p95: 100 * time.Millisecond}
	// A known miss: 850 ms is 1.25 times the slowest p95 on GitHub's runners, and keeps the scan from getting slower. #1509
	// makes it faster and takes the ceiling out, which leaves the usual limit of 450 ms.
	largeFullScanBudget = budget{p50: 200 * time.Millisecond, p95: 300 * time.Millisecond, ceiling: 850 * time.Millisecond}
	// A hook's process may take 5 ms more than the check it makes, to start and to end.
	hookBudget = budget{p50: editBudget.p50 + 5*time.Millisecond, p95: editBudget.p95 + 5*time.Millisecond, ceiling: editBudget.p95 + 5*time.Millisecond, secondSet: true}
)

// limit is where the check fails: half as much again as the budget, since a shared runner is no quiet machine.
func (b budget) limit() time.Duration {
	if b.ceiling > 0 {
		return b.ceiling
	}
	return b.p95 * 3 / 2
}

func (b budget) String() string {
	return fmt.Sprintf("budget p50 %.0f ms, p95 %.0f ms, and the p95 fails above %.1f ms", milliseconds(b.p50), milliseconds(b.p95), milliseconds(b.limit()))
}

// timedRuns is how many runs one verdict rests on. With 20, the p95 is the second slowest, so one stall of the runner
// decides nothing.
const timedRuns = 20

type sample []time.Duration

func (s sample) percentile(p int) time.Duration {
	sorted := slices.Sorted(slices.Values(s))
	rank := (len(sorted)*p + 99) / 100
	return sorted[rank-1]
}

func (s sample) isWithin(limit time.Duration) bool { return s.percentile(95) <= limit }

func (s sample) String() string {
	return fmt.Sprintf("p50 %.2f ms, p95 %.2f ms, slowest %.2f ms", milliseconds(s.percentile(50)), milliseconds(s.percentile(95)), milliseconds(slices.Max(s)))
}

func milliseconds(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

// timed makes a call as many times as runs says. Each starts with nothing to collect, so that no run pays for the garbage
// of the one before.
func timed(runs int, call func() error) (sample, error) {
	return timedOver(runs, 1, call)
}

// timedOver is timed for a call that is times as slow: each time is the sum of so many runs. They are not made in one go,
// because a very fast call is slowest right after a collection, and the runs after the first would hardly show.
func timedOver(runs, times int, call func() error) (sample, error) {
	taken := make(sample, runs)
	for run := range runs * times {
		runtime.GC()
		start := time.Now()
		if err := call(); err != nil {
			return nil, err
		}
		taken[run/times] += time.Since(start)
	}
	return taken, nil
}

// timedPairs times two runs in a row, timedRuns times, and gives the first of each pair and the second.
func timedPairs(call func() error) (firsts, seconds sample) {
	GinkgoHelper()
	for range timedRuns {
		runtime.GC()
		start := time.Now()
		Expect(call()).To(Succeed())
		between := time.Now()
		Expect(call()).To(Succeed())
		firsts, seconds = append(firsts, between.Sub(start)), append(seconds, time.Since(between))
	}
	return firsts, seconds
}
