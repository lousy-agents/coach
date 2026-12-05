package main

import (
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const textNotSourceTSConfig = `{"compilerOptions":{"module":"esnext","moduleResolution":"bundler","strict":true,"target":"es2022"}}` + "\n"

var _ = Describe("The text verdict for changed paths that are not source Coach analyses", func() {
	When("the only unanalysed changed path is a Markdown file in a Go project", func() {
		It("names it as not source Coach analyses, and does not say the analysis is incomplete", func() {
			repo := newTempGitRepo()
			base := commitFile(repo, "a.go", "package a\n\nfunc A() {}\n")
			commitFile(repo, "docs/notes.md", "# Notes\n\nA documentation change.\n")

			stdout, stderr, exitCode := runCoachCodesignalRaw(repo, base)

			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			Expect(string(stdout)).To(ContainSubstring("Nothing Coach analyses changed: 1 changed path is not source Coach analyses."), "%.600s", stdout)
			Expect(string(stdout)).NotTo(ContainSubstring("No active CodeSignal findings"), "%.600s", stdout)
			Expect(string(stdout)).NotTo(ContainSubstring("incomplete"), "%.600s", stdout)
			Expect(string(stdout)).NotTo(ContainSubstring("was not analyzed"), "%.600s", stdout)
		})
	})

	When("two Markdown files are the only unanalysed changed paths", func() {
		It("counts both as not source Coach analyses, and does not say the analysis is incomplete", func() {
			repo := newTempGitRepo()
			base := commitFile(repo, "a.go", "package a\n")
			commitFile(repo, "docs/one.md", "# One\n")
			commitFile(repo, "docs/two.md", "# Two\n")

			stdout, stderr, exitCode := runCoachCodesignalRaw(repo, base)

			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			Expect(string(stdout)).To(ContainSubstring("Nothing Coach analyses changed: 2 changed paths are not source Coach analyses."), "%.600s", stdout)
			Expect(string(stdout)).NotTo(ContainSubstring("No active CodeSignal findings"), "%.600s", stdout)
			Expect(string(stdout)).NotTo(ContainSubstring("incomplete"), "%.600s", stdout)
		})
	})

	When("a Markdown file changes beside an analysed Go file", func() {
		It("names the Markdown file as not source Coach analyses, and the Go file does not change the note", func() {
			repo := newTempGitRepo()
			base := commitFile(repo, "a.go", "package a\n")
			commitFile(repo, "a.go", "package a\n\nfunc A() {}\n")
			commitFile(repo, "docs/notes.md", "# Notes\n")

			stdout, stderr, exitCode := runCoachCodesignalRaw(repo, base)

			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			Expect(string(stdout)).To(ContainSubstring("No active CodeSignal findings; 1 changed path is not source Coach analyses."), "%.600s", stdout)
			Expect(string(stdout)).NotTo(ContainSubstring("incomplete"), "%.600s", stdout)
		})
	})

	When("a supported Go file that Coach could not analyse is the only unanalysed changed path", func() {
		It("keeps the incomplete verdict with the count of one, and names no not-source clause", func() {
			repo := newTempGitRepo()
			base := commitFile(repo, "a.go", "package a\n")
			commitFile(repo, "empty.go", "")

			stdout, stderr, exitCode := runCoachCodesignalRaw(repo, base)

			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			Expect(string(stdout)).To(ContainSubstring("No active CodeSignal findings, but the analysis is incomplete: 1 path was not analyzed."), "%.600s", stdout)
			Expect(string(stdout)).NotTo(ContainSubstring("not source Coach analyses"), "%.600s", stdout)
		})
	})

	When("a supported Go file that Coach could not analyse sits beside a Markdown file", func() {
		It("counts only the genuinely unanalysed path in the incomplete clause, and names the Markdown file separately", func() {
			repo := newTempGitRepo()
			base := commitFile(repo, "a.go", "package a\n")
			commitFile(repo, "empty.go", "")
			commitFile(repo, "docs/notes.md", "# Notes\n")

			stdout, stderr, exitCode := runCoachCodesignalRaw(repo, base)

			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			Expect(string(stdout)).To(ContainSubstring("No active CodeSignal findings, but the analysis is incomplete: 1 path was not analyzed. 1 changed path is not source Coach analyses."), "%.600s", stdout)
		})
	})

	When("a covered-policy TypeScript project changes only a Markdown file", Label("ts-project-backend"), func() {
		BeforeEach(func() {
			skipWithoutRealTypeScriptCompiler()
		})

		It("states the covered all-clear, then names the Markdown file as not source Coach analyses", func() {
			repo := newTempGitRepo()
			commitFile(repo, ".gitignore", "node_modules/\n")
			commitFile(repo, "package.json", tsRealCompilerPackageJSON(realTypescriptVersion()))
			commitFile(repo, "tsconfig.json", textNotSourceTSConfig)
			commitFile(repo, "pkg/db/d.ts", tsRealDbFile)
			commitFile(repo, "pkg/handlers/h.ts", tsRealHandlersWithoutImport)
			base := commitFile(repo, "project.json", goLayerPolicyConfigJSON)
			installRealTypescriptCompiler(repo, true)
			commitFile(repo, "docs/notes.md", "# Notes\n")

			stdout, stderr, exitCode := runCoachCodesignalRaw(repo, base,
				"--project-config", "project.json", "--project-language", "typescript")

			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			Expect(string(stdout)).To(ContainSubstring("No layer findings in the 2 project files; every one is inside a declared layer; 1 changed path is not source Coach analyses."), "%.600s", stdout)
			Expect(string(stdout)).NotTo(ContainSubstring("Complete scan found no configured covered match"), "%.600s", stdout)
			Expect(string(stdout)).NotTo(ContainSubstring("was not analyzed"), "%.600s", stdout)
		})
	})

	When("a TypeScript project changes only a Markdown file", Label("ts-project-backend"), func() {
		It("names the Markdown file as not source Coach analyses, and does not say the analysis is incomplete", func() {
			repo := newTempGitRepo()
			base := commitFile(repo, "src/index.ts", "export const value: number = 1;\n")
			commitFile(repo, "docs/notes.md", "# Notes\n")

			stdout, stderr, exitCode := runCoachCodesignalRaw(repo, base)

			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			Expect(string(stdout)).To(ContainSubstring("Nothing Coach analyses changed: 1 changed path is not source Coach analyses."), "%.600s", stdout)
			Expect(string(stdout)).NotTo(ContainSubstring("No active CodeSignal findings"), "%.600s", stdout)
			Expect(string(stdout)).NotTo(ContainSubstring("incomplete"), "%.600s", stdout)
		})
	})

	When("an uncommitted Markdown file is read with --worktree", func() {
		It("names it as not source Coach analyses, and does not say the analysis is incomplete", func() {
			repo := newTempGitRepo()
			base := commitFile(repo, "a.go", "package a\n")
			Expect(os.MkdirAll(filepath.Join(repo, "docs"), 0o755)).To(Succeed())
			Expect(os.WriteFile(filepath.Join(repo, "docs", "notes.md"), []byte("# Notes\n"), 0o644)).To(Succeed())

			stdout, stderr, exitCode := runCoachCodesignalRaw(repo, base, "--worktree")

			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			Expect(string(stdout)).To(ContainSubstring("Nothing Coach analyses changed: 1 changed path is not source Coach analyses."), "%.600s", stdout)
			Expect(string(stdout)).NotTo(ContainSubstring("No active CodeSignal findings"), "%.600s", stdout)
			Expect(string(stdout)).NotTo(ContainSubstring("incomplete"), "%.600s", stdout)
		})
	})
})
