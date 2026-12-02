package main

import (
	"fmt"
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

	const separateClause = " To analyse %s, add a separate tsconfig.json under the root, one your build does not use (for example in a tests or config directory; an include may use ../ to reach files outside it), whose include lists %s. A files entry is a literal path, so a glob belongs in include. If it extends another tsconfig, give it its own exclude, because it otherwise inherits that config's exclude, which may be what leaves %s out."
	const commitClause = " Without --worktree, Coach reads tsconfig files from the committed HEAD, so an uncommitted tsconfig edit leaves this cause unchanged: commit the new or edited file before you rerun, or rerun with --worktree, which reads uncommitted edits."
	const buildConsequence = " Adding a file to a build config adds it to that config's type-check, and its rootDir or outDir can reject it, so an edit can change or break the build."
	rootHead := func(files int, named string) (string, string, string, string) {
		pronoun, object, was, noun := "it", "it", "was", "file"
		if files != 1 {
			pronoun, object, was, noun = "them", "them", "were", "files"
		}
		return fmt.Sprintf(`root ".": %d TypeScript %s listed by no tsconfig.json read in this scan %s not analysed (%s).`, files, noun, was, named), pronoun, object, was
	}
	// rootCause is the message of a root whose config reaches none of the unlisted files: the config is not named.
	rootCause := func(files int, named string, optOut bool) string {
		head, pronoun, object, _ := rootHead(files, named)
		message := head
		if optOut {
			message += fmt.Sprintf(" To accept %s as unanalysed, scan with --scope production instead.", pronoun)
		}
		return message + fmt.Sprintf(separateClause, pronoun, object, object) +
			fmt.Sprintf(" Your build's config for the root is not named here, because no single config is known to cover %s.", named) +
			commitClause
	}
	// rootCauseNamed is the message of a root whose config reaches the files and whose exclude leaves them out.
	rootCauseNamed := func(files int, named string, optOut bool) string {
		head, pronoun, object, _ := rootHead(files, named)
		message := head
		if optOut {
			message += fmt.Sprintf(" To accept %s as unanalysed, scan with --scope production instead.", pronoun)
		}
		return message + fmt.Sprintf(separateClause, pronoun, object, object) +
			fmt.Sprintf(" The config that covers %s is tsconfig.json, and its exclude leaves %s out. To analyse %s there instead, take %s out of its exclude.", object, object, object, object) +
			" Check first whether tsconfig.json is used by your build (for example by tsc -b or your bundler)." +
			buildConsequence + commitClause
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
			Expect(note[0].Message).To(Equal("No action is needed at the default scope. Production scope leaves out 3 test files under the policy's roots, which does not affect this result. 2 of them are listed by no tsconfig.json read in this scan, so --scope all would report project coverage incomplete. To analyse them, add a separate tsconfig.json under the root, one your build does not use (for example in a tests or config directory; an include may use ../ to reach files outside it), whose include lists them. A files entry is a literal path, so a glob belongs in include. If it extends another tsconfig, give it its own exclude, because it otherwise inherits that config's exclude, which may be what leaves them out. Without --worktree, Coach reads tsconfig files from the committed HEAD, so an uncommitted tsconfig edit leaves this note unchanged: commit the new or edited file before you rerun, or rerun with --worktree, which reads uncommitted edits. Then scan with --scope all."))
			Expect(coverage.Counts).To(HaveKeyWithValue("test_sources_seen", 3))
			Expect(coverage.Counts).To(HaveKeyWithValue("test_sources_unlisted", 2))
		})

		It("says it on the first screen of the text report, under the project coverage line", func() {
			repo := testsExcludedFromBuild()

			stdout, stderr, exitCode := tsBaselineWithFlag(repo, "--format=text")

			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			text := string(stdout)
			Expect(text).To(ContainSubstring("project coverage: complete"))
			Expect(text).To(MatchRegexp(`(?m)^note \(this result is unaffected\): 2 test files are listed by no tsconfig\.json, so --scope all would report coverage incomplete$`))
			Expect(strings.Index(text, "note (this result is unaffected)")).To(BeNumerically(">", strings.Index(text, "project coverage: complete")), "the note follows the coverage line")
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
			Expect(cause[0].Message).To(Equal(rootCauseNamed(2, "src/a.test.ts, src/b.test.ts", true)))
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
			cause := diagnosticsWithCode(coverage, domain.DiagRootSourcesUnlisted)
			Expect(cause).To(HaveLen(1), "%+v", coverage.Diagnostics)
			Expect(cause[0].Message).To(Equal(rootCause(1, "lib/b.ts", false)), "the root's cause counts lib/b.ts alone, with no opt-out")
			note := diagnosticsWithCode(coverage, testSourcesUnlistedCode)
			Expect(note).To(HaveLen(1), "%+v", coverage.Diagnostics)
			Expect(note[0].Message).To(HavePrefix("No action is needed at the default scope. Production scope leaves out 1 test file under the policy's roots, which does not affect this result. 1 of them is listed by no tsconfig.json"))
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
			cause := diagnosticsWithCode(coverage, domain.DiagRootSourcesUnlisted)
			Expect(cause).To(HaveLen(1), "%+v", coverage.Diagnostics)
			Expect(cause[0].Message).To(Equal(rootCause(2, "lib/b.test.ts, lib/b.ts", true)))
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
			Expect(cause[0].Message).To(Equal(rootCause(1, "lib/b.ts", false)), "no unlisted file is a test file, so no opt-out is offered")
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
			layer := diagnosticsWithCode(coverage, domain.DiagLayerSourcesUnlisted)
			Expect(layer).To(HaveLen(1), "%+v", coverage.Diagnostics)
			Expect(layer[0].Message).To(Equal(`layer "tooling": 1 TypeScript file listed by no tsconfig.json read in this scan was not analysed, so the layer rules did not read it (test/a.test.ts). To accept it as unanalysed, scan with --scope production instead. To analyse it, add a separate tsconfig.json under the root, one your build does not use (for example in a tests or config directory; an include may use ../ to reach files outside it), whose include lists it. A files entry is a literal path, so a glob belongs in include. If it extends another tsconfig, give it its own exclude, because it otherwise inherits that config's exclude, which may be what leaves it out. Without --worktree, Coach reads tsconfig files from the committed HEAD, so an uncommitted tsconfig edit leaves this cause unchanged: commit the new or edited file before you rerun, or rerun with --worktree, which reads uncommitted edits.`))
			Expect(coverage.Complete).To(BeFalse(), "%+v", coverage)
			Expect(exitCode).To(Equal(3), "stderr: %s", stderr)
		})
	})

	DescribeTable("a file under a directory tsc skips by default is neither counted nor flips complete, in either scope (AC6 as amended)",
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
		Entry("node_modules, all", "all", "node_modules/pkg/n.ts"),
		Entry("a dot directory, all", "all", ".gen/g.ts"),
	)

	DescribeTable("TypeScript under vendor, testdata or an underscore directory is first-party, so an unlisted file counts and is named, in either scope (AC6 as amended)",
		func(scope, firstPartyPath string) {
			repo := tsRepoWithPolicy(rootPolicy, map[string]string{
				"tsconfig.json": includeSrcOnly,
				"src/a.ts":      aSource,
				firstPartyPath:  "export const F = 1;\n",
			})

			stdout, stderr, exitCode := tsBaselineWithFlag(repo, "--scope", scope)

			coverage := decodeCoachReport(stdout).ProjectCoverage
			Expect(coverage).NotTo(BeNil(), "stdout: %.400s", stdout)
			cause := diagnosticsWithCode(coverage, domain.DiagRootSourcesUnlisted)
			Expect(cause).To(HaveLen(1), "%s is first-party: %+v", firstPartyPath, coverage.Diagnostics)
			Expect(cause[0].Message).To(Equal(rootCause(1, firstPartyPath, false)))
			Expect(coverage.Complete).To(BeFalse(), "%+v", coverage)
			Expect(exitCode).To(Equal(3), "stderr: %s", stderr)
		},
		Entry("vendor, production", "production", "vendor/v.ts"),
		Entry("testdata, production", "production", "testdata/t.ts"),
		Entry("an underscore directory, production", "production", "_tools/x.ts"),
		Entry("src/vendor, production", "production", "lib/vendor/own.ts"),
		Entry("vendor, all", "all", "vendor/v.ts"),
		Entry("testdata, all", "all", "testdata/t.ts"),
		Entry("an underscore directory, all", "all", "_tools/x.ts"),
		Entry("src/_internal, all", "all", "lib/_internal/i.ts"),
	)

	DescribeTable("a test file or a test directory under vendor, testdata or an underscore directory follows the scope, like any test (AC7 first)",
		func(testPath string) {
			repo := tsRepoWithPolicy(rootPolicy, map[string]string{
				"tsconfig.json": includeSrcOnly,
				"src/a.ts":      aSource,
				testPath:        aTest,
			})

			productionStdout, _, productionExit := tsBaselineWithFlag(repo)
			allStdout, allStderr, allExit := tsBaselineWithFlag(repo, "--scope", "all")

			production := decodeCoachReport(productionStdout).ProjectCoverage
			Expect(production).NotTo(BeNil(), "stdout: %.400s", productionStdout)
			Expect(production.Complete).To(BeTrue(), "%+v", production)
			Expect(productionExit).To(Equal(0))
			Expect(production.Counts).To(HaveKeyWithValue("test_sources_unlisted", 1), "the note counts it: %+v", production.Diagnostics)
			all := decodeCoachReport(allStdout).ProjectCoverage
			Expect(all).NotTo(BeNil(), "stdout: %.400s", allStdout)
			Expect(all.Complete).To(BeFalse(), "%+v", all)
			Expect(allExit).To(Equal(3), "stderr: %s", allStderr)
			cause := diagnosticsWithCode(all, domain.DiagRootSourcesUnlisted)
			Expect(cause).To(HaveLen(1), "%+v", all.Diagnostics)
			Expect(cause[0].Message).To(Equal(rootCause(1, testPath, true)))
		},
		Entry("a test file under an underscore directory", "_tools/a.test.ts"),
		Entry("a test directory under an underscore directory", "_tools/__tests__/a.ts"),
		Entry("a test file under vendor", "vendor/a.test.ts"),
		Entry("a test file under testdata", "testdata/a.spec.ts"),
	)

	DescribeTable("a declaration file never counts as unanalysed source, in either scope",
		func(scope string) {
			repo := tsRepoWithPolicy(rootPolicy, map[string]string{
				"tsconfig.json":  includeSrcOnly,
				"src/a.ts":       aSource,
				"types/api.d.ts": "export interface Api { id: string }\n",
			})

			stdout, stderr, exitCode := tsBaselineWithFlag(repo, "--scope", scope)

			coverage := decodeCoachReport(stdout).ProjectCoverage
			Expect(coverage).NotTo(BeNil(), "stdout: %.400s", stdout)
			Expect(unlistedDiagnostics(coverage)).To(BeEmpty(), "%+v", coverage.Diagnostics)
			Expect(coverage.Complete).To(BeTrue(), "%+v", coverage)
			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		},
		Entry("production", "production"),
		Entry("all", "all"),
	)

	DescribeTable("a test-pattern directory that starts with an underscore is decided by the scope, not by the underscore exclusion (AC6 clarification)",
		func(directory string) {
			repo := tsRepoWithPolicy(rootPolicy, map[string]string{
				"tsconfig.json": includeSrcOnly,
				"src/a.ts":      aSource,
				directory:       aTest,
			})

			productionStdout, _, productionExit := tsBaselineWithFlag(repo)
			allStdout, allStderr, allExit := tsBaselineWithFlag(repo, "--scope", "all")

			production := decodeCoachReport(productionStdout).ProjectCoverage
			Expect(production).NotTo(BeNil(), "stdout: %.400s", productionStdout)
			Expect(production.Complete).To(BeTrue(), "%+v", production)
			Expect(productionExit).To(Equal(0))
			Expect(production.Counts).To(HaveKeyWithValue("test_sources_unlisted", 1), "the note counts it: %+v", production.Diagnostics)
			all := decodeCoachReport(allStdout).ProjectCoverage
			Expect(all).NotTo(BeNil(), "stdout: %.400s", allStdout)
			Expect(all.Complete).To(BeFalse(), "%+v", all)
			Expect(allExit).To(Equal(3), "stderr: %s", allStderr)
			cause := diagnosticsWithCode(all, domain.DiagRootSourcesUnlisted)
			Expect(cause).To(HaveLen(1), "%+v", all.Diagnostics)
			Expect(cause[0].Message).To(Equal(rootCause(1, directory, true)))
		},
		Entry("__tests__", "lib/__tests__/c.ts"),
		Entry("__mocks__", "lib/__mocks__/m.ts"),
	)

	When("the scan is a diff, both sides read with the same scope (--base)", func() {
		twoCommits := func() (repo, base string) {
			repo = testsExcludedFromBuild()
			base = runGitInRepo(repo, "rev-parse", "HEAD")
			commitFile(repo, "src/d.ts", "export const D = 1;\n")
			return repo, base
		}
		diff := func(repo, base, scope string) (*domain.Coverage, *domain.Coverage, int) {
			stdout, _, exitCode := runCoachCodesignalRaw(repo, base, "--project-language", "typescript", "--no-interactive", "--format=json", "--fail-on-incomplete-coverage", "--scope", scope)
			report := decodeCoachReport(stdout)
			Expect(report.ProjectCoverage).NotTo(BeNil(), "stdout: %.400s", stdout)
			return report.ProjectCoverage, report.BaseProjectCoverage, exitCode
		}

		It("is complete on both sides under --scope production, with the note on the head", func() {
			repo, base := twoCommits()

			head, baseCoverage, exitCode := diff(repo, base, "production")

			Expect(head.Complete).To(BeTrue(), "%+v", head)
			Expect(diagnosticsWithCode(head, testSourcesUnlistedCode)).To(HaveLen(1))
			Expect(baseCoverage).To(BeNil(), "the base is complete, so the report carries no base coverage")
			Expect(exitCode).To(Equal(0))
		})

		It("is incomplete on both sides under --scope all, and exits 3", func() {
			repo, base := twoCommits()

			head, baseCoverage, exitCode := diff(repo, base, "all")

			Expect(head.Complete).To(BeFalse(), "%+v", head)
			Expect(baseCoverage).NotTo(BeNil(), "the base reads the same tests as the head under the same scope")
			Expect(baseCoverage.Complete).To(BeFalse(), "%+v", baseCoverage)
			Expect(exitCode).To(Equal(3))
		})
	})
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
