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

	// #1003's own repositories, as the issue gives them: each production file and each test file holds one
	// state.hidden_input_mutation.
	Describe("#1003's own repositories", func() {
		const issueTypeScript = "export function m(o: { a: number[] }) { o.a = []; }\n"

		runAll := func(repo string) []byte {
			GinkgoHelper()
			stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, "--scope", "all", "--format=json")
			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			return stdout
		}

		It("labels src/app.test.ts test_only and src/app.ts unknown, in the TypeScript repository with no tsconfig", func() {
			repo := newTempGitRepo()
			writeRepoFile(repo, "src/app.ts", issueTypeScript)
			writeRepoFile(repo, "src/app.test.ts", issueTypeScript)
			commitEverything(repo, "typescript")

			stdout := runAll(repo)

			Expect(sourceScopeForPath(stdout, "src/app.test.ts")).To(Equal("test_only"))
			Expect(sourceScopeForPath(stdout, "src/app.ts")).To(Equal("unknown"))
		})

		It("labels the same files the same way with {\"include\":[\"src\"]} and a scripts/build.ts outside it", func() {
			repo := newTempGitRepo()
			writeRepoFile(repo, "tsconfig.json", `{"include":["src"]}`+"\n")
			writeRepoFile(repo, "src/app.ts", issueTypeScript)
			writeRepoFile(repo, "src/app.test.ts", issueTypeScript)
			writeRepoFile(repo, "scripts/build.ts", issueTypeScript)
			commitEverything(repo, "typescript with a tsconfig")

			stdout := runAll(repo)

			Expect(sourceScopeForPath(stdout, "src/app.test.ts")).To(Equal("test_only"))
			Expect(sourceScopeForPath(stdout, "src/app.ts")).To(Equal("unknown"))
			Expect(sourceScopeForPath(stdout, "scripts/build.ts")).To(Equal("unknown"))
		})

		It("keeps g_test.go test_only and g.go unknown in the Go repository, the label the TypeScript files now match", func() {
			repo := newTempGitRepo()
			writeRepoFile(repo, "g.go", "package g\n\ntype O struct{ A []int }\n\nfunc M(o *O) { o.A = nil }\n")
			writeRepoFile(repo, "g_test.go", "package g\n\nfunc N(o *O) { o.A = nil }\n")
			commitEverything(repo, "go")

			stdout := runAll(repo)

			Expect(sourceScopeForPath(stdout, "g_test.go")).To(Equal("test_only"))
			Expect(sourceScopeForPath(stdout, "g.go")).To(Equal("unknown"))
		})
	})

	// A test pattern is a TypeScript one: a Go file whose path matches it is a Go file, and is test_only only as *_test.go.
	Describe("a Go file whose path matches a TypeScript test pattern", func() {
		const goWriter = "package fixture\n\ntype T struct{ F int }\n\nfunc Set(x *T) {\n\tx.F = 1\n}\n"

		It("keeps its Go label under --scope all, beside a TypeScript test file that is test_only", func() {
			repo := newTempGitRepo()
			writeRepoFile(repo, "src/app.test.ts", "export function m(o: { a: number[] }) { o.a = []; }\n")
			writeRepoFile(repo, "__mocks__/m.go", goWriter)
			writeRepoFile(repo, "pkg/__tests__/h.go", goWriter)
			writeRepoFile(repo, "g.go", goWriter)
			commitEverything(repo, "mixed")

			stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, "--scope", "all", "--format=json")

			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			Expect(sourceScopeForPath(stdout, "src/app.test.ts")).To(Equal("test_only"))
			Expect(sourceScopeForPath(stdout, "__mocks__/m.go")).To(Equal("unknown"), "__mocks__/ is a TypeScript test directory, and this is not a TypeScript file")
			Expect(sourceScopeForPath(stdout, "pkg/__tests__/h.go")).To(Equal("unknown"))
			Expect(sourceScopeForPath(stdout, "g.go")).To(Equal("unknown"))
		})
	})
})
