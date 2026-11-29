package main_test

import (
	"fmt"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// An expected finding may carry a count: the exact number of signals coach reports for its rule, path and subject. With
// no count it means one or more, as it always has, so a fixture written before the count existed passes as it did.
var _ = Describe("coach-eval antipatterns: the count of an expected finding", func() {
	var fixtures string

	BeforeEach(func() { fixtures = GinkgoT().TempDir() })

	const subject = "Reset:c"
	signal := "state.hidden_input_mutation|orders/reset.go|" + subject

	// expectWith is a covered fixture that expects the signal, with the count written as the argument says ("" for none).
	expectWith := func(count string) string {
		entry := `{"rule_id":"state.hidden_input_mutation","path":"orders/reset.go","subject":"` + subject + `"` + count + `,"basis":"#981"}`
		return `{"id":"reset","name":"Reset","source":"Meyer","seed":"none","status":"covered","expect":{"bad":[` + entry + `],"good":"none"}}`
	}
	signals := func(n int) []string {
		reported := make([]string, n)
		for i := range reported {
			reported[i] = signal
		}
		return reported
	}
	run := func(expect string, reported int) generateOutcome {
		writeFixture(fixtures, "reset", expect, variantFiles(reportOf(signals(reported)...), nil), variantFiles(reportOf(), nil))
		return runAntipatterns(fixtures, cannedCoach())
	}

	DescribeTable("passes when the count is met, or when there is none and the finding is reported at all",
		func(count string, reported int) {
			outcome := run(expectWith(count), reported)

			Expect(outcome.exitCode).To(Equal(0), outcome.stderr)
		},
		Entry("no count, one signal", "", 1),
		Entry("no count, three signals: one or more, as before the count existed", "", 3),
		Entry("a count of one, one signal", `,"count":1`, 1),
		Entry("a count of three, three signals", `,"count":3`, 3),
	)

	DescribeTable("exits 1 and names the finding, the count and the number reported when the count is not met",
		func(count string, reported, want int) {
			outcome := run(expectWith(count), reported)

			Expect(outcome.exitCode).To(Equal(1), outcome.stderr)
			Expect(outcome.stderr).To(ContainSubstring(subject))
			Expect(outcome.stderr).To(ContainSubstring(fmt.Sprintf("expected %d, got %d", want, reported)))
		},
		Entry("one expected, three reported", `,"count":1`, 3, 1),
		Entry("three expected, one reported", `,"count":3`, 1, 3),
		Entry("two expected, none reported", `,"count":2`, 0, 2),
	)

	DescribeTable("exits 2 and names the fixture when the count cannot be met by any scan",
		func(count string) {
			outcome := run(expectWith(count), 1)

			Expect(outcome.exitCode).To(Equal(2), outcome.stderr)
			Expect(outcome.stderr).To(ContainSubstring("reset"))
			Expect(outcome.stderr).To(ContainSubstring("count"))
		},
		Entry("zero: a finding that must not appear is written as none", `,"count":0`),
		Entry("negative", `,"count":-1`),
	)

	It("exits 2 when the count that cannot be met is on the good variant's list", func() {
		goodWithCount := strings.Replace(expectWith(""), `"good":"none"`, `"good":[{"rule_id":"state.hidden_input_mutation","path":"orders/reset.go","subject":"Other:c","count":0,"basis":"#981"}]`, 1)

		outcome := run(goodWithCount, 1)

		Expect(outcome.exitCode).To(Equal(2), outcome.stderr)
		Expect(outcome.stderr).To(ContainSubstring("Other:c"))
	})
})
