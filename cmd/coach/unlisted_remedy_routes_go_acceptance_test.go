package main

import (
	"os/exec"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

// The non-invasive routes Coach names for an uncovered root and for the Go root remedies (#1150). Each route keeps the
// project's own build passing and leaves the scan complete, and an edit to a build file is named as the build's.
var _ = Describe("the routes Coach names for a root and for Go roots keep the build passing and the scan complete (#1150)", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	It("names a tsconfig.json in a subdirectory of an uncovered root, and that route leaves the scan complete and the build passing", func() {
		repo := newTempGitRepo()
		commitFile(repo, "package.json", tsRealCompilerPackageJSON(realTypescriptVersion()))
		commitFile(repo, "project.json", `{"schema_version":"1","roots":["packages/app"]}`+"\n")
		commitFile(repo, "packages/app/scripts/b.ts", "export const b = 1;\n")
		installRealTypescriptCompiler(repo, true)

		Expect(decodeCoachReport(scanTypeScriptBaseline(repo, "--scope", "all")).ProjectCoverage.Complete).To(BeFalse(), "before the route, the root has no project")
		commitFile(repo, "packages/app/scripts/tsconfig.json", `{"compilerOptions":{"module":"esnext","moduleResolution":"bundler","noEmit":true},"include":["b.ts"]}`+"\n")

		Expect(decodeCoachReport(scanTypeScriptBaseline(repo, "--scope", "all")).ProjectCoverage.Complete).To(BeTrue(), "the route gives the root a project")
		cmd := exec.Command("node", "node_modules/typescript/bin/tsc", "-p", "packages/app/scripts/tsconfig.json")
		cmd.Dir = repo
		output, err := cmd.CombinedOutput()
		Expect(err).NotTo(HaveOccurred(), "the route's own build passes: %s", output)
	})
})

var _ = Describe("the Go routes: the policy's own roots, and the build left alone (#1150)", Label("ts-project-backend"), func() {
	goBuildPasses := func(repo string) {
		cmd := exec.Command("go", "build", "./...")
		cmd.Dir = repo
		output, err := cmd.CombinedOutput()
		Expect(err).NotTo(HaveOccurred(), "the Go build must still pass: %s", output)
	}

	It("names removing the duplicate use from go.work, and that route leaves the scan complete and go build passing", func() {
		repo := newTempGitRepo()
		commitFile(repo, "go.mod", goModuleFile)
		commitFile(repo, "pkg/a/a.go", "package a\n\nfunc A() {}\n")
		commitFile(repo, "go.work", "go 1.25\n\nuse (\n\t.\n\t.\n)\n")
		commitFile(repo, "project.json", `{"schema_version":"1","roots":["."]}`+"\n")

		Expect(diagnosticKindsOf(decodeCoachReport(runGoScanJSON(repo)))).To(ContainElement("project_root_duplicate"), "the duplicate use is named before the route")
		commitFile(repo, "go.work", "go 1.25\n\nuse (\n\t.\n)\n")

		Expect(decodeCoachReport(runGoScanJSON(repo)).ProjectCoverage.Complete).To(BeTrue(), "removing the duplicate from the policy leaves the scan complete")
		goBuildPasses(repo)
	})

	It("names the module's directory as the policy's root first, and that route leaves the scan complete and go build passing", func() {
		repo := newTempGitRepo()
		commitFile(repo, "go.mod", goModuleFile)
		commitFile(repo, "pkg/a/a.go", "package a\n\nimport _ \"example.com/app/pkg/b\"\n")
		commitFile(repo, "pkg/b/b.go", "package b\n")
		commitFile(repo, "project.json", moduleAbovePolicy)

		Expect(diagnosticKindsOf(decodeCoachReport(runGoScanJSON(repo)))).To(ContainElement("project_roots_empty"), "the roots hold no Go module before the route")
		commitFile(repo, "project.json", `{"schema_version":"1","roots":["."]}`+"\n")

		Expect(decodeCoachReport(runGoScanJSON(repo)).ProjectCoverage.Complete).To(BeTrue(), "naming the module's directory as the root leaves the scan complete")
		goBuildPasses(repo)
	})
})

func runGoScanJSON(repo string) []byte {
	stdout, _, _ := runCoachCodesignalBaselineRaw(repo, "--project-config", "project.json", "--format=json")
	ExpectWithOffset(1, stdout).NotTo(BeEmpty())
	return stdout
}

func diagnosticKindsOf(report *codesignal.Report) []string {
	kinds := []string{}
	for _, d := range report.Diagnostics {
		kinds = append(kinds, d.Kind)
	}
	for _, d := range report.ProjectCoverage.Diagnostics {
		kinds = append(kinds, d.Code)
	}
	return kinds
}
