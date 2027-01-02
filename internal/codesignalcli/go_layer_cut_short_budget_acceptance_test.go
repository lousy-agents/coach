package codesignalcli

import (
	"context"
	"time"

	"github.com/lousy-agents/coach/internal/codesignalcli/gitrepo"
	"github.com/lousy-agents/coach/internal/codesignalcli/internal/gitfixture"
	"github.com/lousy-agents/coach/internal/codesignalcli/policyref"
	"github.com/lousy-agents/coach/internal/codesignalcli/projectconfig"
	"github.com/lousy-agents/coach/pkg/codesignal"
	"github.com/lousy-agents/coach/pkg/projectmodel"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// #958 AC-2: a project-analysis budget that cuts the Go layer-bypass input
// short reports its cause once and names no false ambiguous layer. This is
// the CLI's own boundary for this case. It runs in this package rather than
// in cmd/coach because the budget is goProjectBudgets, a package variable that
// the built binary cannot be given. No production seam is added for the test.
var _ = Describe("a Go layer cut short by the project-analysis budget names its cause once, and no false ambiguous layer (#958 AC-2)", func() {
	type cutShortBudget struct {
		setBudget func()
		cause     string
	}

	DescribeTable("when the budget cuts the layer-bypass input short",
		func(budget cutShortBudget) {
			diagnostics := cutShortDiagnostics(budget.setBudget)

			Expect(countCutShortCode(diagnostics, "project_layer_bypass_ambiguous_layer")).To(BeZero(), "the cut-short input is not an ambiguous layer: %+v", diagnostics)
			Expect(countCutShortCode(diagnostics, budget.cause)).To(Equal(1), "the cut-short cause is reported once: %+v", diagnostics)
		},
		Entry("the input-byte budget", cutShortBudget{
			setBudget: func() { goProjectBudgets.MaxManifestBytes = 1 },
			cause:     "project_root_incomplete",
		}),
		Entry("the wall-time deadline", cutShortBudget{
			setBudget: func() { goProjectBudgets.WallTime = time.Nanosecond },
			cause:     "project_layer_bypass_budget_exceeded",
		}),
	)

	It("prints the budget-or-deadline wording without the could-not-be-applied clause (#936)", func() {
		diagnostics := cutShortDiagnostics(func() { goProjectBudgets.WallTime = time.Nanosecond })

		message := cutShortMessage(diagnostics, "project_layer_bypass_budget_exceeded")
		Expect(message).To(ContainSubstring("its budget or deadline was reached"), "%+v", diagnostics)
		Expect(message).NotTo(ContainSubstring("could not be applied (see the other layer-bypass diagnostics)"), "%+v", diagnostics)
		Expect(countCutShortCode(diagnostics, "project_layer_bypass_budget_exceeded")).To(Equal(1), "%+v", diagnostics)
	})
})

func cutShortDiagnostics(setBudget func()) []projectmodel.Diagnostic {
	original := goProjectBudgets
	DeferCleanup(func() { goProjectBudgets = original })
	setBudget()

	dir := gitfixture.Init(GinkgoT())
	gitfixture.CommitFile(GinkgoT(), dir, "go.mod", "module example.com/app\n\ngo 1.25\n")
	gitfixture.CommitFile(GinkgoT(), dir, "pkg/handlers/handlers.go", "package handlers\n\nfunc Handler() {}\n")
	sha := gitfixture.CommitFile(GinkgoT(), dir, "pkg/service/types.go", "package service\n\nfunc Account() {}\n")
	files := []gitrepo.SelectedFile{{Path: "pkg/handlers/handlers.go", Language: "go", Status: "added"}}
	project := &ProjectAnalysis{
		Policy:       policyref.Discovered("project.json"),
		Language:     "go",
		Config:       goLayerBypassSearchConfigJSON,
		ConfigDigest: projectconfig.Digest(goLayerBypassSearchConfigJSON),
		Backend:      NewGoProjectBackend(),
	}
	report, err := AnalyzeBaseline(context.Background(), dir, sha, files, nil, "", codesignal.Coverage{TrackedFilesDiscovered: codesignal.Counted(3)}, project)
	Expect(err).NotTo(HaveOccurred())
	return report.ProjectCoverage.Diagnostics
}

func countCutShortCode(diagnostics []projectmodel.Diagnostic, code string) int {
	count := 0
	for _, diagnostic := range diagnostics {
		if string(diagnostic.Code) == code {
			count++
		}
	}
	return count
}

func cutShortMessage(diagnostics []projectmodel.Diagnostic, code string) string {
	for _, diagnostic := range diagnostics {
		if string(diagnostic.Code) == code {
			return diagnostic.Message
		}
	}
	return ""
}
