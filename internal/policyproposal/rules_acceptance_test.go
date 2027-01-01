package policyproposal_test

import (
	"encoding/json"
	"slices"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/internal/policyproposal"
)

var _ = Describe("Deriving layer rules from an import graph", func() {
	When("one unit reaches another and is not reached back", func() {
		It("AC-1.3: proposes that the reached unit must not import the one that reaches it, and nothing else", func() {
			proposal := policyproposal.Derive([]policyproposal.File{
				source("a", "b"),
				source("b", "c"),
				source("c"),
			})

			Expect(forbidden(proposal)).To(Equal([]string{"b -> a", "c -> a", "c -> b"}))
			Expect(layerNames(proposal)).To(Equal([]string{"a", "b", "c"}))
			Expect(proposal.Layers[0].Prefixes).To(Equal([]string{"a"}))
		})
	})

	When("the units that reach others do not come in name order", func() {
		It("AC-1.3: still lists the rules by name", func() {
			proposal := policyproposal.Derive([]policyproposal.File{
				source("a", "b"),
				source("b"),
				source("c", "a"),
			})

			Expect(forbidden(proposal)).To(Equal([]string{"a -> c", "b -> a", "b -> c"}))
		})
	})

	When("two units reach each other", func() {
		It("AC-1.4: proposes no rule between them and reports the pair as a cycle", func() {
			proposal := policyproposal.Derive([]policyproposal.File{
				source("a", "b"),
				source("b", "c"),
				source("c", "a"),
			})

			Expect(proposal.Rules).To(BeEmpty())
			Expect(proposal.Layers).To(BeEmpty())
			Expect(proposal.Cycles.Count).To(Equal(3))
			Expect(proposal.Cycles.Sample).To(Equal([][2]string{{"a", "b"}, {"a", "c"}, {"b", "c"}}))
			Expect(proposal.Unrelated.Count).To(BeZero())
		})
	})

	When("neither of two units reaches the other", func() {
		It("AC-1.4: proposes no rule between them, counts every such pair and samples five", func() {
			proposal := policyproposal.Derive([]policyproposal.File{
				source("a"), source("b"), source("c"), source("d"),
			})

			Expect(proposal.Rules).To(BeEmpty())
			Expect(proposal.Cycles.Count).To(BeZero())
			Expect(proposal.Unrelated.Count).To(Equal(6))
			Expect(proposal.Unrelated.Sample).To(Equal([][2]string{{"a", "b"}, {"a", "c"}, {"a", "d"}, {"b", "c"}, {"b", "d"}}))
		})
	})

	When("a rule is proposed", func() {
		It("AC-1.5: gives the shortest import chain that supports it, not a longer one that sorts first", func() {
			proposal := policyproposal.Derive([]policyproposal.File{
				source("start", "aaa", "mid"),
				source("aaa", "bbb"),
				source("bbb", "end"),
				source("mid", "end"),
				source("end"),
			})

			Expect(ruleBetween(proposal, "end", "start").Chain).To(Equal([]string{"start", "mid", "end"}))
		})

		It("AC-1.5: takes the lexically first of equal chains, comparing unit by unit", func() {
			proposal := policyproposal.Derive([]policyproposal.File{
				source("start", "x", "w"),
				source("w", "z"),
				source("x", "y"),
				source("z", "end"),
				source("y", "end"),
				source("end"),
			})

			Expect(ruleBetween(proposal, "end", "start").Chain).To(Equal([]string{"start", "w", "z", "end"}))
		})
	})

	When("a step of a rule's chain holds exactly one import statement", func() {
		It("AC-1.9: marks the rule weak", func() {
			proposal := policyproposal.Derive([]policyproposal.File{
				source("a", "b", "b"),
				source("b", "c"),
				source("c"),
			})

			Expect(ruleBetween(proposal, "b", "a").Weak).To(BeFalse(), "two statements import b from a")
			Expect(ruleBetween(proposal, "c", "b").Weak).To(BeTrue(), "one statement imports c from b")
			Expect(ruleBetween(proposal, "c", "a").Weak).To(BeTrue(), "the second step of a -> b -> c is one statement")
		})

		It("AC-1.9: counts the statements of every file in the unit", func() {
			proposal := policyproposal.Derive([]policyproposal.File{
				source("a", "b"),
				source("a/sub", "b"),
				source("b"),
			})

			Expect(ruleBetween(proposal, "b", "a").Chain).To(Equal([]string{"a", "b"}))
			Expect(ruleBetween(proposal, "b", "a").Weak).To(BeFalse())
		})
	})

	When("the graph has route handlers that import a database package", func() {
		It("AC-1.6: writes no required_layer key in the proposed policy", func() {
			proposal := policyproposal.Derive([]policyproposal.File{
				source("internal/handlers", "internal/usecases", "internal/database"),
				source("internal/usecases", "internal/database"),
				source("internal/database"),
			})

			encoded, err := json.Marshal(proposal.Policy([]string{"."}))

			Expect(err).NotTo(HaveOccurred())
			Expect(encoded).To(MatchJSON(`{
				"schema_version": "1",
				"roots": ["."],
				"layers": [
					{"name": "internal-database", "prefixes": ["internal/database"]},
					{"name": "internal-handlers", "prefixes": ["internal/handlers"]},
					{"name": "internal-usecases", "prefixes": ["internal/usecases"]}
				],
				"forbidden_imports": [
					{"from": "internal-database", "to": "internal-handlers"},
					{"from": "internal-database", "to": "internal-usecases"},
					{"from": "internal-usecases", "to": "internal-handlers"}
				]
			}`))
		})
	})

	When("the same files arrive in another order", func() {
		It("proposes the same thing", func() {
			files := []policyproposal.File{
				source("a", "b", "c"),
				source("b", "d"),
				source("c", "d"),
				source("d"),
				source("e"),
			}
			reversed := slices.Clone(files)
			slices.Reverse(reversed)

			Expect(forbidden(policyproposal.Derive(files))).To(HaveLen(5))
			Expect(policyproposal.Derive(reversed)).To(Equal(policyproposal.Derive(files)))
		})
	})
})
