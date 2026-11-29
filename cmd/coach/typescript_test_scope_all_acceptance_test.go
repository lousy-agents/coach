package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

var _ = Describe("coach codesignal --scope all labels a TypeScript file that a test pattern names test_only (#1003)", func() {
	tsconfigs := map[string]string{
		"no tsconfig":                       "",
		"a tsconfig that includes src only": `{"include":["src"]}`,
	}

	for name, tsconfig := range tsconfigs {
		When("the repository has "+name, func() {
			writeTree := func(repo, source string) {
				writeRepoFile(repo, "src/app.ts", source)
				writeRepoFile(repo, "src/app.test.ts", source)
				writeRepoFile(repo, "scripts/build.ts", source)
				if tsconfig != "" {
					writeRepoFile(repo, "tsconfig.json", tsconfig+"\n")
				}
			}

			It("labels the test file test_only and every other file unknown in a baseline, and leaves nothing out", func() {
				repo := newTempGitRepo()
				writeTree(repo, tscOracleFindingSource)
				commitEverything(repo, "tree")

				stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, "--scope", "all", "--format=json")

				Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
				Expect(sourceScopeForPath(stdout, "src/app.test.ts")).To(Equal("test_only"))
				Expect(sourceScopeForPath(stdout, "src/app.ts")).To(Equal("unknown"))
				Expect(sourceScopeForPath(stdout, "scripts/build.ts")).To(Equal("unknown"))
				Expect(decodeCoachReport(stdout).Coverage.Excluded).To(BeEmpty())
			})

			It("labels the changed test file test_only and every other changed file unknown in a diff", func() {
				repo := newTempGitRepo()
				writeTree(repo, tscOracleQuietSource)
				base := commitEverything(repo, "base")
				writeTree(repo, tscOracleFindingSource)
				commitEverything(repo, "head")

				stdout, stderr, exitCode := runCoachCodesignalRaw(repo, base, "--scope=all", "--format=json")

				Expect(exitCode).To(BeElementOf(0, 3), "stderr: %s", stderr)
				Expect(sourceScopeForPath(stdout, "src/app.test.ts")).To(Equal("test_only"))
				Expect(sourceScopeForPath(stdout, "src/app.ts")).To(Equal("unknown"))
				Expect(sourceScopeForPath(stdout, "scripts/build.ts")).To(Equal("unknown"))
				Expect(decodeCoachReport(stdout).Coverage.Excluded).To(BeEmpty())
			})
		})
	}

	When("a test-pattern file sits outside the tsconfig include", func() {
		writeOutsideInclude := func(repo string) {
			writeRepoFile(repo, "tsconfig.json", `{"include":["src"]}`+"\n")
			writeRepoFile(repo, "src/app.ts", tscOracleFindingSource)
			writeRepoFile(repo, "scripts/x.test.ts", tscOracleFindingSource)
		}

		It("is test_only under --scope all, because the pattern decides and the tsconfig does not", func() {
			repo := newTempGitRepo()
			writeOutsideInclude(repo)
			commitEverything(repo, "tree")

			stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, "--scope", "all", "--format=json")

			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			Expect(sourceScopeForPath(stdout, "scripts/x.test.ts")).To(Equal("test_only"))
			Expect(sourceScopeForPath(stdout, "src/app.ts")).To(Equal("unknown"))
		})

		It("is left out as test_only in the default scope, the same label", func() {
			repo := newTempGitRepo()
			writeOutsideInclude(repo)
			commitEverything(repo, "tree")

			report, _ := runCoachCodesignalBaseline(repo)

			Expect(analyzedPathsOf(report)).To(Equal([]string{"src/app.ts"}))
			Expect(report.Coverage.Excluded).To(Equal([]codesignal.CoverageGroup{{Reason: "test_only", Language: "typescript", Count: 1}}))
		})
	})
})
