package doctor_test

import (
	"fmt"
	"os"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// The rows are what Claude Code 2.1.358 did, observed on 2026-12-26 and 27 (docs/doctor/frontmatter-readers.md). To check a newer
// version, record its rows and see which of these fail.
var _ = Describe("which files a rule is for, as Claude Code 2.1.358 loaded it (consensus panel round 22, Q1.7)", func() {
	observed := readObservations[observedRules]("testdata/claude-code/rules-2.1.358.json")

	for i, row := range observed.Rules {
		It(fmt.Sprintf("%d %s: %q", i, row.About, row.Text), func() {
			report := runOnce(doctor.Input{FS: ruleTree(row.Text)})

			expectNoFindingIsWrong(report, row)
			expectRulePathsAsObserved(report, row)
		})
	}

	It("holds rows for each problem with paths that doctor finds in a rule (consensus panel round 25, Q4 and Q5)", func() {
		Expect(problemsOf(observed.Rules)).To(HaveLen(3+4+8), "three ways not to read paths, four to lose them, and eight patterns")
	})

	It("cannot tell for only a few of them, all with YAML aliases, a comma that starts a value or many brackets in brackets", func() {
		unsure := []string{}
		for _, row := range observed.Rules {
			if report := runOnce(doctor.Input{FS: ruleTree(row.Text)}); !report.Complete {
				unsure = append(unsure, row.Text)
				Expect(row.Text).To(MatchRegexp(`(?s)\*\w.*\*\w|(^|\n|: |- ),|\[{17}`))
			}
		}

		Expect(len(unsure)).To(BeNumerically("<", 20))
	})

	It("names the version and date it was checked on in the spec", func() {
		spec, err := os.ReadFile("../../docs/doctor/spec.md")
		Expect(err).NotTo(HaveOccurred())

		Expect(string(spec)).To(ContainSubstring("frontmatter of Claude Code " + observed.ClaudeCode + ", observed on " + observed.Observed))
	})
})
