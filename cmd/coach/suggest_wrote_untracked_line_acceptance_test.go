package main

import (
	"encoding/json"
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const wroteUntrackedPolicyLine = "coach codesignal: wrote .lousy-agents/coach.json (untracked). The next scan reads it from disk; commit it to share it. Next: coach codesignal --baseline"

const wroteReplacesCommittedPolicyLine = "coach codesignal: wrote .lousy-agents/coach.json (it replaces the committed copy). The next scan reads it from disk; commit it to share it. Next: coach codesignal --baseline"

// Approving a TypeScript --suggest-project-config candidate says what was written, where, and the next step. The
// "(untracked)" word is only printed when the file really is untracked. The claim that the next scan reads the file from
// disk is checked, not assumed, by running that next scan.
var _ = Describe("Approving a TypeScript --suggest-project-config candidate names the file it wrote and the next step", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	It("writes the policy untracked, prints the line on stderr, and the next scan reads that file from disk", func() {
		repo := newTempGitRepo()
		commitFile(repo, "package.json", tsRealCompilerPackageJSON(realTypescriptVersion()))
		installRealTypescriptCompiler(repo, true)
		commitFile(repo, "tsconfig.json", `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10"}}`+"\n")
		commitFile(repo, "src/a.ts", "export const A = 1;\n")

		_, stderr, _, exitCode := runCoachBinaryWithControllingTerminal(commandPath, repo, stubToolchainEnv(pathWithStubNode("v24.9.9")), discoveredAuthoringSessionAnswers,
			"codesignal", "--baseline", "--suggest-project-config", "--project-language", "typescript")

		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		_, err := os.ReadFile(filepath.Join(repo, coachConfigPath))
		Expect(err).NotTo(HaveOccurred(), "approval writes the canonical policy; stderr: %s", stderr)
		Expect(string(stderr)).To(ContainSubstring(wroteUntrackedPolicyLine), "the terminal capture prefixes the line with the prompt marker, so match the line's text: stderr: %s", stderr)
		Expect(gitStatusPorcelain(repo)).To(ContainSubstring("?? .lousy-agents/"), "the line says (untracked), so the file must be untracked")

		stdout, nextStderr, nextExit := runCoachCodesignalBaselineRaw(repo, "--format=json")
		Expect(nextExit).To(Equal(0), "stderr: %s", nextStderr)
		var report struct {
			Scope struct {
				Policy *struct {
					Path        string `json:"path"`
					MatchesHead bool   `json:"matches_head"`
					Cause       string `json:"cause"`
				} `json:"policy"`
			} `json:"scope"`
		}
		Expect(json.Unmarshal(stdout, &report)).To(Succeed(), "stdout: %.400s", stdout)
		Expect(report.Scope.Policy).NotTo(BeNil(), "the next scan must read the untracked policy from disk")
		Expect(report.Scope.Policy.Path).To(Equal(coachConfigPath))
		Expect(report.Scope.Policy.MatchesHead).To(BeFalse(), "the policy is not committed")
		Expect(report.Scope.Policy.Cause).To(Equal("not_committed"))
	})

	It("says it replaces the committed copy, and never says untracked, when the policy is committed at HEAD and missing on disk", func() {
		repo := newTempGitRepo()
		commitFile(repo, "package.json", tsRealCompilerPackageJSON(realTypescriptVersion()))
		installRealTypescriptCompiler(repo, true)
		commitFile(repo, "tsconfig.json", `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10"}}`+"\n")
		commitFile(repo, "src/a.ts", "export const A = 1;\n")
		commitFile(repo, coachConfigPath, `{"schema_version":"1","roots":["."]}`+"\n")
		Expect(os.Remove(filepath.Join(repo, coachConfigPath))).To(Succeed())

		_, stderr, _, exitCode := runCoachBinaryWithControllingTerminal(commandPath, repo, stubToolchainEnv(pathWithStubNode("v24.9.9")), discoveredAuthoringSessionAnswers,
			"codesignal", "--baseline", "--suggest-project-config", "--project-language", "typescript")

		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		Expect(string(stderr)).To(ContainSubstring(wroteReplacesCommittedPolicyLine), "the index holds the committed entry, so the line says what the file replaces: stderr: %s", stderr)
		Expect(string(stderr)).NotTo(ContainSubstring("(untracked)"), "the file is tracked at HEAD, so it is not untracked: stderr: %s", stderr)
	})
})
