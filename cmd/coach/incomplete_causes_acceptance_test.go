package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// firstScreenCauses are the causes the text report names after "cause:" under its project coverage line, with the
// continuation lines of a cause joined by a line break, and how many more it says are listed further down.
func firstScreenCauses(text string) (causes []string, more int) {
	andMore := regexp.MustCompile(`^  and (\d+) more, listed `)
	for _, line := range strings.Split(text, "\n") {
		switch {
		case strings.HasPrefix(line, "  cause: "):
			causes = append(causes, strings.TrimPrefix(line, "  cause: "))
		case strings.HasPrefix(line, "    ") && len(causes) > 0 && more == 0:
			causes[len(causes)-1] += "\n" + strings.TrimPrefix(line, "    ")
		case andMore.MatchString(line) && more == 0:
			more, _ = strconv.Atoi(andMore.FindStringSubmatch(line)[1])
		}
	}
	return causes, more
}

var _ = Describe("coach codesignal --format json names why a scan is incomplete, as the text report does (GitHub issue #999)", func() {
	scanOf := func(files map[string]string, environment func() []string, args ...string) (stdout, stderr []byte, exitCode int) {
		GinkgoHelper()
		repo := newTempGitRepo()
		commitFiles(repo, files)
		return runCoachBinary(commandPath, repo, environment(), append([]string{"codesignal", "--baseline", "--project-language", "go"}, args...)...)
	}

	DescribeTable("carries the causes of the first screen, in the order the text report prints them, and counts the rest",
		func(files map[string]string, environment func() []string) {
			text, stderr, exitCode := scanOf(files, environment)
			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			causes, more := firstScreenCauses(string(text))
			Expect(causes).NotTo(BeEmpty(), "the text report names a cause:\n%s", text)

			stdout, stderr, exitCode := scanOf(files, environment, "--format=json")
			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			report := decodeCoachReport(stdout)

			Expect(report.IncompleteCauses).To(HaveLen(len(causes) + more))
			Expect(report.IncompleteCauses[:len(causes)]).To(Equal(causes))
		},
		Entry("go is not on PATH", goLabFiles(goModuleFile), onlyGitOnPath),
		Entry("go is older than go.mod requires", goLabFiles(goModNewerThanInstalled), callerEnvironmentWith("GOTOOLCHAIN=local")),
	)

	It("names the Go toolchain and the remedy in the first cause, which is what an agent is told", func() {
		stdout, stderr, exitCode := scanOf(goLabFiles(goModuleFile), onlyGitOnPath, "--format=json")
		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)

		Expect(decodeCoachReport(stdout).IncompleteCauses).To(ContainElement(And(ContainSubstring("Go toolchain"), ContainSubstring("PATH"))))
	})

	DescribeTable("carries an empty list of causes for a scan that is complete, never an absent key",
		func(scan func() []byte) {
			stdout := scan()

			Expect(string(stdout)).To(ContainSubstring(`"incomplete_causes":[]`))
			Expect(decodeCoachReport(stdout).IncompleteCauses).To(BeEmpty())
		},
		Entry("a scan with no project policy, schema 1", func() []byte {
			stdout, stderr, exitCode := scanOf(map[string]string{"go.mod": goModuleFile, "pkg/db/db.go": dbPackageFile}, os.Environ, "--format=json")
			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			return stdout
		}),
		Entry("a scan with a project policy, schema 2", func() []byte {
			return healthyFirstScreenLab().scanIn(true, os.Environ(), "--format=json").stdout
		}),
	)

	It("names the base side's causes with the side, as the text report shows them under its base line", func() {
		lab := healthyFirstScreenLab()
		lab.baseGoMod = goModNewerThanInstalled
		text := lab.scanIn(true, os.Environ())
		scanned := lab.scanIn(true, os.Environ(), "--format=json")
		baseCauses := []string{}
		for _, line := range strings.Split(string(text.stdout), "\n") {
			if strings.HasPrefix(line, "  cause: ") {
				baseCauses = append(baseCauses, strings.TrimPrefix(line, "  cause: "))
			}
		}
		Expect(baseCauses).NotTo(BeEmpty(), "the text report names the base's cause:\n%s", text.stdout)

		report := decodeCoachReport(scanned.stdout)

		Expect(report.IncompleteCauses).To(HaveLen(len(baseCauses)))
		Expect(report.IncompleteCauses[0]).To(HavePrefix("base "))
		Expect(report.IncompleteCauses[0]).To(ContainSubstring(": " + strings.SplitN(baseCauses[0], "\n", 2)[0]))
		Expect(report.IncompleteCauses[0]).To(ContainSubstring("go.mod requires Go 1.99 or later"))
	})

	It("names the diagnostic that made a --worktree scan incomplete when no project coverage did", func() {
		repo := newTempGitRepo()
		commitFile(repo, "go.mod", goModuleFile)
		commitFile(repo, "pkg/model/other.go", "package model\n")
		commitFile(repo, "pkg/model/m.go", "package model\n\nvar Value = 1\n")
		Expect(os.Remove(filepath.Join(repo, "pkg/model/m.go"))).To(Succeed())
		Expect(os.Symlink("other.go", filepath.Join(repo, "pkg/model/m.go"))).To(Succeed())

		stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, "--worktree", "--format=json", "--fail-on-incomplete-coverage")

		Expect(exitCode).To(Equal(3), "stderr: %s", stderr)
		report := decodeCoachReport(stdout)
		skipped := diagnosticsOfKind(report.Diagnostics, "worktree_symlink_skipped")
		Expect(skipped).NotTo(BeEmpty())
		Expect(report.IncompleteCauses).To(ContainElement("worktree_symlink_skipped: " + skipped[0].Message))
	})

	for _, mode := range scopePolicyModes {
		It("names a policy that HEAD selects and the disk lacks, under "+mode.name+", as the cause of the exit 3", func() {
			repo, base := diskPolicyRepo(scopePolicyFile{coachConfigPath, goLayerPolicyConfigJSON})
			Expect(os.Remove(filepath.Join(repo, coachConfigPath))).To(Succeed())

			stdout, stderr, exitCode := mode.run(repo, base, "--format=json", failOnIncompleteCoverageFlag)

			Expect(exitCode).To(Equal(3), "stdout=%s stderr=%s", stdout, stderr)
			report := decodeCoachReport(stdout)
			absent := diagnosticsOfKind(report.Diagnostics, "project_policy_absent_on_disk")
			Expect(absent).NotTo(BeEmpty())
			Expect(report.IncompleteCauses).To(Equal([]string{"project_policy_absent_on_disk: " + absent[0].Message}))
		})
	}
})
