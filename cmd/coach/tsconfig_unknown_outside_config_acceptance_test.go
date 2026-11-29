package main

import (
	"sort"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

// A TypeScript file the tsconfig does not select, and that no test pattern names, is `unknown` and is analyzed, as a
// Go file whose build membership is unknown is (#281). Only a file the tsconfig selects is `production`. A file a test
// pattern names is `test_only` whatever the tsconfig selects; typescript_test_patterns_acceptance_test.go covers that.

func pathsWithScope(report *codesignal.Report, scope string) []string {
	seen := map[string]bool{}
	paths := []string{}
	for _, signal := range report.Signals {
		if signal.SourceScope == scope && !seen[signal.Path] {
			seen[signal.Path] = true
			paths = append(paths, signal.Path)
		}
	}
	sort.Strings(paths)
	return paths
}

// nonTestFiles are the files of tscOracleTree that no test pattern names.
func nonTestFiles(paths []string) []string {
	rest := []string{}
	for _, path := range paths {
		if !strings.HasSuffix(path, ".test.ts") {
			rest = append(rest, path)
		}
	}
	sort.Strings(rest)
	return rest
}

func except(paths, removed []string) []string {
	gone := map[string]bool{}
	for _, path := range removed {
		gone[path] = true
	}
	rest := []string{}
	for _, path := range paths {
		if !gone[path] {
			rest = append(rest, path)
		}
	}
	sort.Strings(rest)
	return rest
}

var outsideConfigRows = []tscOracleRow{
	{name: "include src", tsconfig: `{"include":["src"]}`, want: []string{"src/a.ts", "src/b.ts", "src/sub/s.ts", "src/x.tsx"}},
	{name: "include src, exclude src/sub", tsconfig: `{"include":["src"],"exclude":["src/sub"]}`, want: []string{"src/a.ts", "src/b.ts", "src/x.tsx"}},
	{name: "exclude dist", tsconfig: `{"exclude":["dist"]}`, want: []string{"lib/l.ts", "root.ts", "scripts/build.ts", "src/a.ts", "src/b.ts", "src/sub/s.ts", "src/x.tsx", "test/t.test.ts", "v1.2/d.ts", "v1.2/sub/e.ts"}},
	{name: "files scripts/build.ts only", tsconfig: `{"files":["scripts/build.ts"]}`, want: []string{"scripts/build.ts"}},
	{name: "include a directory that holds nothing", tsconfig: `{"include":["nothing"]}`, want: []string{}},
	{name: "files with a glob entry, which tsc rejects and selects nothing for", tsconfig: `{"files":["src/*.ts"]}`, want: []string{}},
}

func outsideConfigEntries() []TableEntry {
	entries := make([]TableEntry, 0, len(outsideConfigRows))
	for _, row := range outsideConfigRows {
		entries = append(entries, Entry(row.name, row))
	}
	return entries
}

// expectOutsideConfig checks the three sets a report splits tscOracleTree into: the non-test files the tsconfig selects
// are production, every other non-test file is unknown, and the one test file is left out under its own reason.
func expectOutsideConfig(report *codesignal.Report, row tscOracleRow) {
	GinkgoHelper()
	selected := nonTestFiles(row.want)
	Expect(pathsWithScope(report, "production")).To(Equal(selected))
	Expect(pathsWithScope(report, "unknown")).To(Equal(except(nonTestFiles(tscOracleTree), selected)))
	Expect(analyzedPathsOf(report)).To(Equal(nonTestFiles(tscOracleTree)))
	Expect(report.Coverage.Excluded).To(Equal([]codesignal.CoverageGroup{{Reason: "test_only", Language: "typescript", Count: 1}}))
}

var _ = Describe("coach codesignal: a TypeScript file outside the tsconfig is unknown, not test_only (#281)", func() {
	DescribeTable("--baseline analyzes every non-test file, and only the files the tsconfig selects are production",
		func(row tscOracleRow) {
			repo := newTempGitRepo()
			writeTSCOracleTree(repo, row, tscOracleFindingSource)
			commitEverything(repo, "tree")

			report, _ := runCoachCodesignalBaseline(repo)

			expectOutsideConfig(report, row)
		},
		outsideConfigEntries(),
	)

	DescribeTable("--base analyzes every changed non-test file, and only the files the tsconfig selects are production",
		func(row tscOracleRow) {
			repo := newTempGitRepo()
			writeTSCOracleTree(repo, row, tscOracleQuietSource)
			base := commitEverything(repo, "base")
			writeTSCOracleTree(repo, row, tscOracleFindingSource)
			commitEverything(repo, "head")

			report, _ := runCoachCodesignal(repo, base)

			expectOutsideConfig(report, row)
		},
		outsideConfigEntries(),
	)

	When("the tsconfig lists files with a glob, which tsc rejects and selects nothing for (files_not_globbed)", func() {
		const tsconfig = `{"files":["src/*.ts"]}` + "\n"

		It("does not print a false all-clear in the text report of --baseline", func() {
			repo := newTempGitRepo()
			commitFile(repo, "tsconfig.json", tsconfig)
			commitFile(repo, "src/a.ts", tscOracleFindingSource)
			commitFile(repo, "src/b.ts", tscOracleFindingSource)

			stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo)

			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			text := string(stdout)
			Expect(text).NotTo(ContainSubstring("No active CodeSignal findings."))
			Expect(text).To(ContainSubstring("src/a.ts"))
			Expect(text).To(ContainSubstring("src/b.ts"))
		})

		It("analyzes both files as unknown in the JSON report of --baseline", func() {
			repo := newTempGitRepo()
			commitFile(repo, "tsconfig.json", tsconfig)
			commitFile(repo, "src/a.ts", tscOracleFindingSource)
			commitFile(repo, "src/b.ts", tscOracleFindingSource)

			report, _ := runCoachCodesignalBaseline(repo)

			Expect(report.Summary.FilesAnalyzed).To(Equal(2))
			Expect(pathsWithScope(report, "unknown")).To(Equal([]string{"src/a.ts", "src/b.ts"}))
		})

		It("does not hide the changed files from --base", func() {
			repo := newTempGitRepo()
			commitFile(repo, "tsconfig.json", tsconfig)
			base := commitFile(repo, "src/a.ts", tscOracleQuietSource)
			commitFile(repo, "src/b.ts", tscOracleQuietSource)
			commitFile(repo, "src/a.ts", tscOracleFindingSource)
			commitFile(repo, "src/b.ts", tscOracleFindingSource)

			report, _ := runCoachCodesignal(repo, base)

			Expect(pathsWithScope(report, "unknown")).To(Equal([]string{"src/a.ts", "src/b.ts"}))
		})
	})

	// Pins: each holds on main as well and must keep holding.
	When("the tsconfig selects a file", func() {
		It("keeps it production, as the #937 repro with include src does", func() {
			repo := newTempGitRepo()
			commitFile(repo, "tsconfig.json", `{"include":["src"]}`+"\n")
			commitFile(repo, "src/a.ts", tscOracleFindingSource)

			report, _ := runCoachCodesignalBaseline(repo)

			Expect(pathsWithScope(report, "production")).To(Equal([]string{"src/a.ts"}))
		})
	})

	When("the repository has no tsconfig", func() {
		It("keeps a non-test TypeScript file unknown and analyzed", func() {
			repo := newTempGitRepo()
			commitFile(repo, "src/a.ts", tscOracleFindingSource)

			report, _ := runCoachCodesignalBaseline(repo)

			Expect(pathsWithScope(report, "unknown")).To(Equal([]string{"src/a.ts"}))
		})
	})

	When("--scope all is given", func() {
		It("analyzes every TypeScript file as unknown whatever the tsconfig selects", func() {
			repo := newTempGitRepo()
			commitFile(repo, "tsconfig.json", `{"include":["src"]}`+"\n")
			commitFile(repo, "src/a.ts", tscOracleFindingSource)
			commitFile(repo, "lib/l.ts", tscOracleFindingSource)

			stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, "--scope", "all", "--format=json")

			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			Expect(sourceScopeForPath(stdout, "src/a.ts")).To(Equal("unknown"))
			Expect(sourceScopeForPath(stdout, "lib/l.ts")).To(Equal("unknown"))
		})
	})

	When("the repository holds Go as well as TypeScript", func() {
		It("still hides a Go _test.go file in the default scope and labels it test_only under --scope all", func() {
			repo := newTempGitRepo()
			commitFile(repo, "go.mod", "module example.com/mixed\n\ngo 1.25\n")
			commitFile(repo, "tsconfig.json", `{"include":["src"]}`+"\n")
			commitFile(repo, "shipping.go", "package mixed\n\nfunc Update(input *int) {\n\t*input = 1\n}\n")
			commitFile(repo, "shipping_test.go", "package mixed\n\nfunc TestUpdate(input *int) {\n\t*input = 1\n}\n")
			commitFile(repo, "src/a.ts", tscOracleFindingSource)

			report, _ := runCoachCodesignalBaseline(repo)
			Expect(signalsForPath(report, "shipping_test.go")).To(BeEmpty())
			Expect(signalsForPath(report, "shipping.go")).To(HaveLen(1))

			stdout, _, _ := runCoachCodesignalBaselineRaw(repo, "--scope", "all", "--format=json")
			Expect(sourceScopeForPath(stdout, "shipping_test.go")).To(Equal("test_only"))
		})
	})
})
