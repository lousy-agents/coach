package main

import (
	"encoding/json"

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

				jsonOut, stderr, exitCode := runCoachCodesignalRaw(repo, base, append(args, "--format=json")...)
				Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
				var report notInScopeSummary
				Expect(json.Unmarshal(jsonOut, &report)).To(Succeed())
				Expect(report.Summary.FilesNotInScope).To(Equal(1))
				Expect(report.IncompleteCauses).To(BeEmpty())
			})
		})

		When("the only changed path is a Python file under "+mode.name, func() {
			It("says the analysis is incomplete and exits 3 under --fail-on-incomplete-coverage, and not otherwise", func() {
				repo := newTempGitRepo()
				base := commitFile(repo, "a.go", "package a\n\nfunc A() {}\n")
				mode.change(repo, "tool.py", "print('x')\n")
				args := mode.args

				text, stderr, exitCode := runCoachCodesignalRaw(repo, base, args...)
				Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
				Expect(string(text)).To(ContainSubstring("the analysis is incomplete: 1 path was not analyzed"), "%.600s", text)

				_, stderr, exitCode = runCoachCodesignalRaw(repo, base, append([]string{"--fail-on-incomplete-coverage"}, args...)...)
				Expect(exitCode).To(Equal(3), "stderr: %s", stderr)

				jsonOut, _, _ := runCoachCodesignalRaw(repo, base, append(args, "--format=json")...)
				var report notInScopeSummary
				Expect(json.Unmarshal(jsonOut, &report)).To(Succeed())
				Expect(report.Summary.FilesNotInScope).To(Equal(0))
				Expect(report.Summary.FilesUnanalyzed).To(Equal(1))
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
})
