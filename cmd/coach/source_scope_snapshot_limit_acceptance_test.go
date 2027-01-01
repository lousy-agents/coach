package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// coachWritingFilesOfAtMost runs coach so that no file it writes can pass limit KiB.
func coachWritingFilesOfAtMost(limitKiB string, repo string, args ...string) (output string, exitCode int) {
	GinkgoHelper()
	command := exec.Command("bash", append([]string{"-c", `ulimit -f "$1"; shift; exec "$@"`, "bash", limitKiB, commandPath}, args...)...)
	command.Dir = repo
	command.Env = os.Environ()
	out, err := command.CombinedOutput()
	if err != nil {
		Expect(err).To(BeAssignableToTypeOf(&exec.ExitError{}), "%s", out)
	}
	return string(out), command.ProcessState.ExitCode()
}

var _ = Describe("coach codesignal does not fill temporary storage to classify source scope", func() {
	const assetBytes = 30 << 20
	goRepo := func() string {
		repo := newTempGitRepo()
		commitFiles(repo, map[string]string{"go.mod": "module x\n\ngo 1.25\n", "main.go": "package main\n\nfunc main() {}\n"})
		return repo
	}

	It("writes no content of a file that the classification does not read", func() {
		repo := goRepo()
		commitRepeatedAsset(repo, assetBytes, 1)

		output, exitCode := coachWritingFilesOfAtMost("2048", repo, "codesignal", "--baseline")

		Expect(exitCode).To(Equal(0), output)
	})

	It("stops, and says how to scan, when the files it reads pass 512 MiB", func() {
		repo := goRepo()
		// One blob of data under 18 names, which the classification reads as it does every .json file.
		commitRepeatedAsset(repo, assetBytes, 1)
		oid := strings.TrimSpace(gitOutputIn(repo, "rev-parse", "HEAD:assets/blob-00.bin"))
		for i := range 18 {
			runGitInRepo(repo, "update-index", "--add", "--cacheinfo", fmt.Sprintf("100644,%s,data/%02d.json", oid, i))
		}
		runGitInRepo(repo, "commit", "-q", "-m", "data as JSON")

		stdout, stderr, exitCode := runCoachBinary(commandPath, repo, commitEnv, "codesignal", "--baseline")

		Expect(exitCode).NotTo(Equal(0), "%s", stdout)
		Expect(string(stderr)).To(ContainSubstring("larger than 536870912 bytes"))
		Expect(string(stderr)).To(ContainSubstring("--scope all"))
	})
})

// gitInput runs git in repo with input on standard input and returns what it prints.
func gitInput(repo, input string, args ...string) string {
	GinkgoHelper()
	command := exec.Command("git", args...)
	command.Dir = repo
	command.Env = commitEnv
	command.Stdin = strings.NewReader(input)
	output, err := command.Output()
	Expect(err).NotTo(HaveOccurred(), "git %v", args)
	return strings.TrimSpace(string(output))
}

var _ = Describe("coach codesignal counts the disk that small files and directories take while classifying source scope", func() {
	// A file or directory takes at least one 4 KiB block, so 512 MiB holds 131,072 of them.
	const copies, perCopy = 65, 2048

	// commitCopies adds copies directories to HEAD, each holding the same perCopy entries that entry names.
	commitCopies := func(repo string, entry func(i int) string) {
		GinkgoHelper()
		var entries, root strings.Builder
		for i := range perCopy {
			entries.WriteString(entry(i))
		}
		subtree := gitInput(repo, entries.String(), "mktree")
		root.WriteString(gitOutputIn(repo, "ls-tree", "HEAD"))
		for i := range copies {
			fmt.Fprintf(&root, "040000 tree %s\tzz%02d\n", subtree, i)
		}
		commit := gitInput(repo, "", "commit-tree", gitInput(repo, root.String(), "mktree"), "-p", "HEAD", "-m", "many entries")
		runGitInRepo(repo, "update-ref", "HEAD", commit)
	}
	tinyFiles := func(extension string) func(string) {
		return func(repo string) {
			blob := gitInput(repo, "1", "hash-object", "-w", "--stdin")
			commitCopies(repo, func(i int) string { return fmt.Sprintf("100644 blob %s\t%04d.%s\n", blob, i, extension) })
		}
	}
	directoriesOfOneEmptyFile := func(repo string) {
		blob := gitInput(repo, "", "hash-object", "-w", "--stdin")
		directory := gitInput(repo, fmt.Sprintf("100644 blob %s\tf.bin\n", blob), "mktree")
		commitCopies(repo, func(i int) string { return fmt.Sprintf("040000 tree %s\t%04d\n", directory, i) })
	}
	scan := func(commit func(string)) (stderr string, exitCode int) {
		GinkgoHelper()
		repo := newTempGitRepo()
		commitFiles(repo, map[string]string{"go.mod": "module x\n\ngo 1.25\n", "main.go": "package main\n\nfunc main() {}\n"})
		commit(repo)
		_, errOutput, code := runCoachBinary(commandPath, repo, commitEnv, "codesignal", "--baseline")
		return string(errOutput), code
	}

	DescribeTable("stops when what it cannot leave empty would take more than 512 MiB of blocks",
		func(commit func(string)) {
			stderr, exitCode := scan(commit)

			Expect(exitCode).NotTo(Equal(0))
			Expect(stderr).To(ContainSubstring("larger than 536870912 bytes"))
		},
		Entry("many tiny files that it reads", tinyFiles("json")),
		Entry("many directories", directoriesOfOneEmptyFile),
	)

	It("scans a repository with that many tiny files that it does not read", func() {
		stderr, exitCode := scan(tinyFiles("bin"))

		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
	})
})
