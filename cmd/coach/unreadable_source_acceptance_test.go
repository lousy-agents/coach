package main

import (
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
	"github.com/lousy-agents/coach/pkg/domain"
)

// removeReadAccess takes the file's read permission away, and skips the row when the file can still be read, as it can
// by root: `mise run acceptance-ci-env` runs the suite as a non-root user, where the row runs.
func removeReadAccess(path string) {
	GinkgoHelper()
	Expect(os.Chmod(path, 0o000)).To(Succeed())
	DeferCleanup(func() { _ = os.Chmod(path, 0o644) })
	if _, err := os.ReadFile(path); err == nil {
		Skip("the file is still readable after chmod 000 (running as root, or with CAP_DAC_OVERRIDE), so the row cannot make it unreadable")
	}
}

func diagnosticNamingFile(diagnostics []codesignal.Diagnostic, file string) (codesignal.Diagnostic, bool) {
	for _, diagnostic := range diagnostics {
		if diagnostic.Path == file {
			return diagnostic, true
		}
	}
	return codesignal.Diagnostic{}, false
}

func coverageDiagnosticNamingFile(coverage *domain.Coverage, file string) bool {
	for _, diagnostic := range coverage.Diagnostics {
		if diagnostic.Path == file {
			return true
		}
	}
	return false
}

