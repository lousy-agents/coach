package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// coverageCountKeys are the three counts of full-repository accounting that only a baseline scan measures. A report
// never prints a coverage count it did not measure (GitHub issue #1052, chief ruling 7268735019): under --base and
// --worktree they are absent, and a measured zero under --baseline still prints.
var coverageCountKeys = []string{"tracked_files_discovered", "files_analyzed", "files_unanalyzable"}

var _ = Describe("The coverage counts are printed only where they are measured (GitHub issue #1052)", func() {
	scanReport := func(repo string, args ...string) (coverage map[string]json.RawMessage, summary struct{ FilesAnalyzed, FilesUnanalyzed int }) {
		stdout, stderr, exitCode := runCoachBinary(commandPath, repo, nil, append([]string{"codesignal", "--format=json"}, args...)...)
		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)

		var report struct {
			Coverage map[string]json.RawMessage `json:"coverage"`
			Summary  struct {
				FilesAnalyzed   int `json:"files_analyzed"`
				FilesUnanalyzed int `json:"files_unanalyzed"`
			} `json:"summary"`
		}
		Expect(json.Unmarshal(stdout, &report)).To(Succeed(), "stdout: %.400s", stdout)
		Expect(report.Coverage).NotTo(BeNil(), "the coverage object is always present: %.400s", stdout)
		return report.Coverage, struct{ FilesAnalyzed, FilesUnanalyzed int }(report.Summary)
	}
	scanJSON := func(repo string, args ...string) (map[string]json.RawMessage, int) {
		coverage, summary := scanReport(repo, args...)
		return coverage, summary.FilesAnalyzed
	}

	expectNoCountPrinted := func(coverage map[string]json.RawMessage) {
		for _, key := range coverageCountKeys {
			Expect(coverage).NotTo(HaveKey(key), "a diff-flow report did not measure %s, so it does not print one", key)
		}
	}

	When("--base compares two commits and a filtered group is excluded", func() {
		It("omits the three counts and still reports the excluded group and the summary's count", func() {
			repo := newTempGitRepo()
			base := commitFile(repo, "a.go", "package a\n\nfunc A() int { return 1 }\n")
			commitFile(repo, "a.go", "package a\n\nfunc A() int { return 2 }\n")
			commitFile(repo, "b_test.go", "package a\n\nfunc B() int { return 3 }\n")

			coverage, analyzed := scanJSON(repo, "--base", base)

			expectNoCountPrinted(coverage)
			Expect(string(coverage["excluded"])).To(ContainSubstring(`"test_only"`), "the excluded group is the reason the coverage object exists on a diff")
			Expect(analyzed).To(Equal(1), "the summary counts the one analysed file")
		})
	})

	When("--base compares two commits and nothing is excluded", func() {
		It("omits the three counts and reports empty groups", func() {
			repo := newTempGitRepo()
			base := commitFile(repo, "a.go", "package a\n\nfunc A() int { return 1 }\n")
			commitFile(repo, "a.go", "package a\n\nfunc A() int { return 2 }\n")

			coverage, analyzed := scanJSON(repo, "--base", base)

			expectNoCountPrinted(coverage)
			Expect(string(coverage["excluded"])).To(Equal("[]"))
			Expect(string(coverage["unsupported"])).To(Equal("[]"))
			Expect(analyzed).To(Equal(1))
		})
	})

	When("--worktree runs on a dirty tree", func() {
		It("omits the three counts while the summary counts the modified and the untracked file it analysed", func() {
			repo := newTempGitRepo()
			commitFile(repo, "a.go", "package a\n\nfunc A() int { return 1 }\n")
			Expect(os.WriteFile(filepath.Join(repo, "a.go"), []byte("package a\n\nfunc A() int { return 2 }\n"), 0o644)).To(Succeed())
			Expect(os.WriteFile(filepath.Join(repo, "c.go"), []byte("package a\n\nfunc C() int { return 3 }\n"), 0o644)).To(Succeed())

			coverage, analyzed := scanJSON(repo, "--worktree")

			expectNoCountPrinted(coverage)
			Expect(analyzed).To(Equal(2), "the summary and the text header count the two files; the coverage did not print a contradicting zero")
		})
	})

	When("--worktree runs on a clean tree", func() {
		It("omits the three counts and the summary counts none", func() {
			repo := newTempGitRepo()
			commitFile(repo, "a.go", "package a\n\nfunc A() int { return 1 }\n")

			coverage, analyzed := scanJSON(repo, "--worktree")

			expectNoCountPrinted(coverage)
			Expect(analyzed).To(Equal(0))
		})
	})

	When("--baseline scans the tracked tree", func() {
		It("prints all three counts, measured", func() {
			repo := newTempGitRepo()
			commitFile(repo, "a.go", "package a\n\nfunc A() int { return 1 }\n")
			commitFile(repo, "notes.txt", "hello\n")

			coverage, analyzed := scanJSON(repo, "--baseline")

			Expect(coverage).To(HaveKeyWithValue("tracked_files_discovered", json.RawMessage("2")))
			Expect(coverage).To(HaveKeyWithValue("files_analyzed", json.RawMessage("1")))
			Expect(coverage).To(HaveKeyWithValue("files_unanalyzable", json.RawMessage("0")))
			Expect(analyzed).To(Equal(1))
		})

		// The documented counts (docs/cli-codesignal.md, the coverage paragraph): coverage.files_analyzed counts the files
		// analysed cleanly and coverage.files_unanalyzable the files that were not, a file with a syntax error and a file
		// skipped before parsing alike; summary.files_analyzed counts the files that were parsed, a syntax error included,
		// and summary.files_unanalyzed the files skipped before parsing. Each row's numbers come from those definitions and
		// the files it commits, not from the output.
		It("counts a file with a syntax error as parsed in the summary and as unanalysable in the coverage", func() {
			repo := newTempGitRepo()
			commitFile(repo, "a.go", "package a\n\nfunc A() int { return 1 }\n")
			commitFile(repo, "broken.go", "package a\n\nfunc {\n")
			commitFile(repo, "notes.txt", "hello\n")

			coverage, summary := scanReport(repo, "--baseline")

			Expect(coverage).To(HaveKeyWithValue("tracked_files_discovered", json.RawMessage("3")), "a.go, broken.go and notes.txt")
			Expect(coverage).To(HaveKeyWithValue("files_analyzed", json.RawMessage("1")), "a.go alone is analysed cleanly")
			Expect(coverage).To(HaveKeyWithValue("files_unanalyzable", json.RawMessage("1")), "broken.go has a syntax error")
			Expect(summary.FilesAnalyzed).To(Equal(2), "a.go and broken.go were parsed")
			Expect(summary.FilesUnanalyzed).To(Equal(0), "no file was skipped before parsing")
		})

		It("counts a binary file as unanalysable in the coverage and as unanalysed, not parsed, in the summary", func() {
			repo := newTempGitRepo()
			commitFile(repo, "a.go", "package a\n\nfunc A() int { return 1 }\n")
			commitFile(repo, "bin.go", "package a\n\x00\x00\x00 binary\n")

			coverage, summary := scanReport(repo, "--baseline")

			Expect(coverage).To(HaveKeyWithValue("tracked_files_discovered", json.RawMessage("2")))
			Expect(coverage).To(HaveKeyWithValue("files_analyzed", json.RawMessage("1")), "a.go")
			Expect(coverage).To(HaveKeyWithValue("files_unanalyzable", json.RawMessage("1")), "bin.go has NUL bytes and is skipped before parsing")
			Expect(summary.FilesAnalyzed).To(Equal(1), "bin.go was never parsed")
			Expect(summary.FilesUnanalyzed).To(Equal(1), "bin.go")
		})

		It("counts a symbolic link the working tree put in a source file's place as unanalysable and unanalysed", func() {
			repo := newTempGitRepo()
			commitFile(repo, "a.go", "package a\n\nfunc A() int { return 1 }\n")
			commitFile(repo, "c.go", "package a\n\nfunc C() int { return 3 }\n")
			Expect(os.Remove(filepath.Join(repo, "c.go"))).To(Succeed())
			Expect(os.Symlink("a.go", filepath.Join(repo, "c.go"))).To(Succeed())

			coverage, summary := scanReport(repo, "--baseline", "--worktree")

			Expect(coverage).To(HaveKeyWithValue("tracked_files_discovered", json.RawMessage("2")))
			Expect(coverage).To(HaveKeyWithValue("files_analyzed", json.RawMessage("1")), "a.go")
			Expect(coverage).To(HaveKeyWithValue("files_unanalyzable", json.RawMessage("1")), "c.go is a symbolic link now, and is not followed")
			Expect(summary.FilesAnalyzed).To(Equal(1))
			Expect(summary.FilesUnanalyzed).To(Equal(1), "c.go")
		})

		It("counts a file the working tree made unreadable as unanalysable and unanalysed", func() {
			repo := newTempGitRepo()
			commitFile(repo, "a.go", "package a\n\nfunc A() int { return 1 }\n")
			commitFile(repo, "d.go", "package a\n\nfunc D() int { return 4 }\n")
			removeReadAccess(filepath.Join(repo, "d.go"))

			coverage, summary := scanReport(repo, "--baseline", "--worktree")

			Expect(coverage).To(HaveKeyWithValue("tracked_files_discovered", json.RawMessage("2")))
			Expect(coverage).To(HaveKeyWithValue("files_analyzed", json.RawMessage("1")), "a.go")
			Expect(coverage).To(HaveKeyWithValue("files_unanalyzable", json.RawMessage("1")), "d.go cannot be read")
			Expect(summary.FilesAnalyzed).To(Equal(1))
			Expect(summary.FilesUnanalyzed).To(Equal(1), "d.go")
		})

		It("prints the tracked count as a measured zero on a tree with no tracked file", func() {
			repo := newTempGitRepo()
			commit := exec.Command("git", "commit", "--allow-empty", "-m", "empty")
			commit.Dir = repo
			commit.Env = commitEnv
			output, err := commit.CombinedOutput()
			Expect(err).NotTo(HaveOccurred(), "git commit: %s", output)

			coverage, analyzed := scanJSON(repo, "--baseline")

			Expect(coverage).To(HaveKeyWithValue("tracked_files_discovered", json.RawMessage("0")), "nothing is tracked, and that is a measurement")
			Expect(coverage).To(HaveKeyWithValue("files_analyzed", json.RawMessage("0")))
			Expect(coverage).To(HaveKeyWithValue("files_unanalyzable", json.RawMessage("0")))
			Expect(analyzed).To(Equal(0))
		})

		It("prints a measured zero as a zero and does not omit it", func() {
			repo := newTempGitRepo()
			commitFile(repo, "b_test.go", "package a\n\nfunc B() int { return 3 }\n")

			coverage, analyzed := scanJSON(repo, "--baseline")

			Expect(coverage).To(HaveKeyWithValue("files_analyzed", json.RawMessage("0")), "the only file is test-only, so none was analysed, and that is a measurement")
			Expect(coverage).To(HaveKeyWithValue("files_unanalyzable", json.RawMessage("0")))
			Expect(coverage).To(HaveKey("tracked_files_discovered"))
			Expect(analyzed).To(Equal(0))
		})
	})
})
