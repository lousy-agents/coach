package codesignalcli

import (
	"context"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/internal/codesignalcli/gitrepo"
	"github.com/lousy-agents/coach/internal/codesignalcli/internal/gitfixture"
	"github.com/lousy-agents/coach/internal/codesignalcli/policyref"
	"github.com/lousy-agents/coach/internal/codesignalcli/projectconfig"
	"github.com/lousy-agents/coach/pkg/codesignal"
)

var _ = Describe("the production limits of project analysis (#1498)", func() {
	It("bounds Go module discovery apart from Go source (SCAN-3)", func() {
		Expect(goProjectBudgets.MaxManifestFiles).To(Equal(5000))
		Expect(goProjectBudgets.MaxManifestBytes).To(Equal(int64(50 << 20)))
		Expect(goProjectBudgets.MaxWalkEntries).To(Equal(500000))
		Expect(goProjectBudgets.MaxInputFiles).To(Equal(20000))
		Expect(goProjectBudgets.MaxInputBytes).To(Equal(int64(100 << 20)))
	})

	It("does not advertise a working-set limit, which nothing enforces", func() {
		Expect(goProjectBudgets.MaxWorkingSetBytes).To(BeZero())
	})

	It("keeps TypeScript's limits when Go's change", func() {
		original := goProjectBudgets
		DeferCleanup(func() { goProjectBudgets = original })
		goProjectBudgets.MaxInputFiles = 1

		Expect(tsProjectBudgets.MaxInputFiles).To(Equal(5000))
		Expect(tsProjectBudgets.MaxInputBytes).To(Equal(int64(50 << 20)))
	})
})

// cmd/coach exits 3 under --fail-on-incomplete-coverage exactly when RequiredCoverageIncomplete holds; the built binary
// cannot be given limits this small.
var _ = Describe("a module discovery limit under --fail-on-incomplete-coverage (#1498)", func() {
	DescribeTable("makes the required coverage incomplete (SCAN-3)",
		func(lower func()) {
			original := goProjectBudgets
			DeferCleanup(func() { goProjectBudgets = original })
			lower()

			dir := gitfixture.Init(GinkgoT())
			gitfixture.CommitFile(GinkgoT(), dir, "go.mod", "module example.com/app\n\ngo 1.25\n")
			sha := gitfixture.CommitFile(GinkgoT(), dir, "pkg/db/db.go", "package db\n")
			project := &ProjectAnalysis{
				Policy:       policyref.Discovered("project.json"),
				Language:     "go",
				Config:       goLayerBypassSearchConfigJSON,
				ConfigDigest: projectconfig.Digest(goLayerBypassSearchConfigJSON),
				Backend:      NewGoProjectBackend(),
			}
			files := []gitrepo.SelectedFile{{Path: "pkg/db/db.go", Language: "go", Status: "added"}}

			report, err := AnalyzeBaseline(context.Background(), dir, sha, files, nil, "", codesignal.Coverage{TrackedFilesDiscovered: codesignal.Counted(2)}, project)

			Expect(err).NotTo(HaveOccurred())
			Expect(codesignal.RequiredCoverageIncomplete(report)).To(BeTrue())
		},
		Entry("the walk ceiling", func() { goProjectBudgets.MaxWalkEntries = 1 }),
		Entry("the manifest bytes", func() { goProjectBudgets.MaxManifestBytes = 1 }),
	)
})
