package policyproposal_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/internal/policyproposal"
)

var _ = Describe("Deriving layer rules where code outside every unit carries an import path", func() {
	DescribeTable("AC-1.3, AC-1.4: proposes no rule against a unit that the other one reaches through such code, and counts the pair as a cycle",
		func(through string) {
			proposal := policyproposal.Derive([]policyproposal.File{
				source("a", through),
				source(through, "b"),
				source("b", "a"),
			})

			Expect(proposal.Rules).To(BeEmpty())
			Expect(proposal.Cycles.Count).To(Equal(1))
			Expect(proposal.Cycles.Sample).To(Equal([][2]string{{"a", "b"}}))
			Expect(proposal.Unrelated.Count).To(BeZero())
		},
		Entry("the root package", "."),
		Entry("a bare container directory", "internal"),
		Entry("a left-out top-level directory", "gen"),
		Entry("a test support directory inside the unit", "a/mocks"),
	)

	It("AC-1.3, AC-1.4: counts importing a unit's test support code from outside every unit as reaching that unit", func() {
		proposal := policyproposal.Derive([]policyproposal.File{
			source("a", "."), source(".", "b/mocks"),
			source("b", "a"),
		})

		Expect(proposal.Rules).To(BeEmpty())
		Expect(proposal.Cycles.Count).To(Equal(1))
	})

	It("AC-1.3, AC-1.4: counts a pair as a cycle where both directions run through such code", func() {
		proposal := policyproposal.Derive([]policyproposal.File{
			source("a", "."), source(".", "b"),
			source("b", "internal"), source("internal", "a"),
		})

		Expect(proposal.Rules).To(BeEmpty())
		Expect(proposal.Cycles.Count).To(Equal(1))
		Expect(proposal.Unrelated.Count).To(BeZero())
	})

	It("AC-1.3: proposes no new rule from a path that runs only through such code", func() {
		proposal := policyproposal.Derive([]policyproposal.File{
			source("a", "."), source(".", "b"), source("b"),
		})

		Expect(proposal.Rules).To(BeEmpty())
		Expect(proposal.Cycles.Count).To(BeZero())
		Expect(proposal.Unrelated.Count).To(Equal(1))
	})

	It("AC-1.3: keeps the rule where nothing imports the test support code that reaches back", func() {
		proposal := policyproposal.Derive([]policyproposal.File{
			source("a"),
			source("a/mocks", "b"),
			source("b", "a"),
		})

		Expect(forbidden(proposal)).To(Equal([]string{"a -> b"}))
	})
})
