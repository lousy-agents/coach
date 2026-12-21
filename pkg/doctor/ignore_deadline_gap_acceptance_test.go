package doctor_test

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// gapContext records the longest time between two looks at the run's context, from the run's start.
type gapContext struct {
	context.Context
	mu      *sync.Mutex
	last    *time.Time
	longest *time.Duration
}

func newGapContext() gapContext {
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

// longestCheckGap is the most time a run may spend between two looks at its context: generous for a loaded CI
// machine under the race detector, and far below the hundreds of milliseconds an uncounted compile cost (review round
// 4, R4-M1; review round 5, R5-L3).
const longestCheckGap = 100 * time.Millisecond

var _ = Describe("How often a run over a large hostile .gitignore looks at its context (review rounds 4 and 5)", func() {
	DescribeTable("never goes longer than longestCheckGap between two looks",
		func(line string) {
			ctx := newGapContext()

			_, err := doctor.Run(ctx, doctor.Input{FS: flatIgnoreTree(line, 100)})

			Expect(err).NotTo(HaveOccurred())
			Expect(*ctx.longest).To(BeNumerically("<", longestCheckGap))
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
