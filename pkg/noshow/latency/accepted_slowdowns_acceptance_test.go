package latency_test

import (
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("a slowdown that a change needs", func() {
	calls := []timedCall{{name: "a full scan"}, {name: "a pending edit"}}
	scan := acceptedSlowdown{Call: "a full scan", Times: 2, Reason: "#1: reads more"}

	It("is accepted in a file whose entries all count", func() {
		accepted, err := readAcceptedSlowdowns(acceptedSlowdownsFile)
		Expect(err).NotTo(HaveOccurred())

		Expect(problemsWith(accepted, budgetedCalls())).To(BeEmpty())
	})

	It("needs the call, how many times as slow it may be, and the reason", func() {
		Expect(parseAcceptedSlowdowns([]byte(`[{"call": "a full scan", "times": 2, "reason": "#1: reads more"}]`))).To(Equal([]acceptedSlowdown{scan}))
		Expect(problemsWith([]acceptedSlowdown{scan}, calls)).To(BeEmpty())
	})

	DescribeTable("is refused in an entry that could do nothing or says too little", func(problem string, accepted ...acceptedSlowdown) {
		Expect(problemsWith(accepted, calls)).To(ConsistOf(ContainSubstring(problem)))
	},
		Entry("for a call that nothing times", `"a scan" is not a call`, acceptedSlowdown{Call: "a scan", Times: 2, Reason: "#1"}),
		Entry("for no more than every change may cost", "more than 1.5", acceptedSlowdown{Call: "a full scan", Times: 1.5, Reason: "#1"}),
		Entry("for more than any change should cost", "at most 10", acceptedSlowdown{Call: "a full scan", Times: 1e9, Reason: "#1"}),
		Entry("with the reason that the failure prints", "placeholder", acceptedSlowdown{Call: "a full scan", Times: 2, Reason: reasonToFill}),
		Entry("with no reason", "no reason", acceptedSlowdown{Call: "a full scan", Times: 2, Reason: " "}),
		Entry("twice for one call", "two entries", scan, acceptedSlowdown{Call: "a full scan", Times: 3, Reason: "#2"}),
	)

	DescribeTable("is refused in a file that is not a list of entries", func(text string) {
		_, err := parseAcceptedSlowdowns([]byte(text))
		Expect(err).To(MatchError(ContainSubstring(acceptedSlowdownsFile)))
	},
		Entry("with a misspelt field", `[{"call": "a full scan", "time": 2, "reason": "#1"}]`),
		Entry("with a second list", `[] []`),
		Entry("with no JSON", ``),
	)

	It("counts in the change that adds the entry, and not in the next", func() {
		earlier := acceptedSlowdown{Call: "a pending edit", Times: 2, Reason: "#0"}
		corrected := acceptedSlowdown{Call: "a pending edit", Times: 2, Reason: "#0: reads more"}
		again := acceptedSlowdown{Call: "a pending edit", Times: 2.1, Reason: "#2"}

		Expect(newlyAccepted([]acceptedSlowdown{earlier, scan}, []acceptedSlowdown{earlier})).To(ConsistOf(scan))
		Expect(newlyAccepted([]acceptedSlowdown{corrected}, []acceptedSlowdown{earlier})).To(BeEmpty(), "a better reason accepts nothing new")
		Expect(newlyAccepted([]acceptedSlowdown{again}, []acceptedSlowdown{earlier})).To(ConsistOf(again))
	})

	It("counts by what the files of both commits hold", func() {
		folder := func(text string) string {
			dir := GinkgoT().TempDir()
			if text != "" {
				Expect(os.WriteFile(filepath.Join(dir, acceptedSlowdownsFile), []byte(text), 0o644)).To(Succeed())
			}
			return dir
		}
		const earlier = `{"call": "a pending edit", "times": 2, "reason": "#0"}`
		head := folder(`[` + earlier + `, {"call": "a full scan", "times": 2, "reason": "#1: reads more"}]`)

		Expect(acceptedOnlyIn(head, folder(`[`+earlier+`]`))).To(ConsistOf(scan))
		Expect(acceptedOnlyIn(head, head)).To(BeEmpty())
		Expect(acceptedOnlyIn(head, folder(""))).To(HaveLen(2), "the commit before has no such file yet")
	})
})
