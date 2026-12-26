package doctor_test

import (
	"fmt"
	"os"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// The rows are what Claude Code 2.1.358 did, observed on 2026-12-26 (docs/doctor/frontmatter-readers.md). To check a newer
// version, record its rows and see which of these fail.
var _ = Describe("which files a rule is for, as Claude Code 2.1.358 loaded it (consensus panel round 22, Q1.7)", func() {
	observed := readObservations[observedRules]("testdata/claude-code/rules-2.1.358.json")

	for i, row := range observed.Rules {
		It(fmt.Sprintf("%d %s: %q", i, row.About, row.Text), func() {
			report := runOnce(doctor.Input{FS: ruleTree(row.Text)})

			if row.Always {
				Expect(report.Facts.RulePaths).To(BeEmpty())
				return
			}
			if !report.Complete {
				Expect(report.IncompleteCauses).To(ContainElement(HaveField("Code", doctor.NoticeFrontmatterUnparsed)), "doctor says that it cannot tell")
				Expect(report.Facts.RulePaths).To(BeEmpty())
				return
			}
			Expect(report.Facts.RulePaths).To(HaveLen(1))
			Expect(matchedBy(report.Facts.RulePaths[0].Values, row.Files)).To(Equal(row.Matched))
		})
	}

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
