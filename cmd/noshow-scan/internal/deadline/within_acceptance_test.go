package deadline_test

import (
	"context"
	"time"

	"github.com/lousy-agents/coach/cmd/noshow-scan/internal/deadline"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("work under a deadline", func() {
	It("returns what the work returns when it ends in time", func() {
		Expect(deadline.Within(context.Background(), func() (int, error) { return 7, nil })).To(Equal(7))
	})

	It("gives up at the deadline on work that never returns, as a blocked file system call would not", func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
		defer cancel()
		blocked := make(chan struct{})
		DeferCleanup(func() { close(blocked) })
		done := make(chan error, 1)

		go func() {
			_, err := deadline.Within(ctx, func() (int, error) { <-blocked; return 7, nil })
			done <- err
		}()

		Eventually(done, time.Second).Should(Receive(MatchError(context.DeadlineExceeded)))
	})

	It("gives no result that arrives after the deadline", func() {
		ctx, cancel := context.WithCancel(context.Background())

		got, err := deadline.Within(ctx, func() (int, error) { cancel(); return 7, nil })

		Expect(err).To(MatchError(context.Canceled))
		Expect(got).To(BeZero())
	})
})
