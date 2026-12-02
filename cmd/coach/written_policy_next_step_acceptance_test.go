package main

import (
	"encoding/json"
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// The line printed after a policy is written says the next step in the order a user can follow it: commit the file, then
// scan with the plain command. A plain scan finds the policy and its language on its own (gate 6, #1136 walkthrough), so
// the step needs no --project-language.
var _ = Describe("The scan the written-policy line names picks up the policy without --project-language", Label("ts-project-backend"), func() {
	It("reads language typescript from the policy and runs the project analysis", func() {
		skipWithoutRealTypeScriptCompiler()
		repo := newTempGitRepo()
		commitFile(repo, "package.json", tsRealCompilerPackageJSON(realTypescriptVersion()))
		installRealTypescriptCompiler(repo, true)
		commitFile(repo, "tsconfig.json", `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10"},"include":["src"]}`+"\n")
		commitFile(repo, "src/a.ts", "export const A = 1;\n")
		_, stderr, _, exitCode := runCoachBinaryWithControllingTerminal(commandPath, repo, envWithout("CI"), "1\napp\nsrc\n\n\n\napprove\n",
			"codesignal", "--baseline", "--project-language", "typescript", "--suggest-project-config")
		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		Expect(string(stderr)).To(ContainSubstring("Next: commit .lousy-agents/coach.json, then coach codesignal --baseline"), "%s", stderr)
		runGitInRepo(repo, "add", ".lousy-agents/coach.json")
		runGitInRepo(repo, "commit", "-q", "-m", "commit the policy")

		stdout, scanStderr, scanExit := runCoachBinary(commandPath, repo, nil, "codesignal", "--baseline", "--format=json", "--no-interactive")

		Expect(scanExit).To(Equal(0), "stderr: %s", scanStderr)
		var report struct {
			Scope struct {
				ProjectLanguage struct {
					Language string `json:"language"`
					Source   string `json:"source"`
				} `json:"project_language"`
			} `json:"scope"`
			ProjectCoverage *struct {
				Complete bool `json:"complete"`
			} `json:"project_coverage"`
		}
		Expect(json.Unmarshal(stdout, &report)).To(Succeed(), "stdout: %.400s", stdout)
		Expect(report.Scope.ProjectLanguage.Language).To(Equal("typescript"))
		Expect(report.Scope.ProjectLanguage.Source).To(Equal("policy"), "the language comes from the policy, with no --project-language")
		Expect(report.ProjectCoverage).NotTo(BeNil(), "the project analysis ran: %.400s", stdout)
	})

	It("ends the instructed path with no warning Coach's own instructions caused", func() {
		skipWithoutRealTypeScriptCompiler()
		repo := newTempGitRepo()
		commitFile(repo, ".gitignore", "node_modules/\n")
		commitFile(repo, "package.json", tsRealCompilerPackageJSON(realTypescriptVersion()))
		installRealTypescriptCompiler(repo, true)
		commitFile(repo, "tsconfig.json", `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10"},"include":["src"]}`+"\n")
		commitFile(repo, "src/a.ts", "export const A = 1;\n")
		_, stderr, _, exitCode := runCoachBinaryWithControllingTerminal(commandPath, repo, envWithout("CI"), "1\napp\nsrc\n\n\n\napprove\n",
			"codesignal", "--baseline", "--project-language", "typescript", "--suggest-project-config")
		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		Expect(os.WriteFile(filepath.Join(repo, "package-lock.json"), []byte("{}\n"), 0o644)).To(Succeed())
		runGitInRepo(repo, "add", ".lousy-agents/coach.json")
		runGitInRepo(repo, "commit", "-q", "-m", "commit the policy")

		stdout, scanStderr, scanExit := runCoachBinary(commandPath, repo, nil, "codesignal", "--baseline", "--no-interactive")

		Expect(scanExit).To(Equal(0), "stderr: %s", scanStderr)
		Expect(string(stdout)).To(ContainSubstring("same as HEAD."), "the policy is the committed one: %s", stdout)
		Expect(string(stdout)).NotTo(ContainSubstring("not committed at HEAD"), "%s", stdout)
		Expect(string(stdout)).NotTo(ContainSubstring("worktree_not_clean"), "the lockfile the install left behind is not a change the scan was expected to read: %s", stdout)
		Expect(string(stdout)).NotTo(ContainSubstring("worktree_report_reflects_committed_head"), "the lockfile the install left behind is not a change the committed report is missing: %s", stdout)
		Expect(string(stdout)).NotTo(ContainSubstring("inspect_diagnostics"), "nothing is left for the reader to resolve: %s", stdout)
	})
})
