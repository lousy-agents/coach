package main

import (
	"strings"

	"github.com/lousy-agents/coach/pkg/domain"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// The G9 owner ruling on #1031 row 3 and the owner's answer on test files (#1065). project_coverage.complete is false
// when a first-party source in scope was left unlisted by the project's source resolver (today, tsconfig). Completeness
// is relative to the requested scope: under --scope production a test_only file (#281's pattern) is out of scope, so it
// does not flip complete and is reported by one informational diagnostic; under --scope all it is in scope and does.
// A file under a directory the toolchain does not read is never a first-party source. Expectations come from #1065.
var _ = Describe("A TypeScript project analysis sets complete false when it skipped a first-party source in scope (#1065)", Label("ts-project-backend"), func() {
	const rootPolicy = `{"schema_version":"1","roots":["."]}` + "\n"
	const includeSrcOnly = `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10"},"include":["src"]}` + "\n"
	const includeEveryTS = `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10"},"include":["**/*.ts"]}` + "\n"
	const includeEveryTSExcludingTests = `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10"},"include":["**/*.ts"],"exclude":["**/*.test.ts"]}` + "\n"
	const toolingLayerPolicy = `{"schema_version":"1","language":"typescript","roots":["."],"layers":[{"name":"app","prefixes":["src"]},{"name":"tooling","prefixes":["test"]}],"forbidden_imports":[{"from":"app","to":"tooling"}]}` + "\n"
	const aSource = "export const A = 1;\n"
	const aTest = "export const T = 1;\n"

	// testsExcludedFromBuild is the common repository the owner asked about: a build tsconfig that leaves the tests out.
	// It holds three test files, two of them listed by no tsconfig (a.test.ts is excluded, b.test.ts is excluded) and one
	// that the include reaches (__tests__/c.ts).
	testsExcludedFromBuild := func() string {
		return tsRepoWithPolicy(rootPolicy, map[string]string{
			"tsconfig.json":      includeEveryTSExcludingTests,
			"src/a.ts":           aSource,
			"src/a.test.ts":      aTest,
			"src/b.test.ts":      aTest,
			"src/__tests__/c.ts": aTest,
		})
	}

	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	When("a tsconfig lists part of the root and leaves one production source out (row 1)", func() {
		DescribeTable("sets complete false, names the root and the one unlisted file, and exits 3 under --fail-on-incomplete-coverage in every scope",
			func(scope string) {
				repo := tsRepoWithPolicy(rootPolicy, map[string]string{
					"tsconfig.json": includeSrcOnly,
					"src/a.ts":      aSource,
					"lib/b.ts":      "export const B = 1;\n",
				})

				stdout, stderr, exitCode := tsBaselineWithFlag(repo, "--scope", scope)

				report := decodeCoachReport(stdout)
				Expect(report.ProjectCoverage).NotTo(BeNil(), "stdout: %.400s", stdout)
				Expect(diagnosticNamingRootAndCount(report.ProjectCoverage, ".", 1)).To(BeTrue(), "the fixture must leave exactly lib/b.ts unlisted, or the rows below prove nothing: %+v", report.ProjectCoverage.Diagnostics)
				Expect(report.ProjectCoverage.Complete).To(BeFalse(), "lib/b.ts is a first-party source under a declared root that no tsconfig lists: %+v", report.ProjectCoverage)
				Expect(exitCode).To(Equal(3), "stderr: %s", stderr)
			},
			Entry("production", "production"),
			Entry("all", "all"),
		)
	})

	When("the build tsconfig leaves the tests out and nothing else is unlisted, under --scope production (row 2)", func() {
		It("stays complete and exits 0, names no unlisted root, and says in one informational diagnostic how many tests the scope leaves out", func() {
			repo := testsExcludedFromBuild()

			stdout, stderr, exitCode := tsBaselineWithFlag(repo)

			report := decodeCoachReport(stdout)
			coverage := report.ProjectCoverage
			Expect(coverage).NotTo(BeNil(), "stdout: %.400s", stdout)
			Expect(unlistedDiagnostics(coverage)).To(BeEmpty(), "a test file is out of scope under production: %+v", coverage.Diagnostics)
			Expect(coverage.Complete).To(BeTrue(), "%+v", coverage)
			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)

			note := diagnosticsWithCode(coverage, testSourcesUnlistedCode)
			Expect(note).To(HaveLen(1), "exactly one informational diagnostic: %+v", coverage.Diagnostics)
			Expect(note[0].Message).To(MatchRegexp(`\b3 test files\b`), "N, the test files under the roots")
			Expect(note[0].Message).To(MatchRegexp(`\b2 of them\b`), "M, the ones no tsconfig lists")
			Expect(note[0].Message).To(ContainSubstring("--scope all"))
			Expect(coverage.Counts).To(HaveKeyWithValue("test_sources_seen", 3))
			Expect(coverage.Counts).To(HaveKeyWithValue("test_sources_unlisted", 2))
		})

		It("says it on the first screen of the text report, under the project coverage line", func() {
			repo := testsExcludedFromBuild()

			stdout, stderr, exitCode := tsBaselineWithFlag(repo, "--format=text")

			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			text := string(stdout)
			Expect(text).To(ContainSubstring("project coverage: complete"))
			Expect(text).To(MatchRegexp(`(?m)^note: 2 of 3 test files are listed by no tsconfig\.json; --scope all would report project coverage incomplete$`))
			Expect(strings.Index(text, "note: 2 of 3 test files")).To(BeNumerically(">", strings.Index(text, "project coverage: complete")), "the note follows the coverage line")
		})
	})

	When("the same repository is scanned under --scope all (row 2, all)", func() {
		It("sets complete false, counts the two unlisted tests with their paths and the remedy, and exits 3", func() {
			repo := testsExcludedFromBuild()

			stdout, stderr, exitCode := tsBaselineWithFlag(repo, "--scope", "all")

			report := decodeCoachReport(stdout)
			coverage := report.ProjectCoverage
			Expect(coverage).NotTo(BeNil(), "stdout: %.400s", stdout)
			Expect(coverage.Complete).To(BeFalse(), "%+v", coverage)
			Expect(exitCode).To(Equal(3), "stderr: %s", stderr)
			Expect(diagnosticNamingRootAndCount(coverage, ".", 2)).To(BeTrue(), "%+v", coverage.Diagnostics)
			cause := diagnosticsWithCode(coverage, domain.DiagRootSourcesUnlisted)
			Expect(cause).To(HaveLen(1))
			Expect(cause[0].Message).To(ContainSubstring("src/a.test.ts"))
			Expect(cause[0].Message).To(ContainSubstring("src/b.test.ts"))
			Expect(cause[0].Message).To(ContainSubstring("--scope production"), "the remedy for a test file names the default scope")
			Expect(diagnosticsWithCode(coverage, testSourcesUnlistedCode)).To(BeEmpty(), "the informational line is for production only: %+v", coverage.Diagnostics)
		})
	})

	When("a tsconfig lists every test file, under either scope (row 2, tests included)", func() {
		DescribeTable("stays complete, exits 0, and reports no unlisted diagnostic and no informational line",
			func(scope string) {
				repo := tsRepoWithPolicy(rootPolicy, map[string]string{
					"tsconfig.json": includeEveryTS,
					"src/a.ts":      aSource,
					"src/a.test.ts": aTest,
				})

				stdout, stderr, exitCode := tsBaselineWithFlag(repo, "--scope", scope)

				coverage := decodeCoachReport(stdout).ProjectCoverage
				Expect(coverage).NotTo(BeNil(), "stdout: %.400s", stdout)
				Expect(unlistedDiagnostics(coverage)).To(BeEmpty())
				Expect(diagnosticsWithCode(coverage, testSourcesUnlistedCode)).To(BeEmpty(), "no test file is unlisted: %+v", coverage.Diagnostics)
				Expect(coverage.Complete).To(BeTrue(), "%+v", coverage)
				Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			},
			Entry("production", "production"),
			Entry("all", "all"),
		)
	})

	When("the repository holds no test file (row 2, no tests)", func() {
		It("reports no informational line under --scope production", func() {
			repo := tsRepoWithPolicy(rootPolicy, map[string]string{
				"tsconfig.json": includeEveryTS,
				"src/a.ts":      aSource,
			})

			stdout, _, exitCode := tsBaselineWithFlag(repo)

			coverage := decodeCoachReport(stdout).ProjectCoverage
			Expect(coverage).NotTo(BeNil(), "stdout: %.400s", stdout)
			Expect(diagnosticsWithCode(coverage, testSourcesUnlistedCode)).To(BeEmpty(), "%+v", coverage.Diagnostics)
			Expect(coverage.Counts).NotTo(HaveKey("test_sources_seen"))
			Expect(exitCode).To(Equal(0))
		})
	})

	When("a test file and a production source are both unlisted (row 3)", func() {
		It("sets complete false and counts only the production source under --scope production, beside the informational line", func() {
			repo := tsRepoWithPolicy(rootPolicy, map[string]string{
				"tsconfig.json": includeSrcOnly,
				"src/a.ts":      aSource,
				"lib/b.ts":      "export const B = 1;\n",
				"lib/b.test.ts": aTest,
			})

			stdout, stderr, exitCode := tsBaselineWithFlag(repo)

			coverage := decodeCoachReport(stdout).ProjectCoverage
			Expect(coverage).NotTo(BeNil(), "stdout: %.400s", stdout)
			Expect(diagnosticNamingRootAndCount(coverage, ".", 1)).To(BeTrue(), "the root's diagnostic counts lib/b.ts alone: %+v", coverage.Diagnostics)
			Expect(diagnosticsWithCode(coverage, testSourcesUnlistedCode)).To(HaveLen(1), "%+v", coverage.Diagnostics)
			Expect(coverage.Complete).To(BeFalse(), "%+v", coverage)
			Expect(exitCode).To(Equal(3), "stderr: %s", stderr)
		})

		It("counts both under --scope all", func() {
			repo := tsRepoWithPolicy(rootPolicy, map[string]string{
				"tsconfig.json": includeSrcOnly,
				"src/a.ts":      aSource,
				"lib/b.ts":      "export const B = 1;\n",
				"lib/b.test.ts": aTest,
			})

			stdout, _, _ := tsBaselineWithFlag(repo, "--scope", "all")

			coverage := decodeCoachReport(stdout).ProjectCoverage
			Expect(coverage).NotTo(BeNil(), "stdout: %.400s", stdout)
			Expect(diagnosticNamingRootAndCount(coverage, ".", 2)).To(BeTrue(), "%+v", coverage.Diagnostics)
		})

		It("names the production source's path, and no remedy about the scope, when no test file is unlisted", func() {
			repo := tsRepoWithPolicy(rootPolicy, map[string]string{
				"tsconfig.json": includeSrcOnly,
				"src/a.ts":      aSource,
				"lib/b.ts":      "export const B = 1;\n",
			})

			stdout, _, _ := tsBaselineWithFlag(repo)

			coverage := decodeCoachReport(stdout).ProjectCoverage
			cause := diagnosticsWithCode(coverage, domain.DiagRootSourcesUnlisted)
			Expect(cause).To(HaveLen(1), "%+v", coverage.Diagnostics)
			Expect(cause[0].Message).To(ContainSubstring("lib/b.ts"))
			Expect(cause[0].Message).NotTo(ContainSubstring("--scope"), "no unlisted file is a test file")
		})
	})

	When("a policy layer's only unlisted files are test files (row 6b)", func() {
		files := map[string]string{
			"tsconfig.json":  includeSrcOnly,
			"src/a.ts":       aSource,
			"test/a.test.ts": aTest,
		}

		It("names no layer, stays complete, and exits 0 under --scope production", func() {
			repo := tsRepoWithPolicy(toolingLayerPolicy, files)

			stdout, stderr, exitCode := tsBaselineWithFlag(repo)

			coverage := decodeCoachReport(stdout).ProjectCoverage
			Expect(coverage).NotTo(BeNil(), "stdout: %.400s", stdout)
			Expect(unlistedDiagnostics(coverage)).To(BeEmpty(), "the tooling layer holds a test file only: %+v", coverage.Diagnostics)
			Expect(coverage.Complete).To(BeTrue(), "%+v", coverage)
			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		})

		It("names the layer and the root, sets complete false, and exits 3 under --scope all", func() {
			repo := tsRepoWithPolicy(toolingLayerPolicy, files)

			stdout, stderr, exitCode := tsBaselineWithFlag(repo, "--scope", "all")

			coverage := decodeCoachReport(stdout).ProjectCoverage
			Expect(coverage).NotTo(BeNil(), "stdout: %.400s", stdout)
			Expect(diagnosticNamingLayerAndCount(coverage, "tooling", 1)).To(BeTrue(), "%+v", coverage.Diagnostics)
			Expect(coverage.Complete).To(BeFalse(), "%+v", coverage)
			Expect(exitCode).To(Equal(3), "stderr: %s", stderr)
		})
	})

	DescribeTable("a file under a directory the toolchain does not read is not a first-party source, so it neither flips complete nor is counted, in either scope (exclusion list)",
		func(scope, unreadPath string) {
			repo := tsRepoWithPolicy(rootPolicy, map[string]string{
				"tsconfig.json": includeSrcOnly,
				"src/a.ts":      aSource,
				unreadPath:      "export const U = 1;\n",
			})

			stdout, stderr, exitCode := tsBaselineWithFlag(repo, "--scope", scope)

			coverage := decodeCoachReport(stdout).ProjectCoverage
			Expect(coverage).NotTo(BeNil(), "stdout: %.400s", stdout)
			Expect(unlistedDiagnostics(coverage)).To(BeEmpty(), "%s is not counted: %+v", unreadPath, coverage.Diagnostics)
			Expect(coverage.Complete).To(BeTrue(), "%+v", coverage)
			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		},
		Entry("node_modules, production", "production", "node_modules/pkg/n.ts"),
		Entry("a dot directory, production", "production", ".gen/g.ts"),
		Entry("an underscore directory, production", "production", "_scratch/s.ts"),
		Entry("vendor, production", "production", "vendor/v.ts"),
		Entry("testdata, production", "production", "testdata/t.ts"),
		Entry("node_modules, all", "all", "node_modules/pkg/n.ts"),
		Entry("a dot directory, all", "all", ".gen/g.ts"),
		Entry("an underscore directory, all", "all", "_scratch/s.ts"),
		Entry("vendor, all", "all", "vendor/v.ts"),
		Entry("testdata, all", "all", "testdata/t.ts"),
	)
})

// testSourcesUnlistedCode is the informational diagnostic of #1065, written out here as the contract and not read from
// the production constant.
const testSourcesUnlistedCode = "project_test_sources_unlisted"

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

func diagnosticsWithCode(coverage *domain.Coverage, code string) []domain.Diagnostic {
	var found []domain.Diagnostic
	for _, diagnostic := range coverage.Diagnostics {
		if diagnostic.Code == code {
			found = append(found, diagnostic)
		}
	}
	return found
}
