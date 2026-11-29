package validationtasks

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

type builtFixture struct {
	output     string
	exitCode   int
	repository string
}

func buildFixtureIn(smokeDir, repository string) builtFixture {
	GinkgoHelper()
	command := exec.Command(repositoryPath(smokeFixtureBuilderScript), smokeDir, repository)
	output, err := command.CombinedOutput()
	result := builtFixture{output: string(output), repository: repository}
	var exitErr *exec.ExitError
	switch {
	case err == nil:
	case errors.As(err, &exitErr):
		result.exitCode = exitErr.ExitCode()
	default:
		Fail("the fixture builder could not be started: " + err.Error())
	}
	return result
}

func gitOutput(repository string, arguments ...string) string {
	GinkgoHelper()
	command := exec.Command("git", append([]string{"-C", repository}, arguments...)...)
	output, err := command.CombinedOutput()
	Expect(err).NotTo(HaveOccurred(), "git %v: %s", arguments, output)
	return strings.TrimSpace(string(output))
}

var _ = Describe("the release smoke fixture builder (#276, AC-4 to AC-6)", func() {
	It("builds a new repository of two commits whose second tree is the committed expectation", func() {
		repository := filepath.Join(GinkgoT().TempDir(), "fixture")

		result := buildFixtureIn(repositoryPath(releaseSmokeDirectory), repository)

		Expect(result.exitCode).To(Equal(0), "output:\n%s", result.output)
		Expect(gitOutput(repository, "rev-list", "--count", "HEAD")).To(Equal("2"))
		Expect(gitOutput(repository, "rev-parse", "HEAD^{tree}")).To(Equal(readExpected().Tree))
		Expect(result.output).To(ContainSubstring("tree=" + readExpected().Tree))
		Expect(result.output).To(ContainSubstring("first_commit=" + gitOutput(repository, "rev-list", "--max-parents=0", "HEAD")))
	})

	It("holds the first state in the first commit and the second state in the second", func() {
		repository := filepath.Join(GinkgoT().TempDir(), "fixture")
		buildFixtureIn(repositoryPath(releaseSmokeDirectory), repository)

		Expect(gitOutput(repository, "ls-tree", "-r", "--name-only", "HEAD~1")).To(ContainSubstring("legacy/legacy.go"))
		second := gitOutput(repository, "ls-tree", "-r", "--name-only", "HEAD")
		Expect(second).NotTo(ContainSubstring("legacy"), "a file only the first state has is gone from the second")
		Expect(second).To(ContainSubstring("util/util.go"), "the nested package is there")
		Expect(second).To(ContainSubstring("go.mod"))
		Expect(second).NotTo(ContainSubstring(".fixture"), "the suffix that keeps the sources out of the Coach checkout's own analysis is removed")
	})

	It("leaves nothing but the committed files in the working tree", func() {
		repository := filepath.Join(GinkgoT().TempDir(), "fixture")
		buildFixtureIn(repositoryPath(releaseSmokeDirectory), repository)

		Expect(gitOutput(repository, "status", "--porcelain")).To(BeEmpty())
	})

	It("is not affected by the caller's git configuration", func() {
		home := GinkgoT().TempDir()
		Expect(os.WriteFile(filepath.Join(home, ".gitconfig"), []byte("[commit]\n\tgpgsign = true\n[core]\n\tautocrlf = true\n[init]\n\tdefaultBranch = other\n"), 0o644)).To(Succeed())
		repository := filepath.Join(GinkgoT().TempDir(), "fixture")
		command := exec.Command(repositoryPath(smokeFixtureBuilderScript), repositoryPath(releaseSmokeDirectory), repository)
		command.Env = append(os.Environ(), "HOME="+home, "GIT_CONFIG_GLOBAL="+filepath.Join(home, ".gitconfig"))

		output, err := command.CombinedOutput()

		Expect(err).NotTo(HaveOccurred(), "output:\n%s", output)
		Expect(gitOutput(repository, "rev-parse", "HEAD^{tree}")).To(Equal(readExpected().Tree))
	})

	It("refuses to build inside a git working tree", func() {
		checkout := GinkgoT().TempDir()
		Expect(exec.Command("git", "init", "-q", checkout).Run()).To(Succeed())

		result := buildFixtureIn(repositoryPath(releaseSmokeDirectory), filepath.Join(checkout, "fixture"))

		Expect(result.exitCode).To(Equal(1), "output:\n%s", result.output)
		Expect(result.output).To(ContainSubstring("inside a git working tree"))
	})

	It("refuses a repository directory that already holds files", func() {
		directory := GinkgoT().TempDir()
		Expect(os.WriteFile(filepath.Join(directory, "leftover"), []byte("x"), 0o644)).To(Succeed())

		result := buildFixtureIn(repositoryPath(releaseSmokeDirectory), directory)

		Expect(result.exitCode).To(Equal(1), "output:\n%s", result.output)
		Expect(result.output).To(ContainSubstring("not empty"))
	})

	It("ignores git environment variables that would redirect it to another repository", func() {
		scratch := GinkgoT().TempDir()
		repository := filepath.Join(GinkgoT().TempDir(), "fixture")
		command := exec.Command(repositoryPath(smokeFixtureBuilderScript), repositoryPath(releaseSmokeDirectory), repository)
		command.Env = append(os.Environ(),
			"GIT_DIR="+filepath.Join(scratch, "elsewhere.git"), "GIT_WORK_TREE="+scratch, "GIT_INDEX_FILE="+filepath.Join(scratch, "index"))

		output, err := command.CombinedOutput()

		Expect(err).NotTo(HaveOccurred(), "output:\n%s", output)
		Expect(gitOutput(repository, "rev-parse", "HEAD^{tree}")).To(Equal(readExpected().Tree))
		Expect(filepath.Join(scratch, "index")).NotTo(BeAnExistingFile(), "the caller's index file was written to")
	})

	It("commits every file as a regular non-executable file, whatever mode the checkout gave it", func() {
		smokeDir := copySmokeDirectory(func(root string) {
			Expect(os.Chmod(filepath.Join(root, "first", "go.mod.fixture"), 0o755)).To(Succeed())
			Expect(os.Chmod(filepath.Join(root, "second", "util", "util.go.fixture"), 0o755)).To(Succeed())
		})
		repository := filepath.Join(GinkgoT().TempDir(), "fixture")

		result := buildFixtureIn(smokeDir, repository)

		Expect(result.exitCode).To(Equal(0), "output:\n%s", result.output)
		Expect(gitOutput(repository, "rev-parse", "HEAD^{tree}")).To(Equal(readExpected().Tree))
	})

	DescribeTable("exits 2 with a usage line unless it is given two non-empty directories",
		func(arguments ...string) {
			output, err := exec.Command(repositoryPath(smokeFixtureBuilderScript), arguments...).CombinedOutput()

			var exitErr *exec.ExitError
			Expect(errors.As(err, &exitErr)).To(BeTrue(), "output:\n%s", output)
			Expect(exitErr.ExitCode()).To(Equal(2))
			Expect(string(output)).To(ContainSubstring("usage"))
		},
		Entry("one argument", "one"),
		Entry("three arguments", "one", "two", "three"),
		Entry("an empty smoke directory", "", "two"),
		Entry("an empty repository directory", "one", ""),
	)

	DescribeTable("fails naming the smoke directory when a state is missing",
		func(state string) {
			smokeDir := copySmokeDirectory(func(root string) {
				Expect(os.RemoveAll(filepath.Join(root, state))).To(Succeed())
			})

			result := buildFixtureIn(smokeDir, filepath.Join(GinkgoT().TempDir(), "fixture"))

			Expect(result.exitCode).To(Equal(1), "output:\n%s", result.output)
			Expect(result.output).To(ContainSubstring("first and second state"))
		},
		Entry("the first", "first"),
		Entry("the second", "second"),
	)
})
