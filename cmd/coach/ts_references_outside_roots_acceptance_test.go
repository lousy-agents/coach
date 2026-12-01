package main

import (
	"github.com/lousy-agents/coach/pkg/domain"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// A tsconfig reference that resolves inside the repository but outside the policy's roots is named and not followed, because the
// roots decide what a scan reads (the chief's ruling on #628). The scan is incomplete only when a source under a root is then
// unlisted, which is #1069's rule, never because of the reference itself. Expectations come from that ruling.
var _ = Describe("A tsconfig reference to a config outside the policy's roots is named and not followed (#628)", Label("ts-project-backend"), func() {
	const appRootPolicy = `{"schema_version":"1","roots":["packages/app"]}` + "\n"
	const compilerOptions = `"compilerOptions":{"module":"esnext","moduleResolution":"bundler","noEmit":true}`

	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	When("the app's own config lists its sources and references the library beside it (row A)", func() {
		It("names packages/lib/tsconfig.json, stays complete, exits 0, and counts only packages/app in files_seen", func() {
			repo := tsRepoWithPolicy(appRootPolicy, map[string]string{
				"packages/app/tsconfig.json": `{` + compilerOptions + `,"include":["src"],"references":[{"path":"../lib"}]}` + "\n",
				"packages/app/src/a.ts":      "export const a = 1;\n",
				"packages/lib/tsconfig.json": `{` + compilerOptions + `,"include":["src"]}` + "\n",
				"packages/lib/src/l.ts":      "export const l = 1;\n",
			})

			stdout, stderr, exitCode := tsBaselineWithFlag(repo)

			coverage := decodeCoachReport(stdout).ProjectCoverage
			Expect(coverage).NotTo(BeNil(), "stdout: %.400s", stdout)
			named := diagnosticsWithCode(coverage, "ts_reference_outside_roots")
			Expect(named).To(HaveLen(1), "%+v", coverage.Diagnostics)
			Expect(named[0].Message).To(ContainSubstring("packages/lib/tsconfig.json"))
			Expect(named[0].Path).To(Equal("packages/app/tsconfig.json"))
			Expect(coverage.Counts["files_seen"]).To(Equal(2), "the config and the source under packages/app, not packages/lib: %+v", coverage.Counts)
			Expect(coverage.Counts["tsconfig_count"]).To(Equal(1))
			Expect(coverage.Complete).To(BeTrue(), "%+v", coverage)
			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		})
	})

	When("the app's config is solution-style and its only reference lies outside the roots (row B)", func() {
		It("names the reference, reports the app's source unlisted, sets complete false, and exits 3", func() {
			repo := tsRepoWithPolicy(appRootPolicy, map[string]string{
				"packages/app/tsconfig.json":        `{"files":[],"references":[{"path":"../shared/tsconfig.app.json"}]}` + "\n",
				"packages/app/src/a.ts":             "export const a = 1;\n",
				"packages/shared/tsconfig.app.json": `{` + compilerOptions + `,"include":["../app/src"]}` + "\n",
			})

			stdout, stderr, exitCode := tsBaselineWithFlag(repo)

			coverage := decodeCoachReport(stdout).ProjectCoverage
			Expect(coverage).NotTo(BeNil(), "stdout: %.400s", stdout)
			named := diagnosticsWithCode(coverage, "ts_reference_outside_roots")
			Expect(named).To(HaveLen(1), "%+v", coverage.Diagnostics)
			Expect(named[0].Message).To(ContainSubstring("packages/shared/tsconfig.app.json"))
			Expect(diagnosticsWithCode(coverage, domain.DiagRootSourcesUnlisted)).To(HaveLen(1), "%+v", coverage.Diagnostics)
			Expect(coverage.Complete).To(BeFalse(), "%+v", coverage)
			Expect(exitCode).To(Equal(3), "stderr: %s", stderr)
		})
	})
})
