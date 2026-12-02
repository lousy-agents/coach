package render

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
	"github.com/lousy-agents/coach/pkg/projectmodel"
)

const layerReachClause = "forbidden_imports was evaluated only between files counted inside declared layers"

var coveredNextActions = []codesignal.ProjectNextAction{{Kind: "review_policy_coverage"}}

func membershipOf(analyzed, outside int, named []string) *codesignal.LayerMembershipReport {
	return &codesignal.LayerMembershipReport{
		Head: codesignal.LayerMembershipRevisionReport{Revision: "head", AnalyzedFiles: analyzed, FilesOutsideLayers: outside, OutsideFilesNamed: named},
	}
}

func goMembershipOf(analyzed, outside int, named []string) *codesignal.LayerMembershipReport {
	membership := membershipOf(analyzed, outside, named)
	membership.KeyedByPackageDirectory = true
	return membership
}

func layerMembershipWith(outside int) *codesignal.LayerMembershipReport {
	return &codesignal.LayerMembershipReport{
		Head:                     codesignal.LayerMembershipRevisionReport{Revision: "head", AnalyzedFiles: 20, FilesOutsideLayers: outside},
		ForbiddenImportsDeclared: true,
	}
}

var _ = Describe("RenderText verdict when files sit outside every declared layer", func() {
	DescribeTable("carries the reach of forbidden_imports so the sentence a reader quotes cannot be taken as covering those files",
		func(report *codesignal.Report, want string) {
			Expect(ReportText(report)).To(ContainSubstring(want))
		},
		Entry("the unqualified all-clear names what forbidden_imports covered",
			&codesignal.Report{LayerMembership: layerMembershipWith(3)},
			"No active CodeSignal findings; "+layerReachClause+".\n"),
		Entry("the severity floor stays first and the reach second",
			&codesignal.Report{
				LayerMembership: layerMembershipWith(3),
				SignalsWithheld: &codesignal.SignalsWithheld{MinSeverity: "medium", BelowMinSeverity: 2},
			},
			"No active CodeSignal findings at or above --min-severity medium; "+layerReachClause+".\n"),
		Entry("a complete scan with no match names what forbidden_imports covered, like the all-clear",
			&codesignal.Report{
				LayerMembership:    layerMembershipWith(3),
				ProjectNextActions: []codesignal.ProjectNextAction{{Kind: "review_policy_coverage"}},
			},
			"No findings in 17 of 20 project files; 3 files are outside every declared layer, so no layer rule was applied to them.\n"),
		Entry("with an unanalyzed-paths tail the reach is a separate sentence, not part of the causes",
			&codesignal.Report{
				LayerMembership:    layerMembershipWith(3),
				ProjectNextActions: []codesignal.ProjectNextAction{{Kind: "review_policy_coverage"}},
				Summary:            codesignal.Summary{FilesUnanalyzed: 2},
			},
			"Complete scan found no configured covered match, but 2 paths were not analyzed. Separately, "+layerReachClause+".\n"),
		Entry("a no-match scan with unresolved imports keeps its causes whole and adds the reach separately",
			&codesignal.Report{
				LayerMembership:    layerMembershipWith(3),
				ProjectNextActions: []codesignal.ProjectNextAction{{Kind: "inspect_diagnostics"}},
				Diagnostics: []codesignal.Diagnostic{
					{Path: "src/a.ts", Kind: codesignal.DiagKindProjectImportUnresolved, Message: "m"},
				},
			},
			"Scan found no configured covered match, but the analysis is incomplete: 1 import did not resolve, so layer rules cannot tell whether it crosses a layer. Separately, "+layerReachClause+".\n"),
		Entry("an incomplete analysis keeps its causes whole and adds the reach separately",
			&codesignal.Report{
				LayerMembership: layerMembershipWith(3),
				ProjectCoverage: &projectmodel.Coverage{Phase: "final", Complete: false},
			},
			"No active CodeSignal findings, but the analysis is incomplete: project analysis did not complete. Separately, "+layerReachClause+".\n"),
	)

	When("the policy declares no forbidden_imports", func() {
		It("states the count but no forbidden_imports reach, which would describe a rule the policy never set", func() {
			membership := layerMembershipWith(3)
			membership.ForbiddenImportsDeclared = false

			text := ReportText(&codesignal.Report{LayerMembership: membership})

			Expect(text).To(ContainSubstring("3 of 20 project files under the configured roots sit outside every declared layer.\n"))
			Expect(text).To(ContainSubstring("No active CodeSignal findings.\n"))
			Expect(text).NotTo(ContainSubstring("forbidden_imports"))
		})
	})

	When("the base revision has files outside every layer and the head has none", func() {
		It("names each revision's count and keeps the reach in the verdict", func() {
			membership := layerMembershipWith(0)
			membership.Head.Revision = "h1"
			membership.Base = &codesignal.LayerMembershipRevisionReport{Revision: "b1", AnalyzedFiles: 21, FilesOutsideLayers: 1}

			text := ReportText(&codesignal.Report{LayerMembership: membership})

			Expect(text).To(ContainSubstring("Head revision h1: 0 of 20 project files under the configured roots sit outside every declared layer.\n" +
				"Base revision b1: 1 of 21 project files under the configured roots sit outside every declared layer; imports to or from them are not evaluated against forbidden_imports.\n"))
			Expect(text).To(ContainSubstring("No active CodeSignal findings; " + layerReachClause + ".\n"))
		})

		It("keeps the single head line when the base has nothing outside either", func() {
			membership := layerMembershipWith(2)
			membership.Base = &codesignal.LayerMembershipRevisionReport{Revision: "b1", AnalyzedFiles: 19, FilesOutsideLayers: 0}

			text := ReportText(&codesignal.Report{LayerMembership: membership})

			Expect(text).To(ContainSubstring("\n2 of 20 project files under the configured roots sit outside every declared layer; imports"))
			Expect(text).NotTo(ContainSubstring("revision b1"))
		})
	})

	When("the project is Go", func() {
		It("says a Go file is placed by its package directory", func() {
			membership := layerMembershipWith(1)
			membership.KeyedByPackageDirectory = true

			text := ReportText(&codesignal.Report{LayerMembership: membership})

			Expect(text).To(ContainSubstring("1 of 20 project files under the configured roots sit outside every declared layer (a Go file is in a layer when its package directory is); imports to or from them are not evaluated against forbidden_imports.\n"))
		})
	})

	DescribeTable("leaves the verdict unchanged when nothing is outside every layer or the count was not computed",
		func(report *codesignal.Report, want string) {
			text := ReportText(report)

			Expect(text).To(ContainSubstring(want))
			Expect(text).NotTo(ContainSubstring(layerReachClause))
			Expect(text).NotTo(ContainSubstring("inside declared layers"))
			Expect(text).NotTo(ContainSubstring("Separately,"))
		},
		Entry("nothing outside every layer leaves the all-clear unchanged",
			&codesignal.Report{LayerMembership: layerMembershipWith(0)},
			"No active CodeSignal findings.\n"),
		Entry("a count that was not computed leaves the all-clear unchanged",
			&codesignal.Report{},
			"No active CodeSignal findings.\n"),
	)

	DescribeTable("a clean covered scan says which project files it checked and which no layer rule was applied to",
		func(report *codesignal.Report, want string) {
			Expect(ReportText(report)).To(ContainSubstring(want))
		},
		Entry("every file inside a layer",
			&codesignal.Report{LayerMembership: layerMembershipWith(0), ProjectNextActions: coveredNextActions},
			"No findings in the 20 project files; every one is inside a declared layer.\n"),
		Entry("a single file inside a layer is counted in the singular",
			&codesignal.Report{LayerMembership: membershipOf(1, 0, nil), ProjectNextActions: coveredNextActions},
			"No findings in the 1 project file; it is inside a declared layer.\n"),
		Entry("one file outside, named",
			&codesignal.Report{LayerMembership: membershipOf(3, 1, []string{"src/vite-env.d.ts"}), ProjectNextActions: coveredNextActions},
			"No findings in 2 of 3 project files; 1 file (src/vite-env.d.ts) is outside every declared layer, so no layer rule was applied to it.\n"),
		Entry("three files outside, the most that are named",
			&codesignal.Report{LayerMembership: membershipOf(10, 3, []string{"a.ts", "b.ts", "c.ts"}), ProjectNextActions: coveredNextActions},
			"No findings in 7 of 10 project files; 3 files (a.ts, b.ts, c.ts) are outside every declared layer, so no layer rule was applied to them.\n"),
		Entry("four files outside, one more than are named, so only the count is said",
			&codesignal.Report{LayerMembership: membershipOf(10, 4, nil), ProjectNextActions: coveredNextActions},
			"No findings in 6 of 10 project files; 4 files are outside every declared layer, so no layer rule was applied to them.\n"),
		Entry("a Go project, whose layers are placed by package directory, never names a file",
			&codesignal.Report{LayerMembership: goMembershipOf(5, 1, []string{"pkg/x"}), ProjectNextActions: coveredNextActions},
			"No findings in 4 of 5 project files; 1 file is outside every declared layer, so no layer rule was applied to it.\n"),
		Entry("every project file outside every layer says no layer rule had files to check",
			&codesignal.Report{LayerMembership: membershipOf(3, 3, []string{"a.ts", "b.ts", "c.ts"}), ProjectNextActions: coveredNextActions},
			"No project file is inside a declared layer, so no layer rule had files to check.\n"),
		Entry("a scan with no layer-membership count says so without inventing a number",
			&codesignal.Report{ProjectNextActions: coveredNextActions},
			"No findings in files inside declared layers.\n"),
	)
})
