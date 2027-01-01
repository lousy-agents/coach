package main

import (
	"encoding/json"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

type notInScopeSummary struct {
	Summary struct {
		FilesUnanalyzed int `json:"files_unanalyzed"`
		FilesNotInScope int `json:"files_not_in_scope"`
	} `json:"summary"`
	IncompleteCauses []string `json:"incomplete_causes"`
}

var _ = Describe("A changed path that is not source Coach reads, against source Coach should have read", func() {
	modes := []struct {
		name string
		args []string
		// change makes the one changed path in the mode under test.
		change func(repo, path, content string) string
	}{
		{"a committed diff", nil, func(repo, path, content string) string { return commitFile(repo, path, content) }},
		{"--worktree", []string{"--worktree"}, func(repo, path, content string) string {
			overwriteOnDisk(repo, path, content)
			return ""
		}},
	}

	for _, mode := range modes {
		mode := mode
		When("the only changed path is a Markdown file under "+mode.name, func() {
			It("reports it as not in scope, keeps the headline unqualified, and exits 0 under --fail-on-incomplete-coverage", func() {
				repo := newTempGitRepo()
				base := commitFile(repo, "a.go", "package a\n\nfunc A() {}\n")
				mode.change(repo, "README.md", "# Title\n")
				args := append([]string{"--fail-on-incomplete-coverage"}, mode.args...)

				text, stderr, exitCode := runCoachCodesignalRaw(repo, base, args...)
				Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
				Expect(string(text)).NotTo(ContainSubstring("incomplete"), "%.600s", text)
				Expect(string(text)).To(ContainSubstring("1 changed path is not source Coach analyses"), "%.600s", text)

				jsonOut, stderr, exitCode := runCoachCodesignalRaw(repo, base, append(args, "--format=json")...)
				Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
				var report notInScopeSummary
				Expect(json.Unmarshal(jsonOut, &report)).To(Succeed())
				Expect(report.Summary.FilesNotInScope).To(Equal(1))
				Expect(report.IncompleteCauses).To(BeEmpty())
			})
		})

		When("the only changed path is a Python file under "+mode.name, func() {
			It("leads with the scope, names the unread source, and exits 3 under --fail-on-incomplete-coverage, and not otherwise", func() {
				repo := newTempGitRepo()
				base := commitFile(repo, "a.go", "package a\n\nfunc A() {}\n")
				mode.change(repo, "tool.py", "print('x')\n")
				args := mode.args

				text, stderr, exitCode := runCoachCodesignalRaw(repo, base, args...)
				Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
				Expect(string(text)).To(ContainSubstring("Nothing Coach analyses changed: 1 changed path is not source Coach analyses. Source in a language Coach does not read was not analyzed: tool.py."), "%.600s", text)
				Expect(string(text)).NotTo(ContainSubstring("No active CodeSignal findings"), "%.600s", text)

				_, stderr, exitCode = runCoachCodesignalRaw(repo, base, append([]string{"--fail-on-incomplete-coverage"}, args...)...)
				Expect(exitCode).To(Equal(3), "stderr: %s", stderr)

				jsonOut, _, _ := runCoachCodesignalRaw(repo, base, append(args, "--format=json")...)
				var report notInScopeSummary
				Expect(json.Unmarshal(jsonOut, &report)).To(Succeed())
				Expect(report.Summary.FilesNotInScope).To(Equal(0))
				Expect(report.Summary.FilesUnanalyzed).To(Equal(1))
				Expect(report.IncompleteCauses).NotTo(BeEmpty(), "exit 3 must come with a cause")
				Expect(strings.Join(report.IncompleteCauses, "\n")).To(ContainSubstring("tool.py"))
			})
		})
	}

	When("a Go file with a syntax-free empty body Coach cannot analyse changes", func() {
		It("exits 3 under --fail-on-incomplete-coverage because the headline says incomplete", func() {
			repo := newTempGitRepo()
			base := commitFile(repo, "a.go", "package a\n")
			commitFile(repo, "empty.go", "")

			text, _, exitCode := runCoachCodesignalRaw(repo, base)
			Expect(exitCode).To(Equal(0))
			Expect(string(text)).To(ContainSubstring("the analysis is incomplete"))

			_, stderr, exitCode := runCoachCodesignalRaw(repo, base, "--fail-on-incomplete-coverage")
			Expect(exitCode).To(Equal(3), "stderr: %s", stderr)
		})
	})

	When("a Go file is renamed with no content change", func() {
		It("exits 0 under --fail-on-incomplete-coverage, because a continuity note is not unread source", func() {
			repo := newTempGitRepo()
			base := commitFile(repo, "old.go", "package a\n\nfunc A() {}\n")
			renameFile(repo, "old.go", "new.go")

			_, stderr, exitCode := runCoachCodesignalRaw(repo, base, "--fail-on-incomplete-coverage")

			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		})
	})

	When("a Go file is deleted", func() {
		It("exits 0 under --fail-on-incomplete-coverage", func() {
			repo := newTempGitRepo()
			commitFile(repo, "keep.go", "package a\n")
			base := commitFile(repo, "gone.go", "package a\n\nfunc A() {}\n")
			removeFile(repo, "gone.go")

			_, stderr, exitCode := runCoachCodesignalRaw(repo, base, "--fail-on-incomplete-coverage")

			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		})
	})

	When("a Go file is renamed in the working tree", func() {
		It("exits 0 under --worktree --fail-on-incomplete-coverage", func() {
			repo := newTempGitRepo()
			base := commitFile(repo, "old.go", "package a\n\nfunc A() {}\n")
			renameFile(repo, "old.go", "new.go")

			_, stderr, exitCode := runCoachCodesignalRaw(repo, base, "--worktree", "--fail-on-incomplete-coverage")

			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		})
	})

	When("--baseline sees a Python file and a Markdown file", func() {
		It("leaves the verdict and exit status alone and lists them as unsupported inventory", func() {
			repo := newTempGitRepo()
			commitFile(repo, "a.go", "package a\n\nfunc A() {}\n")
			commitFile(repo, "tool.py", "print('x')\n")
			commitFile(repo, "README.md", "# Title\n")

			text, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, "--fail-on-incomplete-coverage")

			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			Expect(string(text)).NotTo(ContainSubstring("the analysis is incomplete"), "%.600s", text)
		})
	})
})
