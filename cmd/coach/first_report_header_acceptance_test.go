package main

import (
	"encoding/json"
	"fmt"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("coach codesignal's first screen names the comparison and the introduced total", func() {
	When("--base names a ref that is not an ancestor of HEAD", func() {
		It("names the merge base, the ref that was asked for, and the head, as three different things", func() {
			repo := newTempGitRepo()
			commitFile(repo, "go.mod", goModuleFile)
			mergeBase := commitFile(repo, "pkg/a.go", "package pkg\n")
			runGitInRepo(repo, "checkout", "-q", "-b", "side")
			commitFile(repo, "pkg/side.go", "package pkg\n")
			sideTip := runGitInRepo(repo, "rev-parse", "HEAD")
			runGitInRepo(repo, "checkout", "-q", "-")
			commitFile(repo, "pkg/b.go", "package pkg\n")
			head := runGitInRepo(repo, "rev-parse", "HEAD")
			Expect(mergeBase).NotTo(Equal(sideTip))

			stdout, stderr, exitCode := runCoachCodesignalRaw(repo, "side")

			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			lines := strings.Split(string(stdout), "\n")
			Expect(lines).To(ContainElement(fmt.Sprintf("comparing merge base %s of side with %s", runGitInRepo(repo, "merge-base", "side", "HEAD"), head)))
			Expect(lines[:min(8, len(lines))]).To(ContainElement(HavePrefix("comparing merge base ")))
		})
	})

	When("a --base diff introduces only a file-local signal", func() {
		It("prints the introduced total in the default text output's first screen, equal to the JSON summary", func() {
			repo := newTempGitRepo()
			commitFile(repo, "go.mod", goModuleFile)
			base := commitFile(repo, "pkg/a.go", "package pkg\n")
			commitFile(repo, "pkg/other/other.go", fileLocalWriteSource)

			jsonOut, stderr, exitCode := runCoachCodesignalRaw(repo, base, "--format=json")
			Expect(exitCode).To(BeElementOf(0, 3), "stderr: %s", stderr)
			var report struct {
				Summary struct {
					Introduced int `json:"introduced_signals"`
					Existing   int `json:"existing_signals"`
				} `json:"summary"`
			}
			Expect(json.Unmarshal(jsonOut, &report)).To(Succeed())
			Expect(report.Summary.Introduced).To(BeNumerically(">", 0), "the fixture must introduce a file-local signal")

			stdout, stderr, exitCode := runCoachCodesignalRaw(repo, base)

			Expect(exitCode).To(BeElementOf(0, 3), "stderr: %s", stderr)
			lines := strings.Split(string(stdout), "\n")
			want := fmt.Sprintf("introduced: %d (%d file-local, 0 project), existing: %d", report.Summary.Introduced, report.Summary.Introduced, report.Summary.Existing)
			Expect(lines[:min(10, len(lines))]).To(ContainElement(want))
		})
	})
})
