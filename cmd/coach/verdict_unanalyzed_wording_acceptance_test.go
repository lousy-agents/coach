package main

import (
	"os"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// A file in a language Coach does not analyse is not a file it skipped, so the verdict never calls it unanalysed or says
// it makes the analysis incomplete, and says what is true on a line of its own. A supported file that could not be
// analysed keeps the incomplete verdict, with a sentence that says which kind of file it was (#1188).
var _ = Describe("coach codesignal words the verdict by what happened to each changed file (#1188)", func() {
	const mixedBody = "package a\n\nfunc A() int { return 1 }\n"

	baseRepo := func() (repo, baseSHA string) {
		repo = newTempGitRepo()
		commitFiles(repo, map[string]string{
			"go.mod":    "module example.com/m\n\ngo 1.22\n",
			"README.md": "# readme\n",
			"ok.go":     mixedBody,
		})
		return repo, runGitInRepo(repo, "rev-parse", "HEAD")
	}

	// changed commits (or only writes, for --worktree) the files and returns the text report of the chosen comparison.
	changed := func(files map[string]string, mode string) string {
		repo, base := baseRepo()
		for name, contents := range files {
			Expect(os.WriteFile(filepath.Join(repo, name), []byte(contents), 0o644)).To(Succeed())
		}
		args := []string{"codesignal", "--no-interactive"}
		if mode == "worktree" {
			args = append(args, "--worktree")
		} else {
			runGitInRepo(repo, "add", "-A")
			runGitInRepo(repo, "commit", "-q", "-m", "change")
			args = append(args, "--base", base)
		}
		stdout, stderr, exitCode := runCoachBinary(commandPath, repo, nil, args...)
		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		return string(stdout)
	}

	verdictOf := func(text string) string {
		for _, line := range strings.Split(text, "\n") {
			if strings.HasPrefix(line, "No active CodeSignal findings") {
				return line
			}
		}
		return ""
	}

	DescribeTable("a diff that only touches a file in a language Coach does not analyse is an all-clear with a line that says so",
		func(mode string) {
			text := changed(map[string]string{"README.md": "# readme, edited\n"}, mode)

			Expect(verdictOf(text)).To(Equal("No active CodeSignal findings."), "got %q", text)
			Expect(text).To(ContainSubstring("\n1 changed file is not in a language Coach analyses: README.md\n"))
			Expect(strings.Split(text, "\nDiagnostics:")[0]).NotTo(ContainSubstring("incomplete"))
		},
		Entry("--base", "base"),
		Entry("--worktree", "worktree"),
	)

	It("says an empty supported file was not analysed, in a sentence of its own", func() {
		text := changed(map[string]string{"empty.go": ""}, "base")

		Expect(verdictOf(text)).To(ContainSubstring("the analysis is incomplete: 1 empty file was not analyzed (empty.go): add content to it or delete it"))
	})

	It("says a binary supported file was not analysed, in a sentence of its own", func() {
		text := changed(map[string]string{"binary.go": "package b\x00\x00\n"}, "base")

		Expect(verdictOf(text)).To(ContainSubstring("the analysis is incomplete: 1 binary file was not analyzed (binary.go)"))
	})

	It("says a file with a syntax error was analysed only in part, in a sentence of its own", func() {
		text := changed(map[string]string{"broken.go": "package c\n\nfunc C( {\n"}, "base")

		Expect(verdictOf(text)).To(ContainSubstring("the analysis is incomplete: 1 file has a syntax error and was analyzed only in part (broken.go)"))
	})

	It("gives each changed file its own sentence when the kinds are mixed, and the unsupported ones a line of their own", func() {
		text := changed(map[string]string{
			"README.md":  "# readme, edited\n",
			"styles.css": "body{}\n",
			"empty.go":   "",
			"binary.go":  "package b\x00\x00\n",
			"broken.go":  "package c\n\nfunc C( {\n",
		}, "base")

		verdict := verdictOf(text)
		Expect(verdict).To(ContainSubstring("1 empty file was not analyzed (empty.go): add content to it or delete it"))
		Expect(verdict).To(ContainSubstring("1 binary file was not analyzed (binary.go)"))
		Expect(verdict).To(ContainSubstring("1 file has a syntax error and was analyzed only in part (broken.go)"))
		Expect(verdict).NotTo(ContainSubstring("README.md"))
		Expect(text).To(ContainSubstring("\n2 changed files are not in a language Coach analyses: README.md, styles.css\n"))
	})

	// A diagnostic of kind base_syntax_errors says the base revision of a file had a syntax error. When the change fixes it
	// the head file parses, so a sentence about the file being analysed only in part would be false.
	DescribeTable("a change that fixes a syntax error words the base side as a fact about the base, and says nothing of the head",
		func(mode string) {
			repo := newTempGitRepo()
			commitFiles(repo, map[string]string{"go.mod": "module example.com/m\n\ngo 1.22\n", "b.go": "package b\n\nfunc B( {\n"})
			base := runGitInRepo(repo, "rev-parse", "HEAD")
			Expect(os.WriteFile(filepath.Join(repo, "b.go"), []byte("package b\n\nfunc B() {}\n"), 0o644)).To(Succeed())
			args := []string{"codesignal", "--no-interactive"}
			if mode == "worktree" {
				args = append(args, "--worktree")
			} else {
				runGitInRepo(repo, "add", "-A")
				runGitInRepo(repo, "commit", "-q", "-m", "fix")
				args = append(args, "--base", base)
			}

			stdout, stderr, exitCode := runCoachBinary(commandPath, repo, nil, args...)

			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			text := string(stdout)
			Expect(verdictOf(text)).To(ContainSubstring("the analysis is incomplete: the base revision of 1 file had a syntax error (b.go)"), "got %q", text)
			Expect(text).NotTo(ContainSubstring("analyzed only in part"), "the head file parses, so it was analysed whole: %q", text)
		},
		Entry("--base", "base"),
		Entry("--worktree", "worktree"),
	)

	It("keeps counting a file in a language Coach does not analyse in summary.files_unanalyzed", func() {
		repo, base := baseRepo()
		Expect(os.WriteFile(filepath.Join(repo, "README.md"), []byte("# readme, edited\n"), 0o644)).To(Succeed())
		runGitInRepo(repo, "add", "-A")
		runGitInRepo(repo, "commit", "-q", "-m", "change")

		report, _ := runCoachCodesignal(repo, base)

		Expect(report.Summary.FilesUnanalyzed).To(Equal(1))
	})
})
