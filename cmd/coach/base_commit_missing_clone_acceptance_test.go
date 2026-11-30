package main

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// The --base commit is missing from the clone Coach reads. The message names the commit and the clone it is missing from,
// and the remedies that work there. A git that is genuinely older than 2.44 is still told that it cannot be told not to
// fetch, because that is true of it. (#1029)
var _ = Describe("coach codesignal says which --base commit a clone lacks, and which clone that is (#1029)", func() {
	const absentBase = "0123456789abcdef0123456789abcdef01234567"
	const gitVersionPattern = `git \d+\.\d+|use git|cannot be told`

	var source, base string

	BeforeEach(func() {
		source = newTempGitRepo()
		commitFiles(source, map[string]string{
			"go.mod":     goModuleFile,
			"pkg/a/a.go": "package a\n\nfunc A() {}\n",
		})
		base = strings.TrimSpace(gitOutputIn(source, "rev-parse", "HEAD"))
		commitFiles(source, map[string]string{"pkg/b/b.go": "package b\n\nfunc B() {}\n"})
	})

	When("the clone is shallow and lacks the --base commit", func() {
		It("names the missing commit and the shallow clone, gives the fetch-depth remedy, and says no git version", func() {
			shallow := filepath.Join(GinkgoT().TempDir(), "shallow")
			gitOutputIn(GinkgoT().TempDir(), "clone", "--quiet", "--depth", "1", "file://"+source, shallow)

			_, stderr, exitCode := runCoachBinary(commandPath, shallow, nil, "codesignal", "--base", base)

			message := string(stderr)
			Expect(exitCode).To(Equal(1), "stderr: %s", message)
			Expect(message).To(ContainSubstring(base), "names the missing commit: %s", message)
			Expect(message).To(ContainSubstring("shallow clone"), "names the shallow clone: %s", message)
			Expect(message).To(ContainSubstring("fetch-depth"), "the remedy names fetch-depth: %s", message)
			Expect(message).To(MatchRegexp(`--deepen|--unshallow`), "the remedy names --deepen or --unshallow: %s", message)
			Expect(message).NotTo(MatchRegexp(gitVersionPattern), "the cause is the missing commit, not the git version: %s", message)
		})
	})

	When("the clone is complete and lacks the --base commit", func() {
		It("names the missing commit as the cause, not a shallow clone and not the git version", func() {
			full := filepath.Join(GinkgoT().TempDir(), "full")
			gitOutputIn(GinkgoT().TempDir(), "clone", "--quiet", "file://"+source, full)

			_, stderr, exitCode := runCoachBinary(commandPath, full, nil, "codesignal", "--base", absentBase)

			message := string(stderr)
			Expect(exitCode).To(Equal(1), "stderr: %s", message)
			Expect(message).To(ContainSubstring(absentBase), "names the missing commit: %s", message)
			Expect(message).To(MatchRegexp(`(?i)not (in|present in) (this|the) (repository|clone)`), "the true cause: %s", message)
			Expect(message).NotTo(ContainSubstring("shallow"), "a complete clone is not shallow: %s", message)
			Expect(message).NotTo(MatchRegexp(gitVersionPattern), "the cause is the missing commit, not the git version: %s", message)
		})
	})

	When("the clone is a blob:none partial clone whose checkout holds every file the scan reads", func() {
		It("still analyzes the --base commit", func() {
			partial := completePartialCloneOf(source, func(bare string) string { return "file://" + bare })

			stdout, stderr, exitCode := runCoachBinary(commandPath, partial, nil, "codesignal", "--base", base)

			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			Expect(string(stdout)).To(ContainSubstring("scope: production"), "the report is printed: %s", stdout)
		})
	})

	When("the installed git is genuinely older than 2.44 and the clone lacks objects the scan reads", func() {
		It("still gets the old-git message", func() {
			major, minor := installedGitMajorMinor()
			if major > 2 || (major == 2 && minor >= 44) {
				Skip(fmt.Sprintf("the installed git is %d.%d; the old-git message applies only before 2.44", major, minor))
			}
			partial := partialCloneOf(source, func(bare string) string { return "file://" + bare })

			_, stderr, exitCode := runCoachBinary(commandPath, partial, nil, "codesignal", "--base", base)

			message := string(stderr)
			Expect(exitCode).To(Equal(1), "stderr: %s", message)
			Expect(message).To(ContainSubstring(fmt.Sprintf("this repository is a partial clone, git %d.%d", major, minor)), "%s", message)
			Expect(message).To(ContainSubstring("cannot be told not to fetch missing objects"), "%s", message)
			Expect(message).To(ContainSubstring("use git 2.44 or later"), "%s", message)
		})
	})
})

func installedGitMajorMinor() (major, minor int) {
	output, err := exec.Command("git", "version").CombinedOutput()
	Expect(err).NotTo(HaveOccurred(), "git version: %s", output)
	match := regexp.MustCompile(`git version (\d+)\.(\d+)`).FindStringSubmatch(string(output))
	Expect(match).NotTo(BeNil(), "git version output: %s", output)
	major, _ = strconv.Atoi(match[1])
	minor, _ = strconv.Atoi(match[2])
	return major, minor
}
