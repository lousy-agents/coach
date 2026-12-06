package main

import (
	"regexp"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const repeatedUnresolvedCallsService = "package service\n\ntype Store interface{ Get() int }\n\nfunc UseInterface(s Store) int { return s.Get() + s.Get() + s.Get() }\n\nfunc UseFunc(f func() int) int { return f() + f() }\n"

const repeatedUnresolvedCallsHandler = "package handlers\n\nimport \"example.com/app/pkg/service\"\n\nfunc Handler(s service.Store) int {\n\treturn service.UseInterface(s) + service.UseFunc(func() int { return 1 })\n}\n"

var _ = Describe("the text report collapses repeated project diagnostics (#935)", func() {
	repeatedUnresolvedCallsRepo := func() string {
		repo := newTempGitRepo()
		commitFile(repo, "go.mod", goModuleFile)
		commitFile(repo, "pkg/service/svc.go", repeatedUnresolvedCallsService)
		commitFile(repo, "pkg/handlers/h.go", repeatedUnresolvedCallsHandler)
		commitFile(repo, "pkg/handlers/route.go", "package handlers\n\nimport \"net/http\"\n\nfunc Route(w http.ResponseWriter, r *http.Request) {}\n")
		commitFile(repo, "pkg/db/db.go", "package db\n\nfunc Q() {}\n")
		commitFile(repo, "project.json", goLayerBypassPolicyConfigJSON)
		return repo
	}
	functionValueLine := regexp.MustCompile(`(?m)^  project diagnostic: project_call_unresolved_function_value: .+ \(2 occurrences\)$`)
	interfaceLine := regexp.MustCompile(`(?m)^  project diagnostic: project_call_unresolved_interface: .+ \(3 occurrences\)$`)
	projectDiagnosticLines := func(text string) []string {
		var lines []string
		for _, line := range strings.Split(text, "\n") {
			if strings.HasPrefix(strings.TrimSpace(line), "project diagnostic:") {
				lines = append(lines, line)
			}
		}
		return lines
	}

	When("one code repeats across several call sites with one shared message (AC-1)", func() {
		It("prints one line per code carrying the occurrence count", func() {
			stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repeatedUnresolvedCallsRepo(), "--project-config", "project.json")
			Expect(exitCode).To(Equal(0), "stderr: %s stdout: %s", stderr, stdout)

			text := string(stdout)
			Expect(projectDiagnosticLines(text)).To(HaveLen(2), "stdout: %s", text)
			Expect(text).To(MatchRegexp(functionValueLine.String()))
			Expect(text).To(MatchRegexp(interfaceLine.String()))
		})
	})

	When("distinct codes are reported (AC-2)", func() {
		It("still prints a line for each code", func() {
			stdout, _, exitCode := runCoachCodesignalBaselineRaw(repeatedUnresolvedCallsRepo(), "--project-config", "project.json")
			Expect(exitCode).To(Equal(0))

			text := string(stdout)
			Expect(text).To(ContainSubstring("project diagnostic: project_call_unresolved_function_value: "))
			Expect(text).To(ContainSubstring("project diagnostic: project_call_unresolved_interface: "))
		})
	})

	When("project diagnostics follow a header (AC-3)", func() {
		It("names the project diagnostic count beside the report diagnostic count", func() {
			stdout, _, exitCode := runCoachCodesignalBaselineRaw(repeatedUnresolvedCallsRepo(), "--project-config", "project.json")
			Expect(exitCode).To(Equal(0))

			Expect(string(stdout)).To(ContainSubstring("diagnostics: 0, project diagnostics: 5\n"))
		})
	})

	When("--top or --min-severity narrows the findings (AC-4)", func() {
		DescribeTable("the project diagnostics are neither dropped nor recounted",
			func(narrowing ...string) {
				args := append([]string{"--project-config", "project.json"}, narrowing...)
				stdout, _, exitCode := runCoachCodesignalBaselineRaw(repeatedUnresolvedCallsRepo(), args...)
				Expect(exitCode).To(Equal(0))

				text := string(stdout)
				Expect(text).To(MatchRegexp(functionValueLine.String()))
				Expect(text).To(MatchRegexp(interfaceLine.String()))
				Expect(text).To(ContainSubstring("project diagnostics: 5\n"))
			},
			Entry("--top 1", "--top", "1"),
			Entry("--min-severity high", "--min-severity", "high"),
		)
	})

	// Pin: production already holds this, and the JSON schema must not change under #935.
	When("the report is JSON", func() {
		It("keeps one project coverage diagnostic per call site, each with its path", func() {
			stdout, _, exitCode := runCoachCodesignalBaselineRaw(repeatedUnresolvedCallsRepo(), "--project-config", "project.json", "--format=json")
			Expect(exitCode).To(Equal(0))

			coverage := decodeCoachReport(stdout).ProjectCoverage
			Expect(coverage).NotTo(BeNil())
			Expect(coverage.Diagnostics).To(HaveLen(5))
			for _, diagnostic := range coverage.Diagnostics {
				Expect(diagnostic.Path).NotTo(BeEmpty())
			}
		})
	})
})
