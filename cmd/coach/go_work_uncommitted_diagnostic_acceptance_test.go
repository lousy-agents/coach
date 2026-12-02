package main

import (
	"os"
	"os/exec"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const uncommittedGoWorkSentence = "Without --worktree, Coach reads go.work from the committed HEAD, so an uncommitted edit leaves this diagnostic unchanged: commit the edit before you rerun, or rerun with --worktree, which reads uncommitted edits."

// A --baseline rescan reads go.work from the committed revision, so after the printed remedy is followed on disk the same
// diagnostic prints again. Each diagnostic says why, in its own message (#1150).
var _ = Describe("a rescan after an uncommitted go.work edit says the diagnostic is unchanged because the edit is uncommitted, in that diagnostic's own message (#1150)", func() {
	It("says so in the duplicate-use diagnostic's own message, and that diagnostic is the one that prints", func() {
		repo := newTempGitRepo()
		commitFile(repo, "go.mod", goModuleFile)
		commitFile(repo, "pkg/a/a.go", "package a\n\nfunc A() {}\n")
		commitFile(repo, "go.work", "go 1.25\n\nuse (\n\t.\n\t.\n)\n")
		commitFile(repo, "project.json", `{"schema_version":"1","roots":["."]}`+"\n")
		writeWorktreeFile(repo, "go.work", "go 1.25\n\nuse (\n\t.\n)\n")

		stdout := runGoScanJSON(repo)
		Expect(diagnosticKindsOf(decodeCoachReport(stdout))).To(ContainElement("project_root_duplicate"), "the committed go.work still lists the root twice")
		Expect(goProjectDiagnosticMessage(stdout, "project_root_duplicate")).To(ContainSubstring(uncommittedGoWorkSentence), "the duplicate's own message carries the sentence")
	})

	It("says so in a nested go.work's ambiguous diagnostic, which clears when the removal is read with --worktree and when it is committed", func() {
		repo := newTempGitRepo()
		commitFile(repo, "go.mod", goModuleFile)
		commitFile(repo, "a/go.mod", "module example.com/app/a\n\ngo 1.25\n")
		commitFile(repo, "a/go.work", "go 1.25\n\nuse .\n")
		commitFile(repo, "go.work", "go 1.25\n\nuse ./a\n")
		commitFile(repo, "project.json", `{"schema_version":"1","roots":["."]}`+"\n")
		Expect(os.Remove(filepath.Join(repo, "a", "go.work"))).To(Succeed())

		stdout := runGoScanJSON(repo)
		Expect(coverageDiagnosticCodes(stdout)).To(ContainElement("project_root_ambiguous"), "the committed a/go.work still holds the entry")
		Expect(goProjectDiagnosticMessage(stdout, "project_root_ambiguous")).To(ContainSubstring(uncommittedGoWorkSentence), "the ambiguous message carries the sentence, and it is true")

		worktreeStdout, _, _ := runCoachCodesignalBaselineRaw(repo, "--worktree", "--project-config", "project.json", "--format=json")
		Expect(coverageDiagnosticCodes(worktreeStdout)).NotTo(ContainElement("project_root_ambiguous"), "--worktree reads the uncommitted removal")

		gitCommitAll := func(message string) {
			for _, args := range [][]string{{"add", "-A"}, {"commit", "-qm", message}} {
				command := exec.Command("git", args...)
				command.Dir = repo
				command.Env = commitEnv
				output, err := command.CombinedOutput()
				Expect(err).NotTo(HaveOccurred(), "git %v: %s", args, output)
			}
		}
		gitCommitAll("remove the nested go.work")

		Expect(coverageDiagnosticCodes(runGoScanJSON(repo))).NotTo(ContainElement("project_root_ambiguous"), "after the removal is committed, the baseline scan reads it")
	})

	It("tells --suggest-project-config to commit the edit before the rerun, and does not offer --worktree, for a duplicate use entry (#1150)", func() {
		repo := newTempGitRepo()
		commitFile(repo, "go.mod", goModuleFile)
		commitFile(repo, "a/go.mod", "module example.com/app/a\n\ngo 1.25\n")
		commitFile(repo, "a/a.go", "package a\n\nfunc A() {}\n")
		commitFile(repo, "go.work", "go 1.25\n\nuse (\n\t./a\n\ta\n)\n")

		_, stderr, exitCode := runCoachSuggest(repo, "--baseline", "--suggest-project-config")
		Expect(exitCode).To(Equal(2), "stderr: %s", stderr)
		Expect(string(stderr)).To(ContainSubstring("commit the edit before you rerun, because suggest reads HEAD"), "suggest reads HEAD, so an uncommitted edit does not change its answer: %s", stderr)
		Expect(string(stderr)).NotTo(ContainSubstring("--worktree"), "suggest refuses --worktree, so the refusal must not offer it: %s", stderr)
	})
})
