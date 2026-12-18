package render

import (
	"strings"

	"github.com/lousy-agents/coach/pkg/codesignal"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("RenderText first screen states the introduced and existing totals", func() {
	firstLines := func(report *codesignal.Report) []string {
		lines := strings.Split(ReportText(report), "\n")
		return lines[:min(4, len(lines))]
	}

	When("a change introduces only a file-local signal", func() {
		It("prints a non-zero introduced count with no project part", func() {
			lines := firstLines(&codesignal.Report{
				Scope:   codesignal.Scope{AppliedScope: "production"},
				Summary: codesignal.Summary{FilesAnalyzed: 1, ActiveSignals: 1, IntroducedSignals: 1},
			})

			Expect(lines).To(ContainElement("introduced: 1 (1 file-local, 0 project), existing: 0"))
		})
	})

	When("the change introduces file-local and project findings and leaves existing ones", func() {
		It("splits introduced by kind and names the existing total", func() {
			lines := firstLines(&codesignal.Report{
				Scope: codesignal.Scope{AppliedScope: "production"},
				Summary: codesignal.Summary{
					FilesAnalyzed: 1, ActiveSignals: 6, IntroducedSignals: 3, ExistingSignals: 3,
				},
				ProjectSummary: &codesignal.ProjectSummary{ActiveChanges: 3, IntroducedChanges: 1, ExistingChanges: 2},
			})

			Expect(lines).To(ContainElement("introduced: 3 (2 file-local, 1 project), existing: 3"))
		})
	})

	When("a change leaves only existing findings", func() {
		It("prints introduced as zero beside the existing count", func() {
			lines := firstLines(&codesignal.Report{
				Scope:   codesignal.Scope{AppliedScope: "production"},
				Summary: codesignal.Summary{FilesAnalyzed: 1, ActiveSignals: 2, ExistingSignals: 2},
			})

			Expect(lines).To(ContainElement("introduced: 0 (0 file-local, 0 project), existing: 2"))
		})
	})

	When("the project summary counts more introduced changes than the report introduced in total", func() {
		It("clamps the project part to the introduced total", func() {
			lines := firstLines(&codesignal.Report{
				Scope:          codesignal.Scope{AppliedScope: "production"},
				Summary:        codesignal.Summary{FilesAnalyzed: 1, ActiveSignals: 1, IntroducedSignals: 1},
				ProjectSummary: &codesignal.ProjectSummary{IntroducedChanges: 3},
			})

			Expect(lines).To(ContainElement("introduced: 1 (0 file-local, 1 project), existing: 0"))
		})
	})

	When("the lifecycle of some findings could not be determined", func() {
		It("says so rather than reading as nothing introduced", func() {
			lines := firstLines(&codesignal.Report{
				Scope:          codesignal.Scope{AppliedScope: "production"},
				Summary:        codesignal.Summary{FilesAnalyzed: 1, ActiveSignals: 2, UnknownSignals: 2},
				ProjectSummary: &codesignal.ProjectSummary{ActiveChanges: 2, UnknownChanges: 2},
			})

			Expect(lines).To(ContainElement("introduced: 0 (0 file-local, 0 project), existing: 0, unknown: 2 (lifecycle could not be determined)"))
		})

		It("keeps the unknown count beside introduced and existing ones", func() {
			lines := firstLines(&codesignal.Report{
				Scope:   codesignal.Scope{AppliedScope: "production"},
				Summary: codesignal.Summary{FilesAnalyzed: 1, ActiveSignals: 3, IntroducedSignals: 1, UnknownSignals: 2},
			})

			Expect(lines).To(ContainElement("introduced: 1 (1 file-local, 0 project), existing: 0, unknown: 2 (lifecycle could not be determined)"))
		})
	})

	When("a report holds neither introduced nor existing findings", func() {
		It("prints no such line", func() {
			text := ReportText(&codesignal.Report{
				Scope:   codesignal.Scope{AppliedScope: "production"},
				Summary: codesignal.Summary{FilesAnalyzed: 1},
			})

			Expect(text).NotTo(ContainSubstring("introduced:"))
		})
	})

	When("the report is a repository baseline", func() {
		It("prints no such line", func() {
			text := ReportText(&codesignal.Report{
				Scope:   codesignal.Scope{Baseline: true, Revision: "abc"},
				Summary: codesignal.Summary{ActiveSignals: 2, ExistingSignals: 2},
			})

			Expect(text).NotTo(ContainSubstring("introduced:"))
		})
	})
})
