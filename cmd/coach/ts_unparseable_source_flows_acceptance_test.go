package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/projectmodel"
)

// The TypeScript twin of go_skipped_source_complete_acceptance_test.go (#1065): whether a first-party source that does
// not parse makes the project coverage incomplete does not depend on the flow that reads the tree. The expectations
// are the Go side's, written from the G9 rule: every first-party source in scope under a declared root is judged, in a
// baseline, in a diff, and in a working-tree scan, on the head side and on the base side.
var _ = Describe("A TypeScript project judges every first-party source in scope that does not parse, in every flow (G9, #1065)", Label("ts-project-backend"), func() {
	const brokenTS = "export const broken = ;\n"
	const otherBrokenTS = "export const broken = (;\n"
	const cleanTS = "export const clean = 1;\n"
	const scaffoldTSConfig = `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10"}}` + "\n"
	const rootPolicy = `{"schema_version":"1","roots":["."]}` + "\n"
	const dotRootPolicy = `{"schema_version":"1","roots":[".app"]}` + "\n"

	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	flowArgs := []string{"--project-language", "typescript", "--no-interactive", "--format=json", "--fail-on-incomplete-coverage"}

	repoWith := func(policy string, files map[string]string) string {
		return tsRepoWithPolicy(policy, files)
	}

	diff := func(repo, baseSHA string, extra ...string) scanOutcome {
		stdout, stderr, exitCode := runCoachCodesignalRaw(repo, baseSHA, append(append([]string(nil), flowArgs...), extra...)...)
		return scanOutcome{stdout: stdout, stderr: stderr, exitCode: exitCode}
	}

	baseline := func(repo string, extra ...string) scanOutcome {
		stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, append(append([]string(nil), flowArgs...), extra...)...)
		return scanOutcome{stdout: stdout, stderr: stderr, exitCode: exitCode}
	}

	When("a source that does not parse is not touched by the change (--base)", func() {
		It("is judged on the head side all the same, so the scan reads incomplete and exits 3, as --baseline does", func() {
			repo := repoWith(rootPolicy, map[string]string{"tsconfig.json": scaffoldTSConfig, "src/ok.ts": cleanTS, "src/bad.ts": brokenTS})
			baseSHA := runGitInRepo(repo, "rev-parse", "HEAD")
			commitFile(repo, "src/added.ts", cleanTS)

			outcome := diff(repo, baseSHA)

			report := decodeCoachReport(outcome.stdout)
			Expect(report.ProjectCoverage).NotTo(BeNil(), "stdout: %.400s", outcome.stdout)
			Expect(containsFileDiagnostic(report.ProjectCoverage.Diagnostics, projectmodel.DiagFileSyntaxError, "src/bad.ts")).To(BeTrue(), "the head tree holds a first-party source that does not parse: %+v", report.ProjectCoverage.Diagnostics)
			Expect(report.ProjectCoverage.Complete).To(BeFalse(), "%+v", report.ProjectCoverage)
			Expect(outcome.exitCode).To(Equal(3), "stderr: %s", outcome.stderr)
		})
	})

	When("a source that does not parse is not touched by the working-tree change (--worktree)", func() {
		It("is judged all the same, so the scan reads incomplete and exits 3", func() {
			repo := repoWith(rootPolicy, map[string]string{"tsconfig.json": scaffoldTSConfig, "src/ok.ts": cleanTS, "src/bad.ts": brokenTS})
			writeWorktreeFile(repo, "src/added.ts", cleanTS)

			stdout, stderr, exitCode := runCoachBinary(commandPath, repo, nil, append([]string{"codesignal", "--worktree"}, flowArgs...)...)
			outcome := scanOutcome{stdout: stdout, stderr: stderr, exitCode: exitCode}

			report := decodeCoachReport(outcome.stdout)
			Expect(report.ProjectCoverage).NotTo(BeNil(), "stdout: %.400s", outcome.stdout)
			Expect(containsFileDiagnostic(report.ProjectCoverage.Diagnostics, projectmodel.DiagFileSyntaxError, "src/bad.ts")).To(BeTrue(), "%+v", report.ProjectCoverage.Diagnostics)
			Expect(report.ProjectCoverage.Complete).To(BeFalse(), "%+v", report.ProjectCoverage)
			Expect(outcome.exitCode).To(Equal(3), "stderr: %s", outcome.stderr)
		})
	})

	When("a source that does not parse is edited by the change and still does not parse (--base)", func() {
		It("is judged on the head side, so the scan exits 3", func() {
			repo := repoWith(rootPolicy, map[string]string{"tsconfig.json": scaffoldTSConfig, "src/bad.ts": brokenTS})
			baseSHA := runGitInRepo(repo, "rev-parse", "HEAD")
			commitFile(repo, "src/bad.ts", otherBrokenTS)

			outcome := diff(repo, baseSHA)

			report := decodeCoachReport(outcome.stdout)
			Expect(report.ProjectCoverage).NotTo(BeNil(), "stdout: %.400s", outcome.stdout)
			Expect(containsFileDiagnostic(report.ProjectCoverage.Diagnostics, projectmodel.DiagFileSyntaxError, "src/bad.ts")).To(BeTrue(), "%+v", report.ProjectCoverage.Diagnostics)
			Expect(report.ProjectCoverage.Complete).To(BeFalse(), "%+v", report.ProjectCoverage)
			Expect(outcome.exitCode).To(Equal(3), "stderr: %s", outcome.stderr)
		})
	})

	When("a source does not parse at the base and the change fixes it (--base), as the Go side's twin does", func() {
		It("reads the head side as complete and the base side as incomplete, and the exit status follows the head (#1092)", func() {
			repo := repoWith(rootPolicy, map[string]string{"tsconfig.json": scaffoldTSConfig, "src/ok.ts": cleanTS, "src/bad.ts": brokenTS})
			baseSHA := runGitInRepo(repo, "rev-parse", "HEAD")
			commitFile(repo, "src/bad.ts", cleanTS)

			outcome := diff(repo, baseSHA)

			report := decodeCoachReport(outcome.stdout)
			Expect(report.ProjectCoverage).NotTo(BeNil(), "stdout: %.400s", outcome.stdout)
			Expect(report.ProjectCoverage.Complete).To(BeTrue(), "a base-side parse failure never makes the head incomplete: %+v", report.ProjectCoverage)
			Expect(report.BaseProjectCoverage).NotTo(BeNil(), "the base side is judged: %.400s", outcome.stdout)
			Expect(report.BaseProjectCoverage.Complete).To(BeFalse(), "%+v", report.BaseProjectCoverage)
			Expect(containsFileDiagnostic(report.BaseProjectCoverage.Diagnostics, projectmodel.DiagFileSyntaxError, "src/bad.ts")).To(BeTrue(), "%+v", report.BaseProjectCoverage.Diagnostics)
			Expect(outcome.exitCode).To(Equal(0), "an incomplete base is reported and does not change the exit status; stderr: %s", outcome.stderr)
		})
	})

	When("the policy's root is a dot-named directory (--baseline)", func() {
		It("judges the sources under it, because a root's own directory is not hidden", func() {
			repo := repoWith(dotRootPolicy, map[string]string{".app/tsconfig.json": scaffoldTSConfig, ".app/ok.ts": cleanTS, ".app/bad.ts": brokenTS})

			outcome := baseline(repo)

			report := decodeCoachReport(outcome.stdout)
			Expect(report.ProjectCoverage).NotTo(BeNil(), "stdout: %.400s", outcome.stdout)
			Expect(containsFileDiagnostic(report.ProjectCoverage.Diagnostics, projectmodel.DiagFileSyntaxError, ".app/bad.ts")).To(BeTrue(), "%+v", report.ProjectCoverage.Diagnostics)
			Expect(report.ProjectCoverage.Complete).To(BeFalse(), "%+v", report.ProjectCoverage)
			Expect(outcome.exitCode).To(Equal(3), "stderr: %s", outcome.stderr)
		})

		It("leaves out a source under a dot directory below the root", func() {
			repo := repoWith(dotRootPolicy, map[string]string{".app/tsconfig.json": scaffoldTSConfig, ".app/ok.ts": cleanTS, ".app/.cache/h.ts": brokenTS})

			outcome := baseline(repo)

			report := decodeCoachReport(outcome.stdout)
			Expect(report.ProjectCoverage).NotTo(BeNil(), "stdout: %.400s", outcome.stdout)
			Expect(containsFileDiagnostic(report.ProjectCoverage.Diagnostics, projectmodel.DiagFileSyntaxError, ".app/.cache/h.ts")).To(BeFalse(), "%+v", report.ProjectCoverage.Diagnostics)
			Expect(report.ProjectCoverage.Complete).To(BeTrue(), "%+v", report.ProjectCoverage)
			Expect(outcome.exitCode).To(Equal(0), "stderr: %s", outcome.stderr)
		})
	})

	When("a first-party source is empty, whitespace or only a comment", func() {
		files := map[string]string{"tsconfig.json": scaffoldTSConfig, "src/ok.ts": cleanTS, "src/empty.ts": "", "src/blank.ts": " \n\t\n", "src/comment.ts": "// nothing to analyse here\n"}

		It("is a valid module with nothing to analyse, so the project stays complete (--baseline)", func() {
			outcome := baseline(repoWith(rootPolicy, files))

			report := decodeCoachReport(outcome.stdout)
			Expect(report.ProjectCoverage).NotTo(BeNil(), "stdout: %.400s", outcome.stdout)
			Expect(report.ProjectCoverage.Diagnostics).To(BeEmpty(), "%+v", report.ProjectCoverage.Diagnostics)
			Expect(report.ProjectCoverage.Complete).To(BeTrue(), "%+v", report.ProjectCoverage)
			Expect(outcome.exitCode).To(Equal(0), "stderr: %s", outcome.stderr)
		})

		It("is a valid module with nothing to analyse, so a diff stays complete too (--base)", func() {
			repo := repoWith(rootPolicy, files)
			baseSHA := runGitInRepo(repo, "rev-parse", "HEAD")
			commitFile(repo, "src/added.ts", cleanTS)

			outcome := diff(repo, baseSHA)

			report := decodeCoachReport(outcome.stdout)
			Expect(report.ProjectCoverage).NotTo(BeNil(), "stdout: %.400s", outcome.stdout)
			Expect(report.ProjectCoverage.Diagnostics).To(BeEmpty(), "%+v", report.ProjectCoverage.Diagnostics)
			Expect(report.ProjectCoverage.Complete).To(BeTrue(), "%+v", report.ProjectCoverage)
			Expect(report.BaseProjectCoverage).To(BeNil(), "the base side holds the same sources: %+v", report.BaseProjectCoverage)
			Expect(outcome.exitCode).To(Equal(0), "stderr: %s", outcome.stderr)
		})
	})

	When("a declaration file does not parse (--baseline)", func() {
		It("is not named, because it declares types and holds nothing for a rule to read", func() {
			repo := repoWith(rootPolicy, map[string]string{"tsconfig.json": scaffoldTSConfig, "src/ok.ts": cleanTS, "types/x.d.ts": "declare const x: ;\n"})

			outcome := baseline(repo)

			report := decodeCoachReport(outcome.stdout)
			Expect(report.ProjectCoverage).NotTo(BeNil(), "stdout: %.400s", outcome.stdout)
			Expect(containsFileDiagnostic(report.ProjectCoverage.Diagnostics, projectmodel.DiagFileSyntaxError, "types/x.d.ts")).To(BeFalse(), "%+v", report.ProjectCoverage.Diagnostics)
			Expect(report.ProjectCoverage.Complete).To(BeTrue(), "%+v", report.ProjectCoverage)
			Expect(outcome.exitCode).To(Equal(0), "stderr: %s", outcome.stderr)
		})
	})
})
