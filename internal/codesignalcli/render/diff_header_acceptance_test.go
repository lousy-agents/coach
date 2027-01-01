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
		It("names the merge base, the requested ref it was found from, and the head", func() {
			text := ReportText(&codesignal.Report{
				Scope:   codesignal.Scope{AppliedScope: "production", Revision: head, Base: base, BaseRef: "origin/main"},
				Summary: codesignal.Summary{FilesAnalyzed: 1},
			})

			Expect(strings.Split(text, "\n")).To(ContainElement("comparing merge base " + base + " of origin/main with " + head))
		})

		It("still names the merge base and head when the requested ref is not carried", func() {
			text := ReportText(&codesignal.Report{
				Scope:   codesignal.Scope{AppliedScope: "production", Revision: head, Base: base},
				Summary: codesignal.Summary{FilesAnalyzed: 1},
			})

			Expect(strings.Split(text, "\n")).To(ContainElement("comparing merge base " + base + " with " + head))
		})
	})

	When("a report carries a merge base but no head revision", func() {
		It("does not claim a comparison", func() {
			text := ReportText(&codesignal.Report{
				Scope:   codesignal.Scope{AppliedScope: "production", Base: base, BaseRef: "origin/main"},
				Summary: codesignal.Summary{FilesAnalyzed: 1},
			})

			Expect(text).NotTo(ContainSubstring("comparing "))
		})
	})

	When("the scan is a --worktree scan", func() {
		It("leaves the comparison to the worktree line", func() {
			text := ReportText(&codesignal.Report{
				Scope: codesignal.Scope{AppliedScope: "production", Revision: head, Base: base, BaseRef: "origin/main",
					Worktree: &codesignal.WorktreeScope{Revision: head}},
				Summary: codesignal.Summary{FilesAnalyzed: 1},
			})

			Expect(text).NotTo(ContainSubstring("comparing "))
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

	When("the scope is all and the report still lists excluded files", func() {
		It("prints no filtered explanation, because nothing was filtered by scope", func() {
			text := ReportText(&codesignal.Report{
				Scope:   codesignal.Scope{AppliedScope: "all", Revision: head, Base: base},
				Summary: codesignal.Summary{FilesAnalyzed: 12},
				Coverage: &codesignal.Coverage{
					Excluded: []codesignal.CoverageGroup{{Reason: sourcescope.TestOnly, Language: "go", Count: 2}},
				},
			})

			Expect(text).NotTo(ContainSubstring("excluded by scope"))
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
