package main

import (
	"encoding/json"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("The verdict for a diff whose unanalysed files are all in languages Coach does not analyse", func() {
	When("the diff changes only a Markdown file", func() {
		It("does not say the analysis is incomplete, because nothing Coach should analyse was skipped", func() {
			repo := newTempGitRepo()
			base := commitFile(repo, "a.go", "package a\n\nfunc A() {}\n")
			commitFile(repo, "docs/notes.md", "# Notes\n\nA documentation change.\n")

			stdout, stderr, exitCode := runCoachCodesignalRaw(repo, base)

			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			Expect(string(stdout)).To(ContainSubstring("Nothing Coach analyses changed"), "%.600s", stdout)
			Expect(string(stdout)).NotTo(ContainSubstring("incomplete"), "%.600s", stdout)
		})
	})

	When("the diff changes a Markdown file beside an analysed Go file", func() {
		It("does not say the analysis is incomplete", func() {
			repo := newTempGitRepo()
			base := commitFile(repo, "a.go", "package a\n")
			commitFile(repo, "a.go", "package a\n\nfunc A() {}\n")
			commitFile(repo, "docs/notes.md", "# Notes\n")

			stdout, stderr, exitCode := runCoachCodesignalRaw(repo, base)

			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			Expect(string(stdout)).NotTo(ContainSubstring("incomplete"), "%.600s", stdout)
		})
	})

	When("the diff changes a supported Go file that Coach could not analyse", func() {
		It("still says the analysis is incomplete", func() {
			repo := newTempGitRepo()
			base := commitFile(repo, "a.go", "package a\n")
			commitFile(repo, "empty.go", "")

			stdout, stderr, exitCode := runCoachCodesignalRaw(repo, base)

			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			Expect(string(stdout)).To(ContainSubstring("the analysis is incomplete"), "%.600s", stdout)
		})

		It("still says the analysis is incomplete when a Markdown file changes beside it", func() {
			repo := newTempGitRepo()
			base := commitFile(repo, "a.go", "package a\n")
			commitFile(repo, "empty.go", "")
			commitFile(repo, "docs/notes.md", "# Notes\n")

			stdout, stderr, exitCode := runCoachCodesignalRaw(repo, base)

			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			Expect(string(stdout)).To(ContainSubstring("the analysis is incomplete"), "%.600s", stdout)
		})
	})

	It("keeps the JSON report unchanged: one unanalysed path, reported as an unsupported language", func() {
		repo := newTempGitRepo()
		base := commitFile(repo, "a.go", "package a\n\nfunc A() {}\n")
		commitFile(repo, "docs/notes.md", "# Notes\n\nA documentation change.\n")

		stdout, stderr, exitCode := runCoachCodesignalRaw(repo, base, "--format=json")

		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		var report struct {
			Summary struct {
				FilesUnanalyzed int `json:"files_unanalyzed"`
			} `json:"summary"`
			Diagnostics []struct {
				Kind string `json:"kind"`
				Path string `json:"path"`
			} `json:"diagnostics"`
		}
		Expect(json.Unmarshal(stdout, &report)).To(Succeed(), "%.400s", stdout)
		Expect(report.Summary.FilesUnanalyzed).To(Equal(1))
		Expect(report.Diagnostics).To(ContainElement(SatisfyAll(
			HaveField("Kind", Equal("unsupported_language")),
			HaveField("Path", Equal("docs/notes.md")),
		)))
	})
})
