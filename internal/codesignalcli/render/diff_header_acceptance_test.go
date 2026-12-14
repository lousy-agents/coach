package render

import (
	"strings"

	"github.com/lousy-agents/coach/internal/codesignalcli/sourcescope"
	"github.com/lousy-agents/coach/pkg/codesignal"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("RenderText diff header names the comparison", func() {
	const (
		head = "1111111111111111111111111111111111111111"
		base = "2222222222222222222222222222222222222222"
	)

	When("a --base report carries a head revision and a resolved merge base", func() {
		It("states the comparison, and says the base is the merge base because the requested ref is not carried", func() {
			text := ReportText(&codesignal.Report{
				Scope:   codesignal.Scope{AppliedScope: "production", Revision: head, Base: base},
				Summary: codesignal.Summary{FilesAnalyzed: 1},
			})

			Expect(text).To(ContainSubstring("comparing " + base + " (merge base) to " + head + "\n"))
		})
	})

	When("a baseline report carries a revision", func() {
		It("does not print a comparison line", func() {
			text := ReportText(&codesignal.Report{
				Scope: codesignal.Scope{Baseline: true, Revision: head},
			})

			Expect(text).NotTo(ContainSubstring("comparing "))
		})
	})

	When("a diff report carries no merge base", func() {
		It("does not claim a comparison", func() {
			text := ReportText(&codesignal.Report{
				Scope:   codesignal.Scope{AppliedScope: "production", Revision: head},
				Summary: codesignal.Summary{FilesAnalyzed: 1},
			})

			Expect(text).NotTo(ContainSubstring("comparing "))
		})
	})

	When("scope filtering excluded files", func() {
		It("says what the filtered count counts", func() {
			text := ReportText(&codesignal.Report{
				Scope:   codesignal.Scope{AppliedScope: "production", Revision: head, Base: base},
				Summary: codesignal.Summary{FilesAnalyzed: 12},
				Coverage: &codesignal.Coverage{
					Excluded: []codesignal.CoverageGroup{{Reason: sourcescope.TestOnly, Language: "go", Count: 2}},
				},
			})

			Expect(strings.Split(text, "\n")).To(ContainElement("filtered: 2 files were excluded by scope and not analyzed; they are itemised under Coverage below"))
		})
	})

	When("scope filtering excluded no files", func() {
		It("prints no explanation of the filtered count", func() {
			text := ReportText(&codesignal.Report{
				Scope:   codesignal.Scope{AppliedScope: "production", Revision: head, Base: base},
				Summary: codesignal.Summary{FilesAnalyzed: 12},
			})

			Expect(text).NotTo(ContainSubstring("excluded by scope"))
		})
	})
})
