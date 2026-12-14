package main

import (
	"os"
	"path/filepath"
	"sort"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

// A TypeScript file is test_only when a test pattern names it: *.test.ts(x), *.spec.ts(x), *.cy.ts(x), or a path
// with a __tests__ or __mocks__ directory. The tsconfig does not decide that (#281). Every other file is analyzed: production
// when the tsconfig selects it, unknown otherwise.
var (
	tsPatternTestFiles = []string{
		"cypress/component/Button.cy.tsx", "cypress/e2e/login.cy.ts", "lib/deep/__tests__/x/y.ts", "src/__mocks__/m.ts",
		"src/__tests__/legacy.ts", "src/app.spec.ts", "src/app.spec.tsx", "src/app.test.ts", "src/app.test.tsx",
	}
	// Files that look like tests to a careless matcher and are not: they stay analyzed.
	tsPatternDecoys = []string{
		"scripts/build.ts", "src/Button.stories.tsx", "src/__tests__x/a.ts", "src/api.e2e.ts", "src/app.test.tsconfig.ts", "src/contest.ts", "src/cy.ts", "src/latest.ts",
		"src/mytests/helper.ts", "src/protest.tsx", "src/spec.ts", "src/test.ts", "src/tests__/a.ts", "test/helper.ts",
	}
	tsPatternProduction = []string{"src/app.ts"}
	tsPatternExcluded   = []codesignal.CoverageGroup{
		{Reason: "test_only", Language: "tsx", Count: 3},
		{Reason: "test_only", Language: "typescript", Count: 6},
	}
)

func writeRepoFile(repo, path, content string) {
	GinkgoHelper()
	full := filepath.Join(repo, filepath.FromSlash(path))
	Expect(os.MkdirAll(filepath.Dir(full), 0o755)).To(Succeed())
	Expect(os.WriteFile(full, []byte(content), 0o644)).To(Succeed())
}

type tsPatternRow struct {
	name string
	// tsconfig is empty for a repository with none.
	tsconfig string
	// selected are the non-test files the tsconfig selects: they are production, and every other non-test file is unknown.
	selected []string
}

func sortedCopy(paths []string) []string {
	copied := append([]string{}, paths...)
	sort.Strings(copied)
	return copied
}

func tsPatternNonTests() []string {
	files := append(append([]string{}, tsPatternDecoys...), tsPatternProduction...)
	sort.Strings(files)
	return files
}

func tsPatternRows() []TableEntry {
	underSrc := []string{"src/Button.stories.tsx", "src/__tests__x/a.ts", "src/app.test.tsconfig.ts", "src/app.ts", "src/api.e2e.ts", "src/contest.ts", "src/cy.ts", "src/latest.ts", "src/mytests/helper.ts", "src/protest.tsx", "src/spec.ts", "src/test.ts", "src/tests__/a.ts"}
	rows := []tsPatternRow{
		{name: "no tsconfig", selected: []string{}},
		{name: "a tsconfig that selects everything", tsconfig: `{}`, selected: tsPatternNonTests()},
		{name: "include src", tsconfig: `{"include":["src"]}`, selected: underSrc},
		{name: "include src that also excludes *.test.ts (config_excludes_tests)", tsconfig: `{"include":["src/**/*"],"exclude":["**/*.test.ts"]}`, selected: underSrc},
		{name: "a solution-style root that selects nothing", tsconfig: `{"files":[],"references":[{"path":"packages/a"}]}`, selected: []string{}},
	}
	entries := make([]TableEntry, 0, len(rows))
	for _, row := range rows {
		entries = append(entries, Entry(row.name, row))
	}
	return entries
}

func writeTSPatternTree(repo string, row tsPatternRow, source string) {
	GinkgoHelper()
	files := append(append(append([]string{}, tsPatternTestFiles...), tsPatternDecoys...), tsPatternProduction...)
	for _, path := range files {
		writeRepoFile(repo, path, source)
	}
	if row.tsconfig != "" {
		writeRepoFile(repo, "tsconfig.json", row.tsconfig+"\n")
	}
}

func expectTSPatternReport(report *codesignal.Report, row tsPatternRow) {
	GinkgoHelper()
	nonTests := tsPatternNonTests()
	selected := map[string]bool{}
	for _, path := range row.selected {
		selected[path] = true
	}
	production, unknown := []string{}, []string{}
	for _, path := range nonTests {
		if selected[path] {
			production = append(production, path)
		} else {
			unknown = append(unknown, path)
		}
	}
	Expect(pathsWithScope(report, "production")).To(Equal(production))
	Expect(pathsWithScope(report, "unknown")).To(Equal(unknown))
	Expect(analyzedPathsOf(report)).To(Equal(nonTests), "no test file is analyzed, and every other file is")
	Expect(report.Coverage.Excluded).To(Equal(tsPatternExcluded), "the reason and the count of what was left out")
}

var _ = Describe("coach codesignal: TypeScript test patterns decide test_only, whatever the tsconfig says (#281)", func() {
	DescribeTable("--baseline hides the files a test pattern names and analyzes every other file",
		func(row tsPatternRow) {
			repo := newTempGitRepo()
			writeTSPatternTree(repo, row, tscOracleFindingSource)
			commitEverything(repo, "tree")

			report, _ := runCoachCodesignalBaseline(repo)

			expectTSPatternReport(report, row)
		},
		tsPatternRows(),
	)

	DescribeTable("--base hides the changed files a test pattern names and analyzes every other changed file",
		func(row tsPatternRow) {
			repo := newTempGitRepo()
			writeTSPatternTree(repo, row, tscOracleQuietSource)
			base := commitEverything(repo, "base")
			writeTSPatternTree(repo, row, tscOracleFindingSource)
			commitEverything(repo, "head")

			report, _ := runCoachCodesignal(repo, base)

			expectTSPatternReport(report, row)
		},
		tsPatternRows(),
	)

	// Pin: holds on main as well and must keep holding, except that test-pattern files read test_only under --scope all (#1003).
	When("--scope all is given", func() {
		It("analyzes every file, test patterns included, labels the test files test_only and the others unknown, and leaves nothing out (#1003)", func() {
			row := tsPatternRow{tsconfig: `{"include":["src"]}`}
			repo := newTempGitRepo()
			writeTSPatternTree(repo, row, tscOracleFindingSource)
			commitEverything(repo, "tree")

			stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, "--scope", "all", "--format=json")

			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			report := decodeCoachReport(stdout)
			everything := append(append([]string{}, tsPatternTestFiles...), tsPatternNonTests()...)
			sort.Strings(everything)
			Expect(analyzedPathsOf(report)).To(Equal(everything))
			Expect(pathsWithScope(report, "test_only")).To(Equal(sortedCopy(tsPatternTestFiles)))
			Expect(pathsWithScope(report, "unknown")).To(Equal(tsPatternNonTests()))
			Expect(report.Coverage.Excluded).To(BeEmpty())
		})
	})
})

var _ = Describe("a Cypress spec outside the tsconfig's include is a test, not an unlisted source (#281)", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	It("keeps project_coverage complete and exits 0 with --fail-on-incomplete-coverage", func() {
		repo := newTempGitRepo()
		commitFile(repo, "package.json", tsRealCompilerPackageJSON(realTypescriptVersion()))
		commitFile(repo, "tsconfig.json", `{"compilerOptions":{"module":"esnext","moduleResolution":"bundler","noEmit":true},"include":["src"]}`+"\n")
		commitFile(repo, "src/app.ts", "export const a = 1;\n")
		commitFile(repo, "cypress/e2e/login.cy.ts", "export const login = 1;\n")
		installRealTypescriptCompiler(repo, true)
		commitFile(repo, "project.json", `{"schema_version":"1","roots":["."]}`+"\n")

		report := decodeCoachReport(scanTypeScriptBaseline(repo, "--fail-on-incomplete-coverage"))

		Expect(report.ProjectCoverage.Complete).To(BeTrue(), "causes: %v", report.IncompleteCauses)
	})
})
