package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/domain"
	"github.com/lousy-agents/coach/pkg/projectmodel"
)

const goSyntaxErrorFile = "package broken\n\nfunc Broken( {\n"

// The G9 owner ruling on #1031 row 3 (#1065), Go side: project_coverage.complete is false when a Go file in scope under a
// declared root could not be parsed. Completeness is relative to the scope: a _test.go file is out of scope under
// --scope production and in scope under --scope all. A file under a directory the Go analysis already leaves out (dot,
// vendor, testdata) is never read. Expectations come from #1065's criteria.
var _ = Describe("A Go project analysis sets complete false when it could not parse a first-party source (#1065)", func() {
	scan := func(repo string, extra ...string) (outcome scanOutcome) {
		args := append([]string{"--project-config", "project.json", "--format=json", "--fail-on-incomplete-coverage"}, extra...)
		stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, args...)
		outcome.stdout, outcome.stderr, outcome.exitCode = stdout, stderr, exitCode
		return outcome
	}

	When("every Go file parses (row 5)", func() {
		It("stays complete, and exits 0", func() {
			outcome := scan(goLayeredRepo())

			coverage := decodeCoachReport(outcome.stdout).ProjectCoverage
			Expect(coverage).NotTo(BeNil(), "stdout: %.400s", outcome.stdout)
			Expect(coverage.Complete).To(BeTrue(), "%+v", coverage)
			Expect(outcome.exitCode).To(Equal(0), "stderr: %s", outcome.stderr)
		})
	})

	When("a production Go file has a syntax error (row 4)", func() {
		It("names the file, sets complete false, and exits 3", func() {
			repo := goLayeredRepo()
			commitFile(repo, "pkg/handlers/broken.go", goSyntaxErrorFile)

			outcome := scan(repo)

			coverage := decodeCoachReport(outcome.stdout).ProjectCoverage
			Expect(coverage).NotTo(BeNil(), "stdout: %.400s", outcome.stdout)
			Expect(containsFileDiagnostic(coverage.Diagnostics, projectmodel.DiagFileSyntaxError, "pkg/handlers/broken.go")).To(BeTrue(), "the fixture must make coach read the file and see the error: %+v", coverage.Diagnostics)
			Expect(coverage.Complete).To(BeFalse(), "a first-party Go file was not parsed: %+v", coverage)
			Expect(outcome.exitCode).To(Equal(3), "stderr: %s", outcome.stderr)
		})
	})

	When("only a _test.go file has a syntax error, under --scope production (row 4b)", func() {
		It("stays complete, and exits 0", func() {
			repo := goLayeredRepo()
			commitFile(repo, "pkg/handlers/broken_test.go", goSyntaxErrorFile)

			outcome := scan(repo)

			coverage := decodeCoachReport(outcome.stdout).ProjectCoverage
			Expect(coverage).NotTo(BeNil(), "stdout: %.400s", outcome.stdout)
			Expect(containsFileDiagnostic(coverage.Diagnostics, projectmodel.DiagFileSyntaxError, "pkg/handlers/broken_test.go")).To(BeTrue(), "the fixture must make coach read the file and see the error, or this row proves nothing: %+v", coverage.Diagnostics)
			Expect(coverage.Complete).To(BeTrue(), "a test file is out of scope under production: %+v", coverage)
			Expect(outcome.exitCode).To(Equal(0), "stderr: %s", outcome.stderr)
		})
	})

	When("the same fixtures are scanned under --scope all (row 7)", func() {
		It("sets complete false for a production file with a syntax error", func() {
			repo := goLayeredRepo()
			commitFile(repo, "pkg/handlers/broken.go", goSyntaxErrorFile)

			outcome := scan(repo, "--scope", "all")

			coverage := decodeCoachReport(outcome.stdout).ProjectCoverage
			Expect(coverage).NotTo(BeNil(), "stdout: %.400s", outcome.stdout)
			Expect(coverage.Complete).To(BeFalse(), "%+v", coverage)
			Expect(outcome.exitCode).To(Equal(3), "stderr: %s", outcome.stderr)
		})

		It("sets complete false for a _test.go file with a syntax error, because tests are in scope", func() {
			repo := goLayeredRepo()
			commitFile(repo, "pkg/handlers/broken_test.go", goSyntaxErrorFile)

			outcome := scan(repo, "--scope", "all")

			coverage := decodeCoachReport(outcome.stdout).ProjectCoverage
			Expect(coverage).NotTo(BeNil(), "stdout: %.400s", outcome.stdout)
			Expect(containsFileDiagnostic(coverage.Diagnostics, projectmodel.DiagFileSyntaxError, "pkg/handlers/broken_test.go")).To(BeTrue(), "%+v", coverage.Diagnostics)
			Expect(coverage.Complete).To(BeFalse(), "%+v", coverage)
			Expect(outcome.exitCode).To(Equal(3), "stderr: %s", outcome.stderr)
		})
	})

	When("the policy root's own directory starts with an underscore (Key A F2)", func() {
		It("still judges the files in it: a syntax error under the root makes complete false in either scope", func() {
			repo := newTempGitRepo()
			commitFile(repo, "_lib/go.mod", goModuleFile)
			commitFile(repo, "_lib/ok.go", "package lib\n\nfunc Ok() int { return 1 }\n")
			commitFile(repo, "_lib/bad.go", goSyntaxErrorFile)
			commitFile(repo, "project.json", `{"schema_version":"1","roots":["_lib"]}`+"\n")

			for _, scope := range []string{"production", "all"} {
				outcome := scan(repo, "--scope", scope)

				coverage := decodeCoachReport(outcome.stdout).ProjectCoverage
				Expect(coverage).NotTo(BeNil(), "stdout: %.400s", outcome.stdout)
				Expect(containsFileDiagnostic(coverage.Diagnostics, projectmodel.DiagFileSyntaxError, "_lib/bad.go")).To(BeTrue(), "the fixture must make coach read the file: %+v", coverage.Diagnostics)
				Expect(coverage.Complete).To(BeFalse(), "scope %s: the root is first-party by declaration: %+v", scope, coverage)
				Expect(outcome.exitCode).To(Equal(3), "scope %s, stderr: %s", scope, outcome.stderr)
			}
		})

		It("still hides an underscore directory below that root", func() {
			repo := newTempGitRepo()
			commitFile(repo, "_lib/go.mod", goModuleFile)
			commitFile(repo, "_lib/ok.go", "package lib\n\nfunc Ok() int { return 1 }\n")
			commitFile(repo, "_lib/_gen/bad.go", goSyntaxErrorFile)
			commitFile(repo, "project.json", `{"schema_version":"1","roots":["_lib"]}`+"\n")

			outcome := scan(repo)

			coverage := decodeCoachReport(outcome.stdout).ProjectCoverage
			Expect(coverage).NotTo(BeNil(), "stdout: %.400s", outcome.stdout)
			Expect(coverage.Complete).To(BeTrue(), "%+v", coverage)
			Expect(outcome.exitCode).To(Equal(0), "stderr: %s", outcome.stderr)
		})
	})

	When("a Go file cannot be read as Go source for a reason other than a syntax error (Key A N1)", func() {
		It("makes complete false, because a first-party source was skipped", func() {
			repo := goLayeredRepo()
			commitFile(repo, "pkg/handlers/empty.go", "")

			outcome := scan(repo)

			coverage := decodeCoachReport(outcome.stdout).ProjectCoverage
			Expect(coverage).NotTo(BeNil(), "stdout: %.400s", outcome.stdout)
			Expect(containsFileDiagnostic(coverage.Diagnostics, projectmodel.DiagFileUnavailable, "pkg/handlers/empty.go")).To(BeTrue(), "%+v", coverage.Diagnostics)
			Expect(coverage.Complete).To(BeFalse(), "%+v", coverage)
			Expect(outcome.exitCode).To(Equal(3), "stderr: %s", outcome.stderr)
		})
	})

	When("the scan is a diff whose base holds a _test.go file with a syntax error, and the head adds a clean file (--base, Key A F1)", func() {
		diff := func(scope string) (head, base *domain.Coverage, exitCode int) {
			repo := goLayeredRepo()
			commitFile(repo, "pkg/handlers/broken_test.go", goSyntaxErrorFile)
			baseSHA := runGitInRepo(repo, "rev-parse", "HEAD")
			commitFile(repo, "pkg/handlers/clean.go", "package handlers\n\nfunc Clean() int { return 1 }\n")

			stdout, _, exit := runCoachCodesignalRaw(repo, baseSHA, "--project-config", "project.json", "--format=json", "--fail-on-incomplete-coverage", "--scope", scope)

			report := decodeCoachReport(stdout)
			Expect(report.ProjectCoverage).NotTo(BeNil(), "stdout: %.400s", stdout)
			return report.ProjectCoverage, report.BaseProjectCoverage, exit
		}

		It("reads both sides as complete under --scope production, so the scan exits 0", func() {
			head, base, exitCode := diff("production")

			Expect(head.Complete).To(BeTrue(), "%+v", head)
			Expect(base).To(BeNil(), "the base side reads a test file as out of scope, so it is complete and carries no base coverage")
			Expect(exitCode).To(Equal(0))
		})

		It("reads both sides as incomplete under --scope all, so the scan exits 3", func() {
			head, base, exitCode := diff("all")

			Expect(head.Complete).To(BeFalse(), "%+v", head)
			Expect(base).NotTo(BeNil(), "the base side is read under the same scope as the head")
			Expect(base.Complete).To(BeFalse(), "%+v", base)
			Expect(containsFileDiagnostic(base.Diagnostics, projectmodel.DiagFileSyntaxError, "pkg/handlers/broken_test.go")).To(BeTrue(), "%+v", base.Diagnostics)
			Expect(exitCode).To(Equal(3))
		})
	})

	DescribeTable("a Go file under a directory the Go toolchain does not build never flips complete, in either scope (AC6)",
		func(scope, brokenPath string) {
			repo := goLayeredRepo()
			commitFile(repo, brokenPath, goSyntaxErrorFile)

			outcome := scan(repo, "--scope", scope)

			coverage := decodeCoachReport(outcome.stdout).ProjectCoverage
			Expect(coverage).NotTo(BeNil(), "stdout: %.400s", outcome.stdout)
			Expect(coverage.Complete).To(BeTrue(), "%s is not a first-party source: %+v", brokenPath, coverage)
			Expect(outcome.exitCode).To(Equal(0), "stderr: %s", outcome.stderr)
		},
		Entry("a dot directory, production", "production", ".hidden/h.go"),
		Entry("vendor, production", "production", "vendor/v/v.go"),
		Entry("testdata, production", "production", "testdata/t.go"),
		Entry("an underscore directory, production", "production", "_tools/x.go"),
		Entry("node_modules, production", "production", "node_modules/x/x.go"),
		Entry("a dot directory, all", "all", ".hidden/h.go"),
		Entry("an underscore directory, all", "all", "_tools/x.go"),
		Entry("a _test.go file under an underscore directory, production", "production", "_tools/x_test.go"),
		Entry("a _test.go file under an underscore directory, all", "all", "_tools/x_test.go"),
		Entry("node_modules, all", "all", "node_modules/x/x.go"),
		Entry("vendor, all", "all", "vendor/v/v.go"),
		Entry("testdata, all", "all", "testdata/t.go"),
	)
})

type scanOutcome struct {
	stdout, stderr []byte
	exitCode       int
}

func containsFileDiagnostic(diagnostics []projectmodel.Diagnostic, code, path string) bool {
	for _, diagnostic := range diagnostics {
		if diagnostic.Code == code && diagnostic.Path == path {
			return true
		}
	}
	return false
}
