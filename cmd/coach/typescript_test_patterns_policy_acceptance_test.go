package main

import (
	"sort"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

const tsPolicyPatternsPolicyPath = ".lousy-agents/coach.json"

var (
	// Files that the fixed default patterns leave analyzed (#967) and that a policy may declare as tests (#970).
	tsPolicyDeclaredTests = []string{"e2e/flow.ts", "packages/ui/src/Button.stories.tsx", "src/login.e2e.ts"}
	tsPolicyDefaultTests  = []string{"src/__tests__/legacy.ts", "src/app.spec.ts", "src/app.test.tsx"}
	tsPolicyOtherSources  = []string{"scripts/build.ts", "src/app.ts", "test/helper.ts"}
)

func tsPolicyWithPatterns(patternsJSON string) string {
	return `{"schema_version":"1","roots":["."],"typescript_test_patterns":` + patternsJSON + "}\n"
}

func writeTSPolicyTree(repo, policy, source string) {
	GinkgoHelper()
	for _, group := range [][]string{tsPolicyDeclaredTests, tsPolicyDefaultTests, tsPolicyOtherSources} {
		for _, path := range group {
			writeRepoFile(repo, path, source)
		}
	}
	if policy != "" {
		writeRepoFile(repo, tsPolicyPatternsPolicyPath, policy)
	}
}

func joinedSorted(groups ...[]string) []string {
	var all []string
	for _, group := range groups {
		all = append(all, group...)
	}
	sort.Strings(all)
	return all
}

var _ = Describe("coach codesignal: a project policy may declare extra TypeScript test patterns (#970)", func() {
	const declared = `["e2e/**","*.e2e.ts","**/*.stories.tsx"]`

	When("the policy declares typescript_test_patterns", func() {
		It("labels the files they name test_only on a baseline scan, keeps the default patterns, and analyzes everything else", func() {
			repo := newTempGitRepo()
			writeTSPolicyTree(repo, tsPolicyWithPatterns(declared), tscOracleFindingSource)
			commitEverything(repo, "tree")

			stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, "--format=json")

			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			report := decodeCoachReport(stdout)
			Expect(analyzedPathsOf(report)).To(Equal(joinedSorted(tsPolicyOtherSources)))
			Expect(report.Coverage.Excluded).To(Equal([]codesignal.CoverageGroup{
				{Reason: "test_only", Language: "tsx", Count: 2},
				{Reason: "test_only", Language: "typescript", Count: 4},
			}))
		})

		It("labels the changed files they name test_only on a diff scan", func() {
			repo := newTempGitRepo()
			writeTSPolicyTree(repo, tsPolicyWithPatterns(declared), tscOracleQuietSource)
			base := commitEverything(repo, "base")
			writeTSPolicyTree(repo, tsPolicyWithPatterns(declared), tscOracleFindingSource)
			commitEverything(repo, "head")

			stdout, stderr, exitCode := runCoachCodesignalRaw(repo, base, "--format=json")

			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			report := decodeCoachReport(stdout)
			Expect(analyzedPathsOf(report)).To(Equal(joinedSorted(tsPolicyOtherSources)))
		})

		It("labels them test_only under --scope all and leaves nothing out", func() {
			repo := newTempGitRepo()
			writeTSPolicyTree(repo, tsPolicyWithPatterns(declared), tscOracleFindingSource)
			commitEverything(repo, "tree")

			stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, "--scope", "all", "--format=json")

			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			report := decodeCoachReport(stdout)
			Expect(pathsWithScope(report, "test_only")).To(Equal(joinedSorted(tsPolicyDeclaredTests, tsPolicyDefaultTests)))
			Expect(report.Coverage.Excluded).To(BeEmpty())
		})
	})

	When("the policy declares no typescript_test_patterns", func() {
		It("analyzes the files that only a declared pattern would hide, as before", func() {
			repo := newTempGitRepo()
			writeTSPolicyTree(repo, `{"schema_version":"1","roots":["."]}`+"\n", tscOracleFindingSource)
			commitEverything(repo, "tree")

			stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, "--format=json")

			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			report := decodeCoachReport(stdout)
			Expect(analyzedPathsOf(report)).To(Equal(joinedSorted(tsPolicyDeclaredTests, tsPolicyOtherSources)))
		})
	})

	When("the policy declares a pattern that is not valid", func() {
		DescribeTable("exits 2, names the key and the pattern, and writes no report",
			func(patternsJSON, wantInMessage string) {
				repo := newTempGitRepo()
				writeTSPolicyTree(repo, tsPolicyWithPatterns(patternsJSON), tscOracleFindingSource)
				commitEverything(repo, "tree")

				stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, "--format=json")

				Expect(exitCode).To(Equal(2), "stderr: %s", stderr)
				Expect(stdout).To(BeEmpty())
				Expect(string(stderr)).To(ContainSubstring("typescript_test_patterns"))
				Expect(string(stderr)).To(ContainSubstring(wantInMessage))
			},
			Entry("an empty pattern", `[""]`, "must be a non-empty"),
			Entry("an absolute pattern", `["/e2e/**"]`, `"/e2e/**"`),
			Entry("a pattern that climbs out of the repository", `["../e2e/**"]`, `"../e2e/**"`),
			Entry("a pattern with a backslash", `["e2e\\**"]`, "backslash"),
			Entry("a pattern with an empty segment", `["e2e//a.ts"]`, `"e2e//a.ts"`),
			Entry("a duplicate pattern", `["e2e/**","e2e/**"]`, "duplicate"),
			Entry("a value that is not a list of strings", `"e2e/**"`, "cannot unmarshal"),
		)
	})
})
