package main

import (
	"strings"

	"github.com/lousy-agents/coach/pkg/domain"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// The three #1031 rows. Their expectations come from #1031's acceptance criteria and from docs/cli-codesignal.md:
// --fail-on-incomplete-coverage exits 3 when required coverage is incomplete, TypeScript source with no tsconfig.json
// keeps its own diagnostic, and a TypeScript root whose candidate files were not all incorporated makes the model
// incomplete. None of them is read from Coach's output.
var _ = Describe("A TypeScript project analysis reports coverage incomplete when a declared root's sources no tsconfig covers (#1031)", Label("ts-project-backend"), func() {
	const twoRootsPolicy = `{"schema_version":"1","roots":["a","b"]}` + "\n"

	When("the policy declares two roots, the first holds a tsconfig, and the second holds TypeScript with no tsconfig", func() {
		It("reports project coverage incomplete, names the second root, and exits 3 under --fail-on-incomplete-coverage (#1031 criteria 1 and 2)", func() {
			repo := tsRepoWithPolicy(twoRootsPolicy, map[string]string{
				"a/tsconfig.json": tsProjectTSConfigJSON,
				"a/x.ts":          "export const X = 1;\n",
				"b/y.ts":          "export const Y = 2;\n",
			})

			stdout, stderr, exitCode := tsBaselineWithFlag(repo, "--baseline")

			report := decodeCoachReport(stdout)
			Expect(report.ProjectCoverage).NotTo(BeNil(), "stdout: %.400s", stdout)
			Expect(report.ProjectCoverage.Complete).To(BeFalse(), "b/y.ts is TypeScript under a declared root that no tsconfig covers: %+v", report.ProjectCoverage)
			Expect(diagnosticNamingRoot(report.ProjectCoverage, "b")).To(BeTrue(), "a coverage diagnostic names root b: %+v", report.ProjectCoverage.Diagnostics)
			Expect(exitCode).To(Equal(3), "stderr: %s", stderr)
		})
	})

	When("both roots hold a tsconfig that covers their TypeScript", func() {
		It("states that coverage is complete, because every source is analysed, and exits 0 (control)", func() {
			repo := tsRepoWithPolicy(twoRootsPolicy, map[string]string{
				"a/tsconfig.json": tsProjectTSConfigJSON,
				"b/tsconfig.json": tsProjectTSConfigJSON,
				"a/x.ts":          "export const X = 1;\n",
				"b/y.ts":          "export const Y = 2;\n",
			})

			stdout, stderr, exitCode := tsBaselineWithFlag(repo, "--baseline")

			report := decodeCoachReport(stdout)
			Expect(report.ProjectCoverage).NotTo(BeNil(), "stdout: %.400s", stdout)
			Expect(report.ProjectCoverage.Counts["files_analyzed"]).To(Equal(2), "both roots' sources are analysed: %+v", report.ProjectCoverage.Counts)
			Expect(report.ProjectCoverage.Complete).To(BeTrue(), "every declared source is analysed: %+v", report.ProjectCoverage)
			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		})
	})

	When("the one root's tsconfig include reaches only part of the root's TypeScript", func() {
		It("reports project coverage incomplete and exits 3 under --fail-on-incomplete-coverage, because lib/b.ts is not covered (#1031 row 3)", func() {
			repo := tsRepoWithPolicy(singleRootPolicyJSON, map[string]string{
				"tsconfig.json": `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10"},"include":["src/**/*"]}` + "\n",
				"src/a.ts":      "export const A = 1;\n",
				"lib/b.ts":      "export const B = 2;\n",
			})

			stdout, stderr, exitCode := tsBaselineWithFlag(repo, "--baseline")

			report := decodeCoachReport(stdout)
			Expect(report.ProjectCoverage).NotTo(BeNil(), "stdout: %.400s", stdout)
			Expect(report.ProjectCoverage.Complete).To(BeFalse(), "lib/b.ts is TypeScript under the declared root and the tsconfig does not cover it: %+v", report.ProjectCoverage)
			Expect(exitCode).To(Equal(3), "stderr: %s", stderr)
		})
	})
})

// diagnosticNamingRoot is whether a coverage diagnostic names root, by its path or as a quoted or path-prefixed token in its message.
func diagnosticNamingRoot(coverage *domain.Coverage, root string) bool {
	for _, diagnostic := range coverage.Diagnostics {
		if diagnostic.Path == root || strings.HasPrefix(diagnostic.Path, root+"/") {
			return true
		}
		if strings.Contains(diagnostic.Message, `"`+root+`"`) || strings.Contains(diagnostic.Message, root+"/") {
			return true
		}
	}
	return false
}
