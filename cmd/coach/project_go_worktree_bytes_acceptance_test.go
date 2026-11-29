package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

const handlersFile = "pkg/handlers/handlers.go"

// commitCheckedOutAsCRLF commits handlersFile as committed (LF in the blob) under an attribute that checks it out
// with CRLF line endings, and returns the repository with the file as a clone of it has it on disk.
func commitCheckedOutAsCRLF(committed string) string {
	GinkgoHelper()
	repo := newTempGitRepo()
	commitFile(repo, "go.mod", goModuleFile)
	commitFile(repo, "pkg/db/db.go", dbPackageFile)
	commitFile(repo, ".gitattributes", handlersFile+" text eol=crlf\n")
	commitFile(repo, handlersFile, committed)
	commitFile(repo, "project.json", goLayerPolicyConfigJSON)
	Expect(os.Remove(filepath.Join(repo, handlersFile))).To(Succeed())
	checkout := exec.Command("git", "checkout", "--", handlersFile)
	checkout.Dir = repo
	checkout.Env = commitEnv
	output, err := checkout.CombinedOutput()
	Expect(err).NotTo(HaveOccurred(), "git checkout: %s", output)
	return repo
}

func worktreeScanOf(repo string) *codesignal.Report {
	GinkgoHelper()
	stdout, stderr, exitCode := runCoachBinary(commandPath, repo, nil,
		"codesignal", "--worktree", "--project-config", "project.json", "--no-interactive", "--format=json")
	Expect(exitCode).To(Equal(0), "stderr: %s stdout: %s", stderr, stdout)
	return decodeCoachReport(stdout)
}

var _ = Describe("coach codesignal --worktree analyses the bytes of a changed file as they are on disk, not the committed blob of the same path (GitHub issue #976)", func() {
	It("reports the layer violation that a CRLF working-tree file adds to a blob that has none", func() {
		repo := commitCheckedOutAsCRLF(handlersWithoutImport)
		Expect(os.WriteFile(filepath.Join(repo, handlersFile), []byte(strings.ReplaceAll(handlersImportingDB, "\n", "\r\n")), 0o644)).To(Succeed())

		report := worktreeScanOf(repo)

		Expect(report.ProjectChanges).To(HaveLen(1))
		Expect(report.ProjectChanges[0].RuleID).To(Equal("architecture.layer_violation"))
		Expect(report.ProjectChanges[0].Lifecycle).To(Equal(codesignal.Lifecycle("introduced")))
	})

	It("reports the layer violation as resolved when a CRLF working-tree file drops the import that its blob has", func() {
		repo := commitCheckedOutAsCRLF(handlersImportingDB)
		Expect(os.WriteFile(filepath.Join(repo, handlersFile), []byte(strings.ReplaceAll(handlersWithoutImport, "\n", "\r\n")), 0o644)).To(Succeed())

		report := worktreeScanOf(repo)

		Expect(report.ProjectChanges).To(HaveLen(1))
		Expect(report.ProjectChanges[0].Lifecycle).To(Equal(codesignal.Lifecycle("resolved")), "the head side has no import; an analysis of the blob taken for it would make the violation existing")
	})
})
