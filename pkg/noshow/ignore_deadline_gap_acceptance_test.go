package noshow_test

import (
	"context"
	"runtime"
	"runtime/debug"
	"strings"
	"sync"
	"time"

	"github.com/lousy-agents/coach/pkg/noshow"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// gapContext records the longest time between two looks at the run's context, from the run's start; a spec reads it
// with longestUntilNow once the run returns. A spec builds its input first and makes the context last, so the clock
// starts with the run.
type gapContext struct {
	context.Context
	mu      *sync.Mutex
	last    *time.Time
	longest *time.Duration
}

// newGapContext collects garbage and then keeps the collector off until the spec ends, so that no mark phase, which stops
// the run for as long as a slow machine takes for it, is timed as the run's own (#1409). Then it starts the clock.
func newGapContext() gapContext {
	DeferCleanup(debug.SetGCPercent, debug.SetGCPercent(-1))
	runtime.GC()
	now := time.Now()
	return gapContext{Context: context.Background(), mu: &sync.Mutex{}, last: &now, longest: new(time.Duration)}
}

func (g gapContext) Err() error {
	g.mu.Lock()
	defer g.mu.Unlock()
	now := time.Now()
	*g.longest = max(*g.longest, now.Sub(*g.last))
	*g.last = now
	return nil
}

// longestUntilNow is the longest gap, the one from the last look until now included, so a run that stops looking and
// then works on until it returns is caught too (review round 2, R2-M1).
func (g gapContext) longestUntilNow() time.Duration {
	g.mu.Lock()
	defer g.mu.Unlock()
	return max(*g.longest, time.Since(*g.last))
}

var _ = Describe("How often a run over a large hostile .gitignore looks at its context (review rounds 4 and 5)", func() {
	DescribeTable("never goes longer than longestCheckGap between two looks",
		func(line string) {
			tree := flatIgnoreTree(line, 100)

			gap := longestGap(func(ctx context.Context) {
				_, err := noshow.Run(ctx, noshow.Input{FS: tree})
				Expect(err).NotTo(HaveOccurred())
			})

			Expect(gap).To(BeNumerically("<", longestCheckGap))
		},
		Entry("one long line of plain bytes", strings.Repeat("a", 1<<20-1)),
		Entry("one long line of ?", strings.Repeat("?", 1<<20-1)),
		Entry("one long line of stars", "x"+strings.Repeat("*", 1<<20-2)),
		Entry("a bracket of half a million [:", "x["+strings.Repeat("[:", 1<<19-3)+"x]"),
		Entry("a long chain of **/", strings.Repeat("**/", 1<<20/3-1)+"x"),
		Entry("short lines of ?", strings.Repeat("?\n", 1<<19-1)),
		Entry("short lines of *a/", strings.Repeat("*a/\n", 1<<18-1)),
	)
})

var _ = Describe("How often a run looks at its context while one long bracket compiles (review round 3; CI on PR 1408)", func() {
	It("looks at least every longestCheckGap inside a bracket of two million [:, not only once it closes", Serial, func() {
		tree := flatIgnoreTree("x["+strings.Repeat("[:", 1<<21-8)+"x]", 100)
		limits := noshow.Limits{MaxFileBytes: 4 << 20, MaxIgnoreBytes: 8 << 20}

		gap := longestGap(func(ctx context.Context) {
			_, err := noshow.Run(ctx, noshow.Input{FS: tree, Limits: limits})
			Expect(err).NotTo(HaveOccurred())
		})

		Expect(gap).To(BeNumerically("<", longestCheckGap))
	})
})
