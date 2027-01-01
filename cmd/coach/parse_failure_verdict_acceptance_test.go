package main

import (
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// A supported file that Coach could not parse is named in the text verdict, with its own clause: it is not folded into
// "additional diagnostics were recorded" or into the count of paths that were not analyzed, and a file in a language Coach does
// not analyse stays a sentence of its own. The verdict is the qualified form whenever such a file changed. The exit code and the
// JSON report are as they were.
//
// Rows labelled "red" fail before the change; rows labelled "pin" assert behaviour that already holds and stay green.
var _ = Describe("coach codesignal names a file it could not parse in the text verdict", func() {
	const (
		qualifiedLead = "No active CodeSignal findings, but the analysis is incomplete: "
		brokenGo      = "package a\n\nfunc G( {\n"
		validGo       = "package a\n\nfunc G() {}\n"
	)

	verdictLine := func(stdout []byte) string {
		GinkgoHelper()
		for _, line := range strings.Split(string(stdout), "\n") {
			if strings.HasPrefix(line, "No active CodeSignal findings") {
				return line
			}
		}
		Fail("no verdict line in:\n" + string(stdout))
		return ""
	}

	When("a changed Go file could not be parsed and no project policy is selected", func() {
		It("red: names an added file and says it could not be parsed, in the qualified verdict", func() {
			repo := newTempGitRepo()
			base := commitFile(repo, "a.go", validGo)
			commitFile(repo, "b.go", brokenGo)

			stdout, stderr, exitCode := runCoachCodesignalRaw(repo, base)

			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			Expect(verdictLine(stdout)).To(Equal(qualifiedLead+"1 file could not be parsed and was analyzed only in part (b.go)."), "%s", stdout)
		})

		It("red: names a modified file that was valid at the base", func() {
			repo := newTempGitRepo()
			base := commitFile(repo, "a.go", validGo)
			commitFile(repo, "a.go", brokenGo)

			stdout, _, exitCode := runCoachCodesignalRaw(repo, base)

			Expect(exitCode).To(Equal(0))
			Expect(verdictLine(stdout)).To(Equal(qualifiedLead+"1 file could not be parsed and was analyzed only in part (a.go)."), "%s", stdout)
		})

		It("red: names a TypeScript file the same way", func() {
			repo := newTempGitRepo()
			base := commitFile(repo, "a.ts", "export const a = 1;\n")
			commitFile(repo, "b.ts", "export const b = ;;; (\n")

			stdout, _, exitCode := runCoachCodesignalRaw(repo, base)

			Expect(exitCode).To(Equal(0))
			Expect(verdictLine(stdout)).To(Equal(qualifiedLead+"1 file could not be parsed and was analyzed only in part (b.ts)."), "%s", stdout)
		})

		It("red: names every file when several could not be parsed, in path order", func() {
			repo := newTempGitRepo()
			base := commitFile(repo, "a.go", validGo)
			commitFile(repo, "z.go", brokenGo)
			commitFile(repo, "b.go", brokenGo)

			stdout, _, _ := runCoachCodesignalRaw(repo, base)

			Expect(verdictLine(stdout)).To(Equal(qualifiedLead+"2 files could not be parsed and were analyzed only in part (b.go, z.go)."), "%s", stdout)
		})

		It("red: names the first few and counts the rest when many could not be parsed", func() {
			repo := newTempGitRepo()
			base := commitFile(repo, "a.go", validGo)
			for _, name := range []string{"b.go", "c.go", "d.go", "e.go", "f.go"} {
				commitFile(repo, name, brokenGo)
			}

			stdout, _, _ := runCoachCodesignalRaw(repo, base)

			Expect(verdictLine(stdout)).To(Equal(qualifiedLead+"5 files could not be parsed and were analyzed only in part (b.go, c.go, d.go and 2 more)."), "%s", stdout)
		})

		It("red: keeps a file in a language Coach does not analyse as a sentence of its own, and does not count it as a path that was not analyzed", func() {
			repo := newTempGitRepo()
			base := commitFile(repo, "a.go", validGo)
			commitFile(repo, "b.go", brokenGo)
			commitFile(repo, "README.md", "# Notes\n")

			stdout, _, exitCode := runCoachCodesignalRaw(repo, base)

			Expect(exitCode).To(Equal(0))
			Expect(verdictLine(stdout)).To(Equal(qualifiedLead+"1 file could not be parsed and was analyzed only in part (b.go). 1 changed path is not source Coach analyses."), "%s", stdout)
			Expect(string(stdout)).NotTo(ContainSubstring("was not analyzed"), "%s", stdout)
		})

		It("red: gives a file that could not be parsed and an empty file a clause each, not one count", func() {
			repo := newTempGitRepo()
			base := commitFile(repo, "a.go", validGo)
			commitFile(repo, "b.go", brokenGo)
			commitFile(repo, "empty.go", "")

			stdout, _, _ := runCoachCodesignalRaw(repo, base)

			Expect(verdictLine(stdout)).To(Equal(qualifiedLead+"1 path was not analyzed; 1 file could not be parsed and was analyzed only in part (b.go)."), "%s", stdout)
		})

		It("red: says the same of a committed repository read with --baseline", func() {
			repo := newTempGitRepo()
			commitFile(repo, "a.go", validGo)
			commitFile(repo, "b.go", brokenGo)

			stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo)

			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			Expect(verdictLine(stdout)).To(Equal(qualifiedLead+"1 file could not be parsed and was analyzed only in part (b.go)."), "%s", stdout)
		})

		It("pin: exits 0 with and without --fail-on-incomplete-coverage, because no project coverage is required", func() {
			repo := newTempGitRepo()
			base := commitFile(repo, "a.go", validGo)
			commitFile(repo, "b.go", brokenGo)

			_, _, plain := runCoachCodesignalRaw(repo, base)
			_, _, strict := runCoachCodesignalRaw(repo, base, "--fail-on-incomplete-coverage")

			Expect(plain).To(Equal(0))
			Expect(strict).To(Equal(0))
		})

		It("pin: leaves the JSON report as it is: the file is no unanalyzed path and its syntax_errors diagnostic stays", func() {
			repo := newTempGitRepo()
			base := commitFile(repo, "a.go", validGo)
			commitFile(repo, "b.go", brokenGo)

			stdout, stderr, exitCode := runCoachCodesignalRaw(repo, base, "--format", "json")

			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			report := decodeCoachReport(stdout)
			Expect(report.Summary.FilesUnanalyzed).To(Equal(0))
			Expect(report.Diagnostics).To(ContainElement(And(HaveField("Path", "b.go"), HaveField("Kind", "syntax_errors"))))
		})

		It("pin: says nothing of a parse failure when the change fixes a file that did not parse at the base", func() {
			repo := newTempGitRepo()
			base := commitFile(repo, "a.go", brokenGo)
			commitFile(repo, "a.go", validGo)

			stdout, _, _ := runCoachCodesignalRaw(repo, base)

			Expect(string(stdout)).NotTo(ContainSubstring("could not be parsed"), "%s", stdout)
		})

		It("pin: leaves a file that parses with no clause of this kind", func() {
			repo := newTempGitRepo()
			base := commitFile(repo, "a.go", validGo)
			commitFile(repo, "b.go", "package a\n\nfunc H() {}\n")

			stdout, _, _ := runCoachCodesignalRaw(repo, base)

			Expect(string(stdout)).NotTo(ContainSubstring("could not be parsed"), "%s", stdout)
			Expect(string(stdout)).To(HavePrefix("coach dev\nscope: "), "%s", stdout)
		})
	})

	When("a changed Go file could not be parsed and a project policy is selected", func() {
		const policy = `{"schema_version":"1","roots":["."]}` + "\n"

		scan := func(extra ...string) ([]byte, int) {
			GinkgoHelper()
			repo := newTempGitRepo()
			commitFile(repo, "go.mod", goModuleFile)
			commitFile(repo, "a.go", validGo)
			base := commitFile(repo, "project.json", policy)
			commitFile(repo, "b.go", brokenGo)
			args := append([]string{"--project-config", "project.json", "--project-language", "go"}, extra...)
			stdout, stderr, exitCode := runCoachCodesignalRaw(repo, base, args...)
			Expect(stdout).NotTo(BeEmpty(), "stderr: %s", stderr)
			return stdout, exitCode
		}

		It("red: names the file and says it could not be parsed, beside the project clause", func() {
			stdout, exitCode := scan()

			Expect(exitCode).To(Equal(0))
			Expect(verdictLine(stdout)).To(Equal(qualifiedLead+"1 file could not be parsed and was analyzed only in part (b.go); project analysis did not complete."), "%s", stdout)
		})

		It("pin: exits 3 under --fail-on-incomplete-coverage, because the project model is incomplete", func() {
			_, exitCode := scan("--fail-on-incomplete-coverage")

			Expect(exitCode).To(Equal(3))
		})
	})
})
