package main

import (
	"slices"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const (
	tsLayerBypassStemOnlyConfigJSON = `{"schema_version":"1","roots":["."],"layers":[{"name":"handlers","prefixes":["pkg/handlers"]},{"name":"db","prefixes":["pkg/db"]},{"name":"service","prefixes":["pkg/servi"]}],"forbidden_imports":[{"from":"handlers","to":"db"}],"required_layer":"service"}`
	layerBypassIncompleteKind       = "project_layer_bypass_coverage_incomplete"
)

func commitTSRequiredLayerLab(repo, config string) {
	GinkgoHelper()
	commitFile(repo, "package.json", tsRealCompilerPackageJSON(realTypescriptVersion()))
	commitFile(repo, "tsconfig.json", tsProjectTSConfigJSON)
	commitFile(repo, "pkg/db/d.ts", tsRealDbFile)
	commitFile(repo, "pkg/handlers/h.ts", tsRealHandlersImportingDB)
	commitFile(repo, "pkg/service/noop.ts", tsServiceNoopFile)
	commitFile(repo, "vendor/prisma-client/package.json", tsPrismaClientPackageJSON)
	commitFile(repo, "vendor/prisma-client/index.ts", tsPrismaClientIndexTS)
	commitFile(repo, "pkg/handlers/bypass.ts", tsHandlersBypassFile)
	commitFile(repo, "project.json", config)
	installRealTypescriptCompiler(repo, true)
}

func kindCount(kinds []string, kind string) int {
	return len(slices.DeleteFunc(slices.Clone(kinds), func(candidate string) bool { return candidate != kind }))
}

var _ = Describe("coach codesignal --project-language typescript reports why architecture.layer_bypass could not run without naming causes that did not happen (#955)", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	scan := func(config string, extra ...string) (stdout, stderr []byte, exitCode int) {
		GinkgoHelper()
		repo := newTempGitRepo()
		commitTSRequiredLayerLab(repo, config)
		args := append([]string{"--project-config", "project.json", "--project-language", "typescript", "--format=json"}, extra...)
		return runCoachCodesignalBaselineRaw(repo, args...)
	}

	DescribeTable("a required layer whose prefixes match no file",
		func(config string) {
			stdout, stderr, exitCode := scan(config)
			Expect(exitCode).To(Equal(0), "stderr: %s stdout: %s", stderr, stdout)
			report := decodeCoachReport(stdout)

			Expect(report.ProjectCoverage).NotTo(BeNil())
			Expect(causeCounts(codesOf(report.ProjectCoverage.Diagnostics))).To(Equal(map[string]int{
				layerBypassAmbiguousCode:   0,
				layerBypassBudgetCode:      0,
				layerBypassLoadFailedCode:  0,
				requiredLayerUnmatchedKind: 1,
			}), "the layer matched nothing, which is the only cause: %v", codesOf(report.ProjectCoverage.Diagnostics))
			Expect(report.ProjectCoverage.Complete).To(BeFalse(), "the coverage stays incomplete")

			kinds := reportDiagnosticKinds(report)
			Expect(kinds).To(ContainElement(layerBypassIncompleteKind))
			Expect(kindCount(kinds, requiredLayerUnmatchedKind)).To(Equal(1), "the report names the unmatched layer once: %v", kinds)
		},
		Entry("a prefix naming a directory that is not there", tsLayerBypassAmbiguousConfigJSON),
		Entry("a prefix that only shares a stem with the layer's directory", tsLayerBypassStemOnlyConfigJSON),
	)

	It("still exits 3 under --fail-on-incomplete-coverage when the required layer matches no file", func() {
		stdout, stderr, exitCode := scan(tsLayerBypassAmbiguousConfigJSON, "--fail-on-incomplete-coverage")

		Expect(exitCode).To(Equal(3), "stderr: %s stdout: %s", stderr, stdout)
	})

	It("reports no layer-bypass cause, a complete coverage and exit 0 when the required layer matches a file", func() {
		stdout, stderr, exitCode := scan(tsLayerBypassRequiredConfigJSON, "--fail-on-incomplete-coverage")
		Expect(exitCode).To(Equal(0), "stderr: %s stdout: %s", stderr, stdout)
		report := decodeCoachReport(stdout)

		Expect(causeCounts(codesOf(report.ProjectCoverage.Diagnostics))).To(Equal(map[string]int{
			layerBypassAmbiguousCode:   0,
			layerBypassBudgetCode:      0,
			layerBypassLoadFailedCode:  0,
			requiredLayerUnmatchedKind: 0,
		}), "%v", codesOf(report.ProjectCoverage.Diagnostics))
		Expect(report.ProjectCoverage.Complete).To(BeTrue(), "%+v", report.ProjectCoverage)
	})
})
