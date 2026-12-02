package main

import (
	"regexp"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const (
	fileLocalWriteSource = "package other\n\ntype T struct{ F int }\n\nfunc Set(x *T) {\n\tx.F = 1\n}\n"
	activeSignalsHeader  = `(?m)^.*active signals: [^\n]*$`
)

const (
	// twoParameterWriter holds two file-local findings: a state.hidden_input_mutation for each parameter the function writes through.
	twoParameterWriter = "package other\n\ntype T struct{ F int }\n\nfunc Set(a, b *T) {\n\ta.F = 1\n\tb.F = 2\n}\n"
	twoParameterTest   = "package other\n\nimport \"testing\"\n\nfunc TestSet(t *testing.T) {\n\tSet(&T{}, &T{})\n}\n"
)

func firstScreenHeader(text string) string {
	GinkgoHelper()
	header := regexp.MustCompile(activeSignalsHeader).FindString(text)
	Expect(header).NotTo(BeEmpty(), "the report should carry an `active signals:` line: %s", text)
	return header
}

func commitLayerViolation(repo string) {
	commitFile(repo, "go.mod", goModuleFile)
	commitFile(repo, "pkg/db/db.go", dbPackageFile)
	commitFile(repo, "pkg/handlers/handlers.go", handlersImportingDB)
	commitFile(repo, ".lousy-agents/coach.json", goLayerPolicyConfigJSON)
}

var _ = Describe("coach codesignal's first screen says what its two totals count (#991)", func() {
	When("a baseline scan reports a project finding and a file-local finding", func() {
		It("splits `active signals` into the file-local and the project findings, and leaves the Project summary line as it was", func() {
			repo := newTempGitRepo()
			commitLayerViolation(repo)
			commitFile(repo, "pkg/other/other.go", fileLocalWriteSource)

			stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo)

			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			text := string(stdout)
			Expect(firstScreenHeader(text)).To(ContainSubstring("active signals: 2 (1 file-local, 1 project),"))
			Expect(text).To(ContainSubstring("Project summary (project findings only): active=1, "))
		})
	})

	When("a diff scan reports a project finding and a file-local finding", func() {
		It("splits `active signals` the same way", func() {
			repo := newTempGitRepo()
			commitFile(repo, "go.mod", goModuleFile)
			commitFile(repo, "pkg/db/db.go", dbPackageFile)
			commitFile(repo, ".lousy-agents/coach.json", goLayerPolicyConfigJSON)
			base := commitFile(repo, "pkg/handlers/handlers.go", "package handlers\n\nfunc Use() string {\n\treturn \"\"\n}\n")
			commitFile(repo, "pkg/handlers/handlers.go", handlersImportingDB)
			commitFile(repo, "pkg/other/other.go", fileLocalWriteSource)

			stdout, stderr, exitCode := runCoachCodesignalRaw(repo, base)

			Expect(exitCode).To(BeElementOf(0, 3), "stderr: %s", stderr)
			text := string(stdout)
			Expect(firstScreenHeader(text)).To(ContainSubstring("active signals: 2 (1 file-local, 1 project),"))
			Expect(text).To(ContainSubstring("Project summary (project findings only): active=1, "))
		})
	})

	When("the file-local findings outnumber the project findings", func() {
		It("names each kind's own count, not one count twice", func() {
			repo := newTempGitRepo()
			commitLayerViolation(repo)
			commitFile(repo, "pkg/other/other.go", fileLocalWriteSource)
			commitFile(repo, "pkg/more/more.go", strings.Replace(fileLocalWriteSource, "package other", "package more", 1))

			stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo)

			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			Expect(firstScreenHeader(string(stdout))).To(ContainSubstring("active signals: 3 (2 file-local, 1 project),"))
		})
	})

	// #991's own shape: a --base scan with the policy, in production scope, whose changed files hold findings that were
	// already there, so that every finding is existing and the two totals differ by the file-local ones.
	When("a diff edits a file that already holds file-local findings, beside project findings that were already there", func() {
		It("names both kinds in the header and keeps the Project summary's count, with every finding existing", func() {
			repo := newTempGitRepo()
			commitLayerViolation(repo)
			commitFile(repo, "pkg/other/other.go", twoParameterWriter)
			base := commitFile(repo, "pkg/other/other_test.go", twoParameterTest)
			commitFile(repo, "pkg/other/other.go", strings.Replace(twoParameterWriter, "a.F = 1", "a.F = 3", 1))
			commitFile(repo, "pkg/other/other_test.go", strings.Replace(twoParameterTest, "Set(&T{}, &T{})", "Set(&T{}, &T{F: 1})", 1))

			stdout, stderr, exitCode := runCoachCodesignalRaw(repo, base, "--project-config", ".lousy-agents/coach.json", "--no-interactive")

			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			text := string(stdout)
			header := firstScreenHeader(text)
			Expect(header).To(ContainSubstring("scope: production, filtered: 1,"), "the test file is left out by production scope")
			Expect(header).To(ContainSubstring("active signals: 3 (2 file-local, 1 project),"))
			Expect(text).To(ContainSubstring("Project summary (project findings only): active=1, introduced=0, existing=1, "))

			jsonOut, jsonErr, jsonExit := runCoachCodesignalRaw(repo, base, "--project-config", ".lousy-agents/coach.json", "--no-interactive", "--format=json")
			Expect(jsonExit).To(Equal(0), "stderr: %s", jsonErr)
			report := decodeCoachReport(jsonOut)
			existing := 0
			for _, signal := range report.Signals {
				Expect(string(signal.Lifecycle)).To(Equal("existing"), signal.RuleID)
				existing++
			}
			Expect(existing).To(Equal(3), "two file-local findings and the project finding")
		})
	})

	When("--top narrows what is printed", func() {
		It("still splits the full count, because `active signals` is not reduced", func() {
			repo := newTempGitRepo()
			commitLayerViolation(repo)
			commitFile(repo, "pkg/other/other.go", fileLocalWriteSource)

			stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, "--top", "1")

			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			Expect(firstScreenHeader(string(stdout))).To(ContainSubstring("active signals: 2 (1 file-local, 1 project),"))
		})
	})

	When("the two totals agree, because the scan has no file-local finding", func() {
		It("leaves `active signals` as a plain number", func() {
			repo := newTempGitRepo()
			commitLayerViolation(repo)

			stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo)

			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			text := string(stdout)
			Expect(firstScreenHeader(text)).To(ContainSubstring("active signals: 1, "))
			Expect(strings.Contains(firstScreenHeader(text), "file-local")).To(BeFalse())
			Expect(text).To(ContainSubstring("Project summary (project findings only): active=1, "))
		})
	})

	When("no project policy is selected", func() {
		It("leaves `active signals` as a plain number, because there is no Project summary to disagree with", func() {
			repo := newTempGitRepo()
			commitFile(repo, "pkg/other/other.go", fileLocalWriteSource)

			stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo)

			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			text := string(stdout)
			Expect(firstScreenHeader(text)).To(ContainSubstring("active signals: 1, "))
			Expect(text).NotTo(ContainSubstring("Project summary (project findings only):"))
		})
	})

	When("the report is JSON", func() {
		It("keeps summary.active_signals as the sum of both kinds and project_summary.active_changes as the project kind alone", func() {
			repo := newTempGitRepo()
			commitLayerViolation(repo)
			commitFile(repo, "pkg/other/other.go", fileLocalWriteSource)

			stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, "--format=json")

			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			report := decodeCoachReport(stdout)
			Expect(report.Summary.ActiveSignals).To(Equal(2))
			Expect(report.ProjectSummary.ActiveChanges).To(Equal(1))
		})
	})
})
