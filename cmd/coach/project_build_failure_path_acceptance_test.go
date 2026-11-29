package main

import (
	"fmt"
	"os"
	"regexp"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/domain"
)

const packageThatDoesNotBuild = "package service\n\nfunc S() {\n\tundefinedThing()\n}\n"

var leadingSlashFile = regexp.MustCompile(`(^|[\s(])/[A-Za-z0-9_.-]+/[^\s]*\.go:\d+`)

func buildFailures(diagnostics []domain.Diagnostic) []domain.Diagnostic {
	var failures []domain.Diagnostic
	for _, diagnostic := range diagnostics {
		if diagnostic.Code == callGraphBuildFailedCode {
			failures = append(failures, diagnostic)
		}
	}
	return failures
}

var _ = Describe("a build failure names the file as a path in the repository (GitHub issue #993)", func() {
	scan := func(files map[string]string, args ...string) (stdout []byte) {
		GinkgoHelper()
		repo := newTempGitRepo()
		commitFiles(repo, files)
		stdout, stderr, exitCode := runCoachBinary(commandPath, repo, os.Environ(), append([]string{"codesignal", "--baseline", "--project-language", "go"}, args...)...)
		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		return stdout
	}
	labWithService := func(service string) map[string]string {
		lab := healthyFirstScreenLab()
		lab.files["go.mod"] = goModuleFile
		lab.files["pkg/service/s.go"] = service
		return lab.files
	}
	nestedModuleLab := func() map[string]string {
		return map[string]string{
			".lousy-agents/coach.json": fmt.Sprintf(serviceLayerPolicyAtRoot, "b"),
			"a/go.mod":                 goModuleFile,
			"a/pkg/handlers/h.go":      handlerQueryingTheDatabaseDirectly,
			"b/go.mod":                 goModuleFile,
			"b/pkg/service/s.go":       packageThatDoesNotBuild,
		}
	}

	It("says pkg/service/s.go, not /pkg/service/s.go, in the cause the text report names first", func() {
		text := string(scan(labWithService(packageThatDoesNotBuild)))

		Expect(coverageBlock(text)).To(ContainSubstring("cause: project_callgraph_build_failed: pkg/service/s.go:4:2: undefined: undefinedThing"))
		Expect(text).NotTo(MatchRegexp(leadingSlashFile.String()))
	})

	It("says it in the diagnostic's message in the JSON report", func() {
		report := decodeCoachReport(scan(labWithService(packageThatDoesNotBuild), "--format=json"))

		failures := buildFailures(report.ProjectCoverage.Diagnostics)
		Expect(failures).NotTo(BeEmpty())
		for _, failure := range failures {
			Expect(failure.Message).To(HavePrefix("pkg/service/s.go:4:2: undefined: undefinedThing"))
			Expect(failure.Message).NotTo(MatchRegexp(leadingSlashFile.String()))
		}
	})

	It("says it for the base commit that does not build, which the head commit fixes, as the issue's repro scans it", func() {
		repo := newTempGitRepo()
		lab := labWithService(packageThatDoesNotBuild)
		commitFiles(repo, lab)
		base := runGitInRepo(repo, "rev-parse", "HEAD")
		commitFile(repo, "pkg/service/s.go", firstScreenService)

		stdout, stderr, exitCode := runCoachBinary(commandPath, repo, os.Environ(),
			"codesignal", "--base", base, "--project-config", ".lousy-agents/coach.json", "--format=json")

		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		report := decodeCoachReport(stdout)
		Expect(report.BaseProjectCoverage).NotTo(BeNil(), "the report has no base_project_coverage")
		diagnostics := buildFailures(report.BaseProjectCoverage.Diagnostics)
		Expect(diagnostics).NotTo(BeEmpty())
		Expect(diagnostics[0].Message).To(Equal("pkg/service/s.go:4:2: undefined: undefinedThing"))
		Expect(diagnostics[0].Path).To(Equal("."))
	})

	It("says it in the text of the issue's own scan, base broken and head fixed", func() {
		repo := newTempGitRepo()
		commitFiles(repo, labWithService(packageThatDoesNotBuild))
		base := runGitInRepo(repo, "rev-parse", "HEAD")
		commitFile(repo, "pkg/service/s.go", firstScreenService)

		stdout, stderr, exitCode := runCoachBinary(commandPath, repo, os.Environ(),
			"codesignal", "--base", base, "--project-config", ".lousy-agents/coach.json")

		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		Expect(string(stdout)).To(ContainSubstring("cause: project_callgraph_build_failed: pkg/service/s.go:4:2: undefined: undefinedThing"))
	})

	It("keeps the module's directory in the path when the module is not the root of the repository", func() {
		report := decodeCoachReport(scan(nestedModuleLab(), "--format=json"))

		failures := buildFailures(report.ProjectCoverage.Diagnostics)
		Expect(failures).NotTo(BeEmpty())
		var messages []string
		for _, failure := range failures {
			messages = append(messages, failure.Message)
		}
		Expect(strings.Join(messages, "\n")).To(ContainSubstring("b/pkg/service/s.go:4:2: undefined: undefinedThing"))
		Expect(strings.Join(messages, "\n")).NotTo(MatchRegexp(leadingSlashFile.String()))
	})
})
