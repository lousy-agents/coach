package main

import (
	"os"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// The usage text and the behavior agree (gate 6): a usage line that shows `[--no-interactive]` is a form that works without a
// terminal. The two guided modes need one, by design, because they ask a person to approve a policy or a mise change, so
// their usage lines do not advertise the flag, and a run that gives it is refused and writes nothing.
var _ = Describe("coach codesignal's usage lists --no-interactive only on the forms that work without a terminal", func() {
	guidedForms := map[string][]string{
		"--suggest-project-config --project-language typescript": {"--baseline", "--suggest-project-config", "--project-language", "typescript"},
		"--prepare-compiler --project-language typescript":       {"--baseline", "--prepare-compiler", "--project-language", "typescript"},
	}

	usageLines := func() []string {
		repo := newTempGitRepo()
		stdout, stderr, _ := runCoachBinary(commandPath, repo, nil, "codesignal", "--help")
		return strings.Split(string(stdout)+string(stderr), "\n")
	}

	DescribeTable("a guided mode's usage line does not show [--no-interactive]",
		func(marker string) {
			var found []string
			for _, line := range usageLines() {
				if strings.Contains(line, marker) {
					found = append(found, line)
				}
			}
			Expect(found).NotTo(BeEmpty(), "the usage names this form")
			for _, line := range found {
				Expect(line).NotTo(ContainSubstring("--no-interactive"), "this form needs a terminal; the usage line must not offer the flag: %q", line)
			}
		},
		Entry("the guided TypeScript policy authoring line", "--suggest-project-config --project-language typescript"),
		Entry("the guided compiler setup line", "--prepare-compiler --project-language typescript"),
	)

	DescribeTable("a run of a guided mode with --no-interactive is refused and writes nothing",
		func(marker string) {
			repo := newTempGitRepo()
			commitFile(repo, "package.json", `{"name":"example","version":"1.0.0","devDependencies":{"typescript":"^5"}}`+"\n")
			commitFile(repo, "tsconfig.json", `{"compilerOptions":{}}`+"\n")
			args := append([]string{"codesignal"}, guidedForms[marker]...)

			stdout, stderr, exitCode := runCoachBinary(commandPath, repo, nil, append(args, "--no-interactive")...)

			Expect(exitCode).To(Equal(2), "stdout: %s stderr: %s", stdout, stderr)
			Expect(stdout).To(BeEmpty())
			_, statErr := os.Stat(filepath.Join(repo, ".lousy-agents", "coach.json"))
			Expect(os.IsNotExist(statErr)).To(BeTrue(), "no policy is written")
		},
		Entry("the guided TypeScript policy authoring", "--suggest-project-config --project-language typescript"),
		Entry("the guided compiler setup", "--prepare-compiler --project-language typescript"),
	)
})
