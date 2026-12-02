package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// A --baseline rescan reads go.work from the committed revision, so after the printed remedy is followed on disk the same
// duplicate-use diagnostic prints again. The diagnostic says why, and names the two ways that reads the edit (#1150).
var _ = Describe("a rescan after an uncommitted go.work edit says the duplicate-use diagnostic is unchanged because the edit is uncommitted, and what reads it (#1150)", Label("ts-project-backend"), func() {
	It("says an uncommitted edit leaves the duplicate diagnostic unchanged, then names the commit or --worktree", func() {
		repo := newTempGitRepo()
		commitFile(repo, "go.mod", goModuleFile)
		commitFile(repo, "pkg/a/a.go", "package a\n\nfunc A() {}\n")
		commitFile(repo, "go.work", "go 1.25\n\nuse (\n\t.\n\t.\n)\n")
		commitFile(repo, "project.json", `{"schema_version":"1","roots":["."]}`+"\n")
		writeWorktreeFile(repo, "go.work", "go 1.25\n\nuse (\n\t.\n)\n")

		stdout := runGoScanJSON(repo)
		Expect(diagnosticKindsOf(decodeCoachReport(stdout))).To(ContainElement("project_root_duplicate"), "the committed go.work still lists the root twice")
		Expect(string(stdout)).To(ContainSubstring("Without --worktree, Coach reads go.work from the committed HEAD, so an uncommitted edit leaves this diagnostic unchanged: commit the edit before you rerun, or rerun with --worktree, which reads uncommitted edits."))
	})
})
