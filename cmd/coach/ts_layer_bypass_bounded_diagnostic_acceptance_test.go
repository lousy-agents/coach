package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// A bounded bypass search is not a search cut short (#1136): the report must not say that bypass search coverage is
// incomplete, which its provenance, its coverage line and its exit status all contradict. The bound is stated by the first
// screen and by provenance; ts_reachability_local_call_not_followed_gap stays the per-hop coverage diagnostic.
var _ = Describe("a TypeScript bypass search bounded to the handler's own body raises no incomplete-coverage diagnostic (#1136)", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	It("keeps the per-hop gap as a coverage diagnostic and adds no project_layer_bypass_coverage_incomplete", func() {
		repo := boundedBypassRepo(map[string]string{
			"pkg/handlers/users.ts": tsBoundedHelperHandlerFile,
			"pkg/util/users.ts":     tsBoundedHelperFile,
		})

		stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, "--project-config", "project.json", "--project-language", "typescript", "--fail-on-incomplete-coverage", "--format=json")

		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		report := decodeCoachReport(stdout)
		Expect(containsProjectModelDiagnosticCode(report.ProjectCoverage.Diagnostics, "ts_reachability_local_call_not_followed_gap")).To(BeTrue(), "%+v", report.ProjectCoverage.Diagnostics)
		for _, diagnostic := range report.Diagnostics {
			Expect(diagnostic.Kind).NotTo(Equal("project_layer_bypass_coverage_incomplete"), "a bound by design is not an incomplete search: %+v", diagnostic)
		}
	})
})
