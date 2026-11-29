package main

import (
	"os"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const (
	brokenLayerPackage     = "package service\n\nfunc LoadUser() {\n\tundefinedThing()\n}\n"
	missingModuleLayer     = "package service\n\nimport \"example.com/nothing/lib\"\n\nfunc LoadUser() {\n\tlib.Do()\n}\n"
	typesOnlyLayerPackage  = "package service\n\ntype Account struct{}\n"
	brokenElsewherePackage = "package db\n\nfunc Name() string {\n\tundefinedElsewhere()\n\treturn \"db\"\n}\n"
)

type cutShortLayer struct {
	service           string
	db                string
	ambiguousExpected int
	buildFailures     int
}

func (c cutShortLayer) files() map[string]string {
	files := goLabFiles(goModuleFile)
	files["pkg/service/service.go"] = c.service
	if c.db != "" {
		files["pkg/db/db.go"] = c.db
	}
	return files
}

func occurrences(codes []string, code string) int {
	return causeCountOf(codes)[code]
}

func causeCountOf(codes []string) map[string]int {
	counts := map[string]int{}
	for _, code := range codes {
		counts[code]++
	}
	return counts
}

var _ = Describe("coach codesignal names a build failure of the required layer once, and no false ambiguous layer (#958)", func() {
	scan := func(c cutShortLayer, extra ...string) (stdout, stderr []byte, exitCode int) {
		GinkgoHelper()
		repo := newTempGitRepo()
		commitFiles(repo, c.files())
		return runCoachBinary(commandPath, repo, os.Environ(), append([]string{"codesignal", "--baseline", "--project-language", "go"}, extra...)...)
	}

	DescribeTable("a layer whose package does not build, on a healthy toolchain",
		func(c cutShortLayer) {
			stdout, stderr, exitCode := scan(c, "--format=json")
			Expect(exitCode).To(Equal(0), "stderr: %s stdout: %s", stderr, stdout)
			report := decodeCoachReport(stdout)
			codes := codesOf(report.ProjectCoverage.Diagnostics)

			Expect(report.ProjectCoverage.Complete).To(BeFalse())
			Expect(reportDiagnosticKinds(report)).To(ContainElement("project_layer_bypass_coverage_incomplete"))
			Expect(occurrences(codes, layerBypassAmbiguousCode)).To(Equal(c.ambiguousExpected), "%v", codes)
			Expect(occurrences(codes, callGraphBuildFailedCode)).To(Equal(c.buildFailures), "the failure is reported once: %v", codes)
			Expect(occurrences(codes, layerBypassBudgetCode)).To(BeZero(), "%v", codes)
		},
		Entry("the layer package calls an undefined function", cutShortLayer{service: brokenLayerPackage, buildFailures: 1}),
		Entry("the layer package imports a module that is not required", cutShortLayer{service: missingModuleLayer, buildFailures: 1}),
		Entry("the layer is types-only and a package outside it does not build", cutShortLayer{service: typesOnlyLayerPackage, db: brokenElsewherePackage, ambiguousExpected: 1, buildFailures: 1}),
	)

	It("still exits 3 under --fail-on-incomplete-coverage", func() {
		stdout, stderr, exitCode := scan(cutShortLayer{service: brokenLayerPackage, buildFailures: 1}, "--fail-on-incomplete-coverage")

		Expect(exitCode).To(Equal(3), "stderr: %s stdout: %s", stderr, stdout)
	})
})
