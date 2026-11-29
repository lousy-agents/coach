package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const (
	filesInTheSmallProject = 6
	filesInTheLargeProject = 36
	gitCallLogVariable     = "COACH_SPEC_GIT_CALLS"
)

// aGitThatCountsItsCalls is a PATH directory whose git writes the arguments of each call to the log and then runs
// the git the caller has, so the processes a scan starts are counted at the boundary the program is run at.
func aGitThatCountsItsCalls() (pathDirectory, log string) {
	GinkgoHelper()
	realGit, err := exec.LookPath("git")
	Expect(err).NotTo(HaveOccurred())
	pathDirectory = GinkgoT().TempDir()
	log = filepath.Join(GinkgoT().TempDir(), "calls")
	script := fmt.Sprintf("#!/bin/sh\nprintf '%%s\\n' \"$*\" >>\"$%s\"\nexec %q \"$@\"\n", gitCallLogVariable, realGit)
	Expect(os.WriteFile(filepath.Join(pathDirectory, "git"), []byte(script), 0o755)).To(Succeed())
	return pathDirectory, log
}

func commitGoProjectOf(files int) (repo, base string) {
	GinkgoHelper()
	repo = newTempGitRepo()
	for i := 0; i < files; i++ {
		commitFile(repo, fmt.Sprintf("pkg/extra%02d/extra.go", i), fmt.Sprintf("package extra%02d\n\nconst Name = \"extra\"\n", i))
	}
	commitFile(repo, "go.mod", goModuleFile)
	commitFile(repo, "pkg/db/db.go", dbPackageFile)
	commitFile(repo, "pkg/handlers/handlers.go", handlersWithoutImport)
	commitFile(repo, "project.json", goLayerPolicyConfigJSON)
	base = gitHeadSHA(repo)
	commitFile(repo, "pkg/handlers/handlers.go", handlersImportingDB)
	return repo, base
}

func gitCallsOfADiffScanOf(files int) []string {
	GinkgoHelper()
	repo, base := commitGoProjectOf(files)
	shim, log := aGitThatCountsItsCalls()
	env := append(os.Environ(), "PATH="+shim+string(os.PathListSeparator)+os.Getenv("PATH"), gitCallLogVariable+"="+log)

	stdout, stderr, exitCode := runCoachBinary(commandPath, repo, env, "codesignal", "--base", base, "--project-config", "project.json", "--format=json", "--no-interactive")

	Expect(exitCode).To(Equal(0), "stderr: %s stdout: %s", stderr, stdout)
	Expect(decodeCoachReport(stdout).ProjectChanges).To(HaveLen(1), "the scan found the layer violation, so it read the project: %s", stdout)
	calls, err := os.ReadFile(log)
	Expect(err).NotTo(HaveOccurred())
	return strings.Split(strings.TrimSpace(string(calls)), "\n")
}

var _ = Describe("coach codesignal --base with a Go project policy starts no git process for each file it reads (GitHub issue #976)", func() {
	It("starts as many git processes for a project of many files as for one of few", func() {
		fewCalls := gitCallsOfADiffScanOf(filesInTheSmallProject)
		manyCalls := gitCallsOfADiffScanOf(filesInTheLargeProject)

		Expect(len(manyCalls)).To(Equal(len(fewCalls)),
			"%d files started %d git processes and %d files started %d", filesInTheLargeProject, len(manyCalls), filesInTheSmallProject, len(fewCalls))
	})
})