// A source file under a declared root that cannot be read is named, with its cause, and the scan is incomplete, so
// --fail-on-incomplete-coverage exits 3. The working tree is where read access can be removed; a scan of a committed
// tree reads git's objects and is not affected by a file's mode. The expectations come from #1032's criteria and
// docs/cli-codesignal.md, not from Coach's output.
var _ = Describe("A source file under a root that cannot be read makes project coverage incomplete (#1032)", func() {
	When("a Go file has its read permission removed", func() {
		It("names the file and the cause, reports coverage incomplete, and exits 3 under --fail-on-incomplete-coverage", func() {
			repo := scanRepoWith(nil)
			removeReadAccess(filepath.Join(repo, "pkg", "handlers", "handlers.go"))

			stdout, stderr, exitCode := runCoachBinary(commandPath, repo, nil,
				"codesignal", "--baseline", "--worktree", "--project-config", "project.json", "--no-interactive", "--format=json", "--fail-on-incomplete-coverage")

			report := decodeCoachReport(stdout)
			Expect(report.ProjectCoverage).NotTo(BeNil(), "stdout: %.400s", stdout)
			diagnostic, named := diagnosticNamingFile(report.Diagnostics, "pkg/handlers/handlers.go")
			Expect(named).To(BeTrue(), "a diagnostic names the file: %+v", report.Diagnostics)
			Expect(diagnostic.Message).To(ContainSubstring("permission denied"), "and the cause")
			Expect(report.ProjectCoverage.Complete).To(BeFalse(), "%+v", report.ProjectCoverage)
			Expect(exitCode).To(Equal(3), "stderr: %s", stderr)
		})
	})

	When("a TypeScript file has its read permission removed", func() {
		It("names the file and the cause, reports coverage incomplete, and exits 3 under --fail-on-incomplete-coverage", func() {
			skipWithoutRealTypeScriptCompiler()
			repo := tsRepoWithPolicy(`{"schema_version":"1","roots":["."]}`+"\n", map[string]string{
				"tsconfig.json": tsProjectTSConfigJSON,
				"src/a.ts":      "import { B } from \"./b\";\nexport const A = B;\n",
				"src/b.ts":      "export const B = 1;\n",
			})
			removeReadAccess(filepath.Join(repo, "src", "b.ts"))

			stdout, stderr, exitCode := runCoachBinary(commandPath, repo, nil,
				"codesignal", "--baseline", "--worktree", "--project-language", "typescript", "--no-interactive", "--format=json", "--fail-on-incomplete-coverage")

			report := decodeCoachReport(stdout)
			Expect(report.ProjectCoverage).NotTo(BeNil(), "stdout: %.400s", stdout)
			diagnostic, named := diagnosticNamingFile(report.Diagnostics, "src/b.ts")
			Expect(named).To(BeTrue(), "a diagnostic names the file: %+v", report.Diagnostics)
			Expect(diagnostic.Message).To(ContainSubstring("permission denied"), "and the cause")
			Expect(report.ProjectCoverage.Complete).To(BeFalse(), "%+v", report.ProjectCoverage)
			Expect(exitCode).To(Equal(3), "stderr: %s", stderr)
		})
	})

	When("the object of a committed Go file is missing from the repository", func() {
		It("names the file and the cause, reports coverage incomplete, and exits 3 under --fail-on-incomplete-coverage", func() {
			skipUnlessGitCanRefuseLazyFetch()
			repo := scanRepoWith(nil)
			corruptCommittedBlob(repo, "pkg/handlers/handlers.go")

			stdout, stderr, exitCode := runCoachBinary(commandPath, repo, nil,
				"codesignal", "--baseline", "--project-config", "project.json", "--no-interactive", "--format=json", "--fail-on-incomplete-coverage")

			report := decodeCoachReport(stdout)
			Expect(report.ProjectCoverage).NotTo(BeNil(), "stdout: %.400s stderr: %s", stdout, stderr)
			Expect(coverageDiagnosticNamingFile(report.ProjectCoverage, "pkg/handlers/handlers.go")).To(BeTrue(), "a coverage diagnostic names the file: %+v", report.ProjectCoverage.Diagnostics)
			Expect(report.ProjectCoverage.Complete).To(BeFalse(), "%+v", report.ProjectCoverage)
			Expect(exitCode).To(Equal(3), "stderr: %s", stderr)
		})
	})

	When("the object of a committed TypeScript file is missing from the repository", func() {
		It("names the file and the cause, reports coverage incomplete, and exits 3 under --fail-on-incomplete-coverage", func() {
			skipWithoutRealTypeScriptCompiler()
			skipUnlessGitCanRefuseLazyFetch()
			repo := tsRepoWithPolicy(`{"schema_version":"1","roots":["."]}`+"\n", map[string]string{
				"tsconfig.json": tsProjectTSConfigJSON,
				"src/a.ts":      "import { B } from \"./b\";\nexport const A = B;\n",
				"src/b.ts":      "export const B = 1;\n",
			})
			corruptCommittedBlob(repo, "src/b.ts")

			stdout, stderr, exitCode := runCoachBinary(commandPath, repo, nil,
				"codesignal", "--baseline", "--project-language", "typescript", "--no-interactive", "--format=json", "--fail-on-incomplete-coverage")

			report := decodeCoachReport(stdout)
			Expect(report.ProjectCoverage).NotTo(BeNil(), "stdout: %.400s stderr: %s", stdout, stderr)
			Expect(coverageDiagnosticNamingFile(report.ProjectCoverage, "src/b.ts")).To(BeTrue(), "a coverage diagnostic names the file: %+v", report.ProjectCoverage.Diagnostics)
			Expect(report.ProjectCoverage.Complete).To(BeFalse(), "%+v", report.ProjectCoverage)
			Expect(exitCode).To(Equal(3), "stderr: %s", stderr)
		})
	})

	When("every file can be read", func() {
		It("names no file, reports coverage complete, and exits 0 (control)", func() {
			repo := scanRepoWith(nil)

			stdout, stderr, exitCode := runCoachBinary(commandPath, repo, nil,
				"codesignal", "--baseline", "--worktree", "--project-config", "project.json", "--no-interactive", "--format=json", "--fail-on-incomplete-coverage")

			report := decodeCoachReport(stdout)
			Expect(report.ProjectCoverage).NotTo(BeNil(), "stdout: %.400s", stdout)
			Expect(coverageDiagnosticNamingFile(report.ProjectCoverage, "pkg/handlers/handlers.go")).To(BeFalse())
			Expect(report.ProjectCoverage.Complete).To(BeTrue(), "%+v", report.ProjectCoverage)
			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		})
	})
})
