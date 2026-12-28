package noshow_test

import (
	"context"
	"strings"

	"github.com/lousy-agents/coach/pkg/noshow"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("what one offer of folders to the readers of ParallelReads takes", func() {
	const plenty = 200_000_000
	patterns := func(count int) string { return strings.Repeat("other-name/\n", count) }

	It("offers every folder that no pattern leaves out, but none once the context has ended", func() {
		ended, cancel := context.WithCancel(context.Background())
		cancel()

		offered, _ := noshow.OfferAhead(context.Background(), plenty, 5, noshow.IgnoreInput{}, patterns(1))
		afterwards, _ := noshow.OfferAhead(ended, plenty, 5, noshow.IgnoreInput{}, patterns(1))

		Expect(offered).To(Equal(5))
		Expect(afterwards).To(BeZero())
	})

	It("still offers folders under 4,000 patterns, the number that Input.ParallelReads gives", func() {
		offered, _ := noshow.OfferAhead(context.Background(), plenty, 100, noshow.IgnoreInput{}, patterns(4_000))

		Expect(offered).To(Equal(100))
	})

	DescribeTable("spends next to nothing where the walk has to decide every folder itself",
		func(most int, in noshow.IgnoreInput, gitignores ...string) {
			offered, steps := noshow.OfferAhead(context.Background(), plenty, 100, in, gitignores...)

			Expect(offered).To(BeZero())
			Expect(steps).To(BeNumerically("<=", most))
		},
		Entry("since a .gitignore has more patterns than it tries for one", 0, noshow.IgnoreInput{}, patterns(5_000)),
		// Any three of the four sources have fewer than it tries.
		Entry("since two .gitignore files, .git/info/exclude and the global excludes have more together", 0,
			noshow.IgnoreInput{InfoExclude: []byte(patterns(1_100)), GlobalExcludes: []byte(patterns(1_100))}, patterns(1_100), patterns(1_100)),
		Entry("since the patterns take more steps than it spends on one", 5_000, noshow.IgnoreInput{}, strings.Repeat("*0*0*0*x*0*\n", 2_000)),
	)

	It("leaves most of the steps to offers made at the same time", func() {
		_, steps := noshow.OfferAhead(context.Background(), 100_000, 1_000, noshow.IgnoreInput{}, patterns(1_000))

		Expect(steps).To(BeNumerically("~", 25_000, 2_000))
	})
})
