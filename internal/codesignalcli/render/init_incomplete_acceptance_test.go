package render_test

import (
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/internal/codesignalcli/render"
	"github.com/lousy-agents/coach/internal/policyproposal"
)

var _ = Describe("the --init report where the check of a proposed policy is incomplete", func() {
	It("AC-3.3: prints each cause before the rule count and does not report zero rule breaks", func() {
		var out strings.Builder

		err := render.InitText(&out, policyproposal.Outcome{
			Status:       policyproposal.StatusProposed,
			Language:     "go",
			PolicyPath:   ".lousy-agents/coach.json",
			Policy:       &policyproposal.Policy{},
			Rules:        []policyproposal.Rule{{From: "store", To: "httpapi", Chain: []string{"httpapi", "store"}}},
			Verification: &policyproposal.Verification{Causes: []string{"first cause", "second cause"}},
		})

		Expect(err).NotTo(HaveOccurred())
		rules := strings.Index(out.String(), "Proposed: ")
		for _, cause := range []string{"Incomplete: first cause", "Incomplete: second cause"} {
			Expect(strings.Index(out.String(), cause)).To(And(BeNumerically(">=", 0), BeNumerically("<", rules)))
		}
		Expect(out.String()).NotTo(ContainSubstring("Rule breaks at this commit"))
	})
})
