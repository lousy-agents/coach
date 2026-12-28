package doctor_test

import (
	"context"
	"strings"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("what one offer of folders to the readers of ParallelReads takes", func() {
	const plenty = 200_000_000

	It("offers every folder that no pattern leaves out, but none once the context has ended", func() {
		ended, cancel := context.WithCancel(context.Background())
		cancel()

		offered, _ := doctor.OfferAhead(context.Background(), plenty, 5, "other-name/\n")
		afterwards, _ := doctor.OfferAhead(ended, plenty, 5, "other-name/\n")

		Expect(offered).To(Equal(5))
		Expect(afterwards).To(BeZero())
	})

	DescribeTable("spends next to nothing where the walk has to decide every folder itself",
		func(patterns string, most int) {
			offered, steps := doctor.OfferAhead(context.Background(), plenty, 100, patterns)

			Expect(offered).To(BeZero())
			Expect(steps).To(BeNumerically("<=", most))
		},
		Entry("since there are more patterns than it tries for one", strings.Repeat("other-name/\n", 5_000), 0),
		Entry("since the patterns take more steps than it spends on one", strings.Repeat("*0*0*0*x*0*\n", 2_000), 5_000),
	)

	It("leaves most of the steps to offers made at the same time", func() {
		_, steps := doctor.OfferAhead(context.Background(), 100_000, 1_000, strings.Repeat("other-name/\n", 1_000))

		Expect(steps).To(BeNumerically("~", 25_000, 2_000))
	})
})
