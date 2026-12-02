package main

import (
	"strings"

	"github.com/lousy-agents/coach/pkg/domain"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// A tsconfig `exclude` that leaves a file out on purpose is reported as an unlisted source, because the scan cannot tell it
// from a file the include misses, so the remedy a reader sees names both ways to reach the file (#1043). The expectation
// is the issue's own wording: "widen the include or remove it from exclude".
var _ = Describe("The remedy of an unlisted TypeScript source names the tsconfig exclude (#1043)", Label("ts-project-backend"), func() {
	const policy = `{"schema_version":"1","language":"typescript","roots":["src"],"layers":[{"name":"legacy","prefixes":["src/legacy"]}]}` + "\n"

	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	When("a tsconfig includes src and excludes src/legacy, and a file lives in src/legacy", func() {
		var coverage *domain.Coverage

		BeforeEach(func() {
			repo := tsRepoWithPolicy(policy, map[string]string{
				"src/tsconfig.json": `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10"},"include":["."],"exclude":["legacy"]}` + "\n",
				"src/a.ts":          "export const A = 1;\n",
				"src/legacy/e.ts":   "export const E = 1;\n",
			})

			stdout, _, _ := tsBaselineWithFlag(repo, "--baseline")

			report := decodeCoachReport(stdout)
			Expect(report.ProjectCoverage).NotTo(BeNil(), "stdout: %.400s", stdout)
			coverage = report.ProjectCoverage
		})

		It("names the root's config and says its exclude leaves the file out", func() {
			message := messageOfDiagnosticAt(coverage, "src")

			Expect(message).To(ContainSubstring("The config that covers it is src/tsconfig.json, and its exclude leaves it out. To analyse it there instead, take it out of its exclude."), "diagnostics: %+v", coverage.Diagnostics)
		})

		It("names a separate tsconfig.json for the layer's diagnostic, and no config path", func() {
			message := messageOfDiagnosticNamingLayer(coverage, "legacy")

			Expect(message).To(ContainSubstring("add a separate tsconfig.json under the root, one your build does not use"), "diagnostics: %+v", coverage.Diagnostics)
			Expect(message).NotTo(ContainSubstring("not named here"), "diagnostics: %+v", coverage.Diagnostics)
		})
	})
})

// messageOfDiagnosticAt is the message of the coverage diagnostic whose path is path.
func messageOfDiagnosticAt(coverage *domain.Coverage, path string) string {
	for _, diagnostic := range coverage.Diagnostics {
		if diagnostic.Path == path {
			return diagnostic.Message
		}
	}
	return ""
}

// messageOfDiagnosticNamingLayer is the message of the coverage diagnostic that opens with the layer's name.
func messageOfDiagnosticNamingLayer(coverage *domain.Coverage, layer string) string {
	for _, diagnostic := range coverage.Diagnostics {
		if strings.HasPrefix(diagnostic.Message, `layer "`+layer+`"`) {
			return diagnostic.Message
		}
	}
	return ""
}
