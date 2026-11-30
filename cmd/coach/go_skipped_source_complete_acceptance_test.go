package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/projectmodel"
)

const goSyntaxErrorFile = "package broken\n\nfunc Broken( {\n"

// The G9 owner ruling on #1031 row 3 (#1065), Go side: project_coverage.complete is false when a first-party Go file
// under a declared root could not be parsed. A _test.go file and a file under a directory the Go tool does not read
// (dot, underscore, vendor, testdata) are not first-party sources here. Expectations come from #1065's criteria.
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

	When("only a _test.go file has a syntax error (row 4b)", func() {
		It("stays complete, and exits 0", func() {
			repo := goLayeredRepo()
			commitFile(repo, "pkg/handlers/broken_test.go", goSyntaxErrorFile)

			outcome := scan(repo)

			coverage := decodeCoachReport(outcome.stdout).ProjectCoverage
			Expect(coverage).NotTo(BeNil(), "stdout: %.400s", outcome.stdout)
			Expect(containsFileDiagnostic(coverage.Diagnostics, projectmodel.DiagFileSyntaxError, "pkg/handlers/broken_test.go")).To(BeTrue(), "the fixture must make coach read the file and see the error, or this row proves nothing: %+v", coverage.Diagnostics)
			Expect(coverage.Complete).To(BeTrue(), "a test_only file is not a first-party source here: %+v", coverage)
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

		It("stays complete for a _test.go file with a syntax error", func() {
			repo := goLayeredRepo()
			commitFile(repo, "pkg/handlers/broken_test.go", goSyntaxErrorFile)

			outcome := scan(repo, "--scope", "all")

			coverage := decodeCoachReport(outcome.stdout).ProjectCoverage
			Expect(coverage).NotTo(BeNil(), "stdout: %.400s", outcome.stdout)
			Expect(coverage.Complete).To(BeTrue(), "%+v", coverage)
			Expect(outcome.exitCode).To(Equal(0), "stderr: %s", outcome.stderr)
		})
	})

	DescribeTable("a Go file under a directory the Go tool does not read is not a first-party source, so its syntax error does not flip complete (exclusion list)",
		func(brokenPath string) {
			repo := goLayeredRepo()
			commitFile(repo, brokenPath, goSyntaxErrorFile)

			outcome := scan(repo)

			coverage := decodeCoachReport(outcome.stdout).ProjectCoverage
			Expect(coverage).NotTo(BeNil(), "stdout: %.400s", outcome.stdout)
			Expect(coverage.Complete).To(BeTrue(), "%s is not a first-party source: %+v", brokenPath, coverage)
			Expect(outcome.exitCode).To(Equal(0), "stderr: %s", outcome.stderr)
		},
		Entry("a dot directory", ".hidden/h.go"),
		Entry("an underscore directory", "_scratch/s.go"),
		Entry("vendor", "vendor/v/v.go"),
		Entry("testdata", "testdata/t.go"),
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
