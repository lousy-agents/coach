package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/projectmodel"
)

// A TypeScript first-party source under a declared root that does not parse is not analysed, so the project coverage
// must say so. This is the G9 rule (#1065) on the TypeScript side; the Go side is go_skipped_source_complete_acceptance_test.go
// (#1069). The malformed fixture is a real parse error (a JSX element that is never closed), not an HTML entity.
var _ = Describe("A TypeScript project analysis sets complete false when a first-party .tsx source does not parse", Label("ts-project-backend"), func() {
	const malformedPageTSX = "export default function Page() {\n  return (\n    <main>\n      <h1>Hello</h1>\n  );\n}\n"
	const parsingPageTSX = "export default function Page() {\n  return (\n    <main>\n      <h1>Hello</h1>\n    </main>\n  );\n}\n"
	const layoutTSX = "export default function Layout() {\n  return null;\n}\n"
	const scaffoldTSConfig = `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10","jsx":"preserve"}}` + "\n"
	const rootPolicy = `{"schema_version":"1","roots":["."]}` + "\n"

	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	scaffold := func(page string) string {
		return tsRepoWithPolicy(rootPolicy, map[string]string{
			"tsconfig.json":  scaffoldTSConfig,
			"app/layout.tsx": layoutTSX,
			"app/page.tsx":   page,
		})
	}

	scan := func(repo string, scope []string) scanOutcome {
		args := append([]string{"--project-language", "typescript", "--no-interactive", "--format=json", "--fail-on-incomplete-coverage"}, scope...)
		stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, args...)
		return scanOutcome{stdout: stdout, stderr: stderr, exitCode: exitCode}
	}

	DescribeTable("a first-party app/page.tsx that does not parse makes the project coverage incomplete, in either scope",
		func(scope []string) {
			outcome := scan(scaffold(malformedPageTSX), scope)

			coverage := decodeCoachReport(outcome.stdout).ProjectCoverage
			Expect(coverage).NotTo(BeNil(), "stdout: %.400s", outcome.stdout)
			Expect(containsFileDiagnostic(coverage.Diagnostics, projectmodel.DiagFileSyntaxError, "app/page.tsx")).To(BeTrue(), "a diagnostic names the file that did not parse: %+v", coverage.Diagnostics)
			Expect(coverage.Complete).To(BeFalse(), "a first-party source was not analysed: %+v", coverage)
			Expect(outcome.exitCode).To(Equal(3), "stderr: %s", outcome.stderr)
		},
		Entry("under the default scope", []string(nil)),
		Entry("under --scope all", []string{"--scope", "all"}),
	)

	It("stays complete and exits 0 when every first-party TypeScript source parses (control)", func() {
		outcome := scan(scaffold(parsingPageTSX), nil)

		coverage := decodeCoachReport(outcome.stdout).ProjectCoverage
		Expect(coverage).NotTo(BeNil(), "stdout: %.400s", outcome.stdout)
		Expect(coverage.Complete).To(BeTrue(), "%+v", coverage)
		Expect(outcome.exitCode).To(Equal(0), "stderr: %s", outcome.stderr)
	})
})
