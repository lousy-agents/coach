package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// When no source Coach analyses changed, the text verdict leads with that scope instead of "No active CodeSignal
// findings", which would read as a clean bill for code nobody read. The sentence stays where an analysed source changed,
// and the exit code and the JSON do not move.
//
// Rows labelled "red" fail before the change; rows labelled "guard" or "known gap" assert what already holds.
var _ = Describe("The text verdict when no source Coach analyses changed", func() {
	const nothingAnalysed = "Nothing Coach analyses changed: 1 changed path is not source Coach analyses."

	DescribeTable("red: a diff that changes only a language Coach does not analyse leads with the scope",
		func(path, contents string) {
			repo := newTempGitRepo()
			base := commitFile(repo, "a.go", "package a\n")
			commitFile(repo, path, contents)

			stdout, stderr, exitCode := runCoachCodesignalRaw(repo, base)

			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			Expect(string(stdout)).To(ContainSubstring(nothingAnalysed), "%.600s", stdout)
			Expect(string(stdout)).NotTo(ContainSubstring("No active CodeSignal findings"), "%.600s", stdout)
			Expect(string(stdout)).NotTo(ContainSubstring("incomplete"), "%.600s", stdout)
		},
		Entry("a Python file", "tool.py", "print(1)\n"),
		Entry("a Rust file", "src/main.rs", "fn main() {}\n"),
		Entry("a JavaScript file in a Go repository", "web/app.js", "export const a = 1;\n"),
		Entry("a plain-text file", "notes.txt", "notes\n"),
	)

	It("red: the strict flag still exits 0, because the sentence is only a different lead", func() {
		repo := newTempGitRepo()
		base := commitFile(repo, "a.go", "package a\n")
		commitFile(repo, "docs/notes.md", "# Notes\n")

		stdout, stderr, exitCode := runCoachCodesignalRaw(repo, base, "--fail-on-incomplete-coverage")

		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		Expect(string(stdout)).To(ContainSubstring(nothingAnalysed), "%.600s", stdout)
	})

	It("guard: deleting an analysed Go file keeps the sentence, because the file counts as analysed", func() {
		repo := newTempGitRepo()
		commitFile(repo, "a.go", "package a\n")
		base := commitFile(repo, "b.go", "package a\n\nfunc B() {}\n")
		removeFile(repo, "b.go")

		stdout, stderr, exitCode := runCoachCodesignalRaw(repo, base)

		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		Expect(string(stdout)).To(ContainSubstring("No active CodeSignal findings."), "%.600s", stdout)
		Expect(string(stdout)).NotTo(ContainSubstring("Nothing Coach analyses changed"), "%.600s", stdout)
	})

	It("guard: an empty diff keeps the sentence, because no changed path is not source", func() {
		repo := newTempGitRepo()
		commitFile(repo, "a.go", "package a\n")
		head := commitFile(repo, "docs/notes.md", "# Notes\n")

		stdout, stderr, exitCode := runCoachCodesignalRaw(repo, head)

		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		Expect(string(stdout)).To(ContainSubstring("No active CodeSignal findings"), "%.600s", stdout)
		Expect(string(stdout)).NotTo(ContainSubstring("Nothing Coach analyses changed"), "%.600s", stdout)
	})

	It("guard: a baseline of a repository with no source keeps the sentence, because a baseline changes nothing", func() {
		repo := newTempGitRepo()
		commitFile(repo, "README.md", "# Readme\n")

		stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo)

		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		Expect(string(stdout)).To(ContainSubstring("No active CodeSignal findings"), "%.600s", stdout)
		Expect(string(stdout)).NotTo(ContainSubstring("Nothing Coach analyses changed"), "%.600s", stdout)
	})

	It("known gap: a diff that changes only go.mod beside a layer policy reads as nothing analysed, though go.mod decides what Coach reads", func() {
		repo := newTempGitRepo()
		commitFile(repo, "go.mod", goModuleFile)
		commitFile(repo, "pkg/db/db.go", dbPackageFile)
		commitFile(repo, "pkg/other/other.go", otherImportingDB)
		base := commitFile(repo, "project.json", goLayerPolicyConfigJSON)
		commitFile(repo, "go.mod", goModuleFile+"\n// changed\n")

		stdout, stderr, exitCode := runCoachCodesignalRaw(repo, base, "--project-config", "project.json")

		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		Expect(string(stdout)).To(ContainSubstring("Nothing Coach analyses changed: 1 changed path is not source Coach analyses;"), "%.600s", stdout)
		Expect(string(stdout)).NotTo(ContainSubstring("No active CodeSignal findings"), "%.600s", stdout)
	})
})
