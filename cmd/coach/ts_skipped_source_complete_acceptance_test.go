package main

import (
	"github.com/lousy-agents/coach/pkg/domain"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// The G9 owner ruling on #1031 row 3 (#1065): project_coverage.complete is false when coach knows it skipped a
// first-party source under a declared root. A test_only file (#281's pattern) and a file under a directory the
// toolchain does not read (node_modules, dot, underscore, vendor, testdata) are not first-party sources here, so they
// neither flip complete nor count in the unlisted diagnostics. Expectations come from #1065's acceptance criteria.
var _ = Describe("A TypeScript project analysis sets complete false when it skipped a first-party source under a declared root (#1065)", Label("ts-project-backend"), func() {
	const rootPolicy = `{"schema_version":"1","roots":["."]}` + "\n"
	const includeSrcOnly = `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10"},"include":["src"]}` + "\n"
	const includeAllExcludingTests = `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10"},"include":["**/*.ts"],"exclude":["**/*.test.ts"]}` + "\n"
	const toolingLayerPolicy = `{"schema_version":"1","language":"typescript","roots":["."],"layers":[{"name":"app","prefixes":["src"]},{"name":"tooling","prefixes":["test"]}],"forbidden_imports":[{"from":"app","to":"tooling"}]}` + "\n"
	const aSource = "export const A = 1;\n"

	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	When("a tsconfig lists part of the root and leaves one production source out (row 1)", func() {
		It("sets complete false, names the root and the one unlisted file, and exits 3 under --fail-on-incomplete-coverage", func() {
			repo := tsRepoWithPolicy(rootPolicy, map[string]string{
				"tsconfig.json": includeSrcOnly,
				"src/a.ts":      aSource,
				"lib/b.ts":      "export const B = 1;\n",
			})

			stdout, stderr, exitCode := tsBaselineWithFlag(repo)

			report := decodeCoachReport(stdout)
			Expect(report.ProjectCoverage).NotTo(BeNil(), "stdout: %.400s", stdout)
			Expect(diagnosticNamingRootAndCount(report.ProjectCoverage, ".", 1)).To(BeTrue(), "the fixture must leave exactly lib/b.ts unlisted, or the rows below prove nothing: %+v", report.ProjectCoverage.Diagnostics)
			Expect(report.ProjectCoverage.Complete).To(BeFalse(), "lib/b.ts is a first-party source under a declared root that no tsconfig lists: %+v", report.ProjectCoverage)
			Expect(exitCode).To(Equal(3), "stderr: %s", stderr)
		})
	})

	When("the tsconfig excludes every test file and nothing else is unlisted (row 2)", func() {
		It("stays complete, carries no unlisted diagnostic, and exits 0", func() {
			repo := tsRepoWithPolicy(rootPolicy, map[string]string{
				"tsconfig.json":      includeAllExcludingTests,
				"src/a.ts":           aSource,
				"src/a.test.ts":      "export const T = 1;\n",
				"src/b.spec.tsx":     "export const S = 1;\n",
				"src/__tests__/c.ts": "export const C = 1;\n",
			})

			stdout, stderr, exitCode := tsBaselineWithFlag(repo)

			report := decodeCoachReport(stdout)
			Expect(report.ProjectCoverage).NotTo(BeNil(), "stdout: %.400s", stdout)
			Expect(unlistedDiagnostics(report.ProjectCoverage)).To(BeEmpty(), "a test_only file is not a first-party source here")
			Expect(report.ProjectCoverage.Complete).To(BeTrue(), "%+v", report.ProjectCoverage)
			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		})
	})

	When("a test file and a production source are both unlisted (row 3)", func() {
		It("sets complete false and counts only the production source", func() {
			repo := tsRepoWithPolicy(rootPolicy, map[string]string{
				"tsconfig.json": includeSrcOnly,
				"src/a.ts":      aSource,
				"lib/b.ts":      "export const B = 1;\n",
				"lib/b.test.ts": "export const T = 1;\n",
			})

			stdout, stderr, exitCode := tsBaselineWithFlag(repo)

			report := decodeCoachReport(stdout)
			Expect(report.ProjectCoverage).NotTo(BeNil(), "stdout: %.400s", stdout)
			Expect(diagnosticNamingRootAndCount(report.ProjectCoverage, ".", 1)).To(BeTrue(), "the root's diagnostic counts lib/b.ts alone: %+v", report.ProjectCoverage.Diagnostics)
			Expect(report.ProjectCoverage.Complete).To(BeFalse(), "%+v", report.ProjectCoverage)
			Expect(exitCode).To(Equal(3), "stderr: %s", stderr)
		})
	})

	When("a policy layer's only unlisted files are test files (row 6b)", func() {
		It("names no layer, stays complete, and exits 0", func() {
			repo := tsRepoWithPolicy(toolingLayerPolicy, map[string]string{
				"tsconfig.json":  includeSrcOnly,
				"src/a.ts":       aSource,
				"test/a.test.ts": "export const T = 1;\n",
			})

			stdout, stderr, exitCode := tsBaselineWithFlag(repo)

			report := decodeCoachReport(stdout)
			Expect(report.ProjectCoverage).NotTo(BeNil(), "stdout: %.400s", stdout)
			Expect(unlistedDiagnostics(report.ProjectCoverage)).To(BeEmpty(), "the tooling layer holds a test file only")
			Expect(report.ProjectCoverage.Complete).To(BeTrue(), "%+v", report.ProjectCoverage)
			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		})
	})

	When("the same fixtures are scanned under --scope all (row 7)", func() {
		It("gives row 1's answer, complete false", func() {
			repo := tsRepoWithPolicy(rootPolicy, map[string]string{
				"tsconfig.json": includeSrcOnly,
				"src/a.ts":      aSource,
				"lib/b.ts":      "export const B = 1;\n",
			})

			stdout, stderr, exitCode := tsBaselineWithFlag(repo, "--scope", "all")

			report := decodeCoachReport(stdout)
			Expect(report.ProjectCoverage).NotTo(BeNil(), "stdout: %.400s", stdout)
			Expect(report.ProjectCoverage.Complete).To(BeFalse(), "%+v", report.ProjectCoverage)
			Expect(exitCode).To(Equal(3), "stderr: %s", stderr)
		})

		It("gives row 2's answer, complete true, and no unlisted diagnostic", func() {
			repo := tsRepoWithPolicy(rootPolicy, map[string]string{
				"tsconfig.json": includeAllExcludingTests,
				"src/a.ts":      aSource,
				"src/a.test.ts": "export const T = 1;\n",
			})

			stdout, stderr, exitCode := tsBaselineWithFlag(repo, "--scope", "all")

			report := decodeCoachReport(stdout)
			Expect(report.ProjectCoverage).NotTo(BeNil(), "stdout: %.400s", stdout)
			Expect(unlistedDiagnostics(report.ProjectCoverage)).To(BeEmpty())
			Expect(report.ProjectCoverage.Complete).To(BeTrue(), "%+v", report.ProjectCoverage)
			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		})
	})

	DescribeTable("a file under a directory the toolchain does not read is not a first-party source, so it neither flips complete nor is counted (exclusion list)",
		func(unreadPath string) {
			repo := tsRepoWithPolicy(rootPolicy, map[string]string{
				"tsconfig.json": includeSrcOnly,
				"src/a.ts":      aSource,
				unreadPath:      "export const U = 1;\n",
			})

			stdout, stderr, exitCode := tsBaselineWithFlag(repo)

			report := decodeCoachReport(stdout)
			Expect(report.ProjectCoverage).NotTo(BeNil(), "stdout: %.400s", stdout)
			Expect(unlistedDiagnostics(report.ProjectCoverage)).To(BeEmpty(), "%s is not counted: %+v", unreadPath, report.ProjectCoverage.Diagnostics)
			Expect(report.ProjectCoverage.Complete).To(BeTrue(), "%+v", report.ProjectCoverage)
			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		},
		Entry("node_modules", "node_modules/pkg/n.ts"),
		Entry("a dot directory", ".gen/g.ts"),
		Entry("an underscore directory", "_scratch/s.ts"),
		Entry("vendor", "vendor/v.ts"),
		Entry("testdata", "testdata/t.ts"),
	)
})

// unlistedDiagnostics is the coverage diagnostics that report TypeScript sources no tsconfig lists, for a root or a layer.
func unlistedDiagnostics(coverage *domain.Coverage) []domain.Diagnostic {
	var found []domain.Diagnostic
	for _, diagnostic := range coverage.Diagnostics {
		if diagnostic.Code == domain.DiagRootSourcesUnlisted || diagnostic.Code == domain.DiagLayerSourcesUnlisted {
			found = append(found, diagnostic)
		}
	}
	return found
}
