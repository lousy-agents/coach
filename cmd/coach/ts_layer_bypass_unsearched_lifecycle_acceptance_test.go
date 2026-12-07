package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

// An unentered route handler makes the bypass search incomplete (exit 3, provenance, causes, first screen), and says nothing
// about the layer-violation evaluation, which completed: a forbidden import added beside such a handler is still introduced
// (#1136, Key B). Only a model or a bypass search that was cut short makes lifecycle unknown.
var _ = Describe("An unentered route handler does not degrade the lifecycle of a finding from a phase that completed", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	It("keeps a forbidden import added beside a handler the search cannot enter introduced, in a --base diff", func() {
		repo := boundedBypassRepo(map[string]string{"pkg/handlers/users.ts": tsUnenteredHandlerFile})
		base := runGitInRepo(repo, "rev-parse", "HEAD")
		commitFile(repo, "pkg/handlers/bad.ts", tsRealHandlersImportingDB)

		stdout, stderr, exitCode := runCoachCodesignalRaw(repo, base, "--project-config", "project.json", "--project-language", "typescript", "--fail-on-incomplete-coverage", "--format=json")

		report := decodeCoachReport(stdout)
		Expect(exitCode).To(Equal(0), "changed by the strict exclusion (unread route handlers do not fail the strict flag in this release): the search left a handler unentered: stderr: %s", stderr)
		violations := projectLayerViolations(report)
		Expect(violations).To(HaveLen(1), "%+v", report.ProjectChanges)
		Expect(violations[0].Lifecycle).To(Equal(codesignal.Lifecycle("introduced")), "the layer-violation evaluation completed")
		Expect(report.ProjectSummary.IntroducedChanges).To(Equal(1), "%+v", report.ProjectSummary)
		Expect(report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("incomplete"))
		Expect(report.ProjectCoverage.Complete).To(BeFalse())
	})

	It("keeps it baseline in a --baseline scan, and does not say layer_violation was not evaluated", func() {
		repo := boundedBypassRepo(map[string]string{
			"pkg/handlers/users.ts":  tsUnenteredHandlerFile,
			"pkg/handlers/bad.ts":    tsRealHandlersImportingDB,
			"pkg/handlers/health.ts": tsEnteredHealthRouteFile,
		})

		jsonOut, _, _ := runCoachCodesignalBaselineRaw(repo, "--project-config", "project.json", "--project-language", "typescript", "--format=json")
		text, _, _ := runCoachCodesignalBaselineRaw(repo, "--project-config", "project.json", "--project-language", "typescript", "--format=text")

		violations := projectLayerViolations(decodeCoachReport(jsonOut))
		Expect(violations).To(HaveLen(1))
		Expect(violations[0].Lifecycle).To(Equal(codesignal.Lifecycle("baseline")))
		screen := firstScreenOf(string(text))
		Expect(screen).To(ContainSubstring("partly evaluated: architecture.layer_bypass"), "the search ran on the handlers it entered: %s", screen)
		Expect(screen).NotTo(ContainSubstring("architecture.layer_violation"), "the layer-violation evaluation completed: %s", screen)
	})

	It("a required layer that matches no file degrades layer_violation and layer_bypass", func() {
		repo := boundedBypassRepo(map[string]string{"pkg/handlers/users.ts": tsUnenteredHandlerFile})
		commitFile(repo, "project.json", tsLayerBypassAmbiguousConfigJSON)
		base := runGitInRepo(repo, "rev-parse", "HEAD")
		commitFile(repo, "pkg/handlers/bad.ts", tsRealHandlersImportingDB)

		stdout, _, _ := runCoachCodesignalRaw(repo, base, "--project-config", "project.json", "--project-language", "typescript", "--format=json")

		violations := projectLayerViolations(decodeCoachReport(stdout))
		Expect(violations).To(HaveLen(1))
		Expect(violations[0].Lifecycle).To(Equal(codesignal.Lifecycle("unknown")), "a required layer that matches no file is a model cause, so it degrades every rule")
	})

	It("keeps a layer violation resolved, when the base had the forbidden import and the head removes it beside a handler the search cannot enter", func() {
		repo := boundedBypassRepo(map[string]string{
			"pkg/handlers/users.ts":  tsUnenteredHandlerFile,
			"pkg/handlers/bad.ts":    tsRealHandlersImportingDB,
			"pkg/handlers/health.ts": tsEnteredHealthRouteFile,
		})
		base := runGitInRepo(repo, "rev-parse", "HEAD")
		commitFile(repo, "pkg/handlers/bad.ts", tsRealHandlersWithoutImport)

		stdout, stderr, exitCode := runCoachCodesignalRaw(repo, base, "--project-config", "project.json", "--project-language", "typescript", "--fail-on-incomplete-coverage", "--format=json")

		report := decodeCoachReport(stdout)
		Expect(exitCode).To(Equal(0), "changed by the strict exclusion (unread route handlers do not fail the strict flag in this release): stderr: %s", stderr)
		Expect(report.ProjectSummary.ResolvedChanges).To(Equal(1), "%+v", report.ProjectSummary)
		Expect(report.ProjectSummary.UnknownChanges).To(Equal(0), "%+v", report.ProjectSummary)
	})

	It("reads a bypass finding as unknown when the search left a handler unentered, because the missing witness could be in it", func() {
		repo := boundedBypassRepo(map[string]string{"pkg/handlers/users.ts": tsUnenteredHandlerFile})
		base := runGitInRepo(repo, "rev-parse", "HEAD")
		commitFile(repo, "pkg/handlers/bypass.ts", tsHandlersBypassFile)

		stdout, _, _ := runCoachCodesignalRaw(repo, base, "--project-config", "project.json", "--project-language", "typescript", "--format=json")

		var bypass []codesignal.ProjectChange
		for _, change := range decodeCoachReport(stdout).ProjectChanges {
			if change.RuleID == "architecture.layer_bypass" {
				bypass = append(bypass, change)
			}
		}
		Expect(bypass).To(HaveLen(1))
		Expect(bypass[0].Lifecycle).To(Equal(codesignal.Lifecycle("unknown")), "the bypass phase is the one that is incomplete")
	})

	It("still degrades a layer violation to unknown when a source the tsconfig does not list could hide an import", func() {
		repo := boundedBypassRepo(map[string]string{"pkg/handlers/users.ts": tsBoundedHelperHandlerFile, "pkg/util/users.ts": tsBoundedHelperFile})
		commitFile(repo, "tsconfig.json", `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10"},"include":["pkg"]}`)
		commitFile(repo, "loose/extra.ts", "export const loose = 1;\n")
		base := runGitInRepo(repo, "rev-parse", "HEAD")
		commitFile(repo, "pkg/handlers/bad.ts", tsRealHandlersImportingDB)

		stdout, _, _ := runCoachCodesignalRaw(repo, base, "--project-config", "project.json", "--project-language", "typescript", "--format=json")

		report := decodeCoachReport(stdout)
		violations := projectLayerViolations(report)
		Expect(violations).To(HaveLen(1), "%+v", report.ProjectChanges)
		Expect(violations[0].Lifecycle).To(Equal(codesignal.Lifecycle("unknown")), "an unlisted source is a cause that can hide an import, so it degrades the layer rules as before")
	})

	It("reads a bypass finding as unknown, never resolved, when the named handler that made it is rewritten as a handler the search cannot enter making the same call", func() {
		repo := boundedBypassRepo(map[string]string{"pkg/handlers/users.ts": tsHandlersBypassFile})
		base := runGitInRepo(repo, "rev-parse", "HEAD")
		commitFile(repo, "pkg/handlers/users.ts", tsUnenteredHandlerFile)

		stdout, _, _ := runCoachCodesignalRaw(repo, base, "--project-config", "project.json", "--project-language", "typescript", "--format=json")

		report := decodeCoachReport(stdout)
		Expect(report.ProjectSummary.ResolvedChanges).To(Equal(0), "the call is still in the head; the search did not enter the handler that holds it: %+v", report.ProjectSummary)
		changes := bypassChanges(report)
		Expect(changes).NotTo(BeEmpty(), "%+v", report.ProjectChanges)
		for _, change := range changes {
			Expect(change.Lifecycle).To(Equal(codesignal.Lifecycle("unknown")), "%+v", change)
		}
	})

	It("reads it as unknown when the named bypass handler is deleted and an unrelated handler the search cannot enter is added in another file, with no copy detection to pair them", func() {
		repo := boundedBypassRepo(map[string]string{"pkg/handlers/old_bypass.ts": tsHandlersBypassFile})
		base := runGitInRepo(repo, "rev-parse", "HEAD")
		removeFile(repo, "pkg/handlers/old_bypass.ts")
		commitFile(repo, "pkg/handlers/orders.ts", "interface App {\n  post(path: string, handler: (req: unknown, res: unknown) => void): void;\n}\ndeclare const app: App;\ndeclare const orders: { create: (req: unknown, res: unknown) => void };\n\napp.post(\"/orders\", orders.create);\n")

		stdout, _, _ := runCoachCodesignalRaw(repo, base, "--project-config", "project.json", "--project-language", "typescript", "--format=json")

		report := decodeCoachReport(stdout)
		Expect(report.ProjectSummary.ResolvedChanges).To(Equal(0), "an unentered handler cannot show the finding was fixed: %+v", report.ProjectSummary)
	})

	It("still degrades a layer violation to unknown when the base's tsconfig.json cannot be read, a cause that can hide an import", func() {
		repo := boundedBypassRepo(map[string]string{"pkg/handlers/users.ts": tsBoundedHelperHandlerFile, "pkg/util/users.ts": tsBoundedHelperFile})
		commitFile(repo, "tsconfig.json", "{ this is not json\n")
		base := runGitInRepo(repo, "rev-parse", "HEAD")
		commitFile(repo, "tsconfig.json", tsProjectTSConfigJSON)
		commitFile(repo, "pkg/handlers/bad.ts", tsRealHandlersImportingDB)

		stdout, _, _ := runCoachCodesignalRaw(repo, base, "--project-config", "project.json", "--project-language", "typescript", "--format=json")

		report := decodeCoachReport(stdout)
		violations := projectLayerViolations(report)
		Expect(violations).To(HaveLen(1), "%+v", report.ProjectChanges)
		Expect(violations[0].Lifecycle).To(Equal(codesignal.Lifecycle("unknown")), "the base could not say what it imported")
	})

	It("reads a bypass finding as unknown, not introduced, when only the base's search left a handler unentered", func() {
		repo := boundedBypassRepo(map[string]string{"pkg/handlers/users.ts": tsUnenteredHandlerFile})
		base := runGitInRepo(repo, "rev-parse", "HEAD")
		commitFile(repo, "pkg/handlers/users.ts", tsHandlersBypassFile)

		stdout, _, _ := runCoachCodesignalRaw(repo, base, "--project-config", "project.json", "--project-language", "typescript", "--format=json")

		report := decodeCoachReport(stdout)
		Expect(report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("complete"), "the head enters every handler")
		changes := bypassChanges(report)
		Expect(changes).NotTo(BeEmpty(), "%+v", report.ProjectChanges)
		for _, change := range changes {
			Expect(change.Lifecycle).To(Equal(codesignal.Lifecycle("unknown")), "the base may have held this bypass in the handler it did not enter: %+v", change)
		}
	})

	It("points a bypass finding that is unknown only because its phase was incomplete to the per-change diagnostic that exists", func() {
		repo := boundedBypassRepo(map[string]string{"pkg/handlers/users.ts": tsUnenteredHandlerFile})
		base := runGitInRepo(repo, "rev-parse", "HEAD")
		commitFile(repo, "pkg/handlers/bypass.ts", tsHandlersBypassFile)

		stdout, _, _ := runCoachCodesignalRaw(repo, base, "--project-config", "project.json", "--project-language", "typescript", "--format=json")

		report := decodeCoachReport(stdout)
		changes := bypassChanges(report)
		Expect(changes).NotTo(BeEmpty())
		Expect(changes[0].Evidence).To(ContainSubstring("project_change_lifecycle_indeterminate"), "the report-level project_lifecycle_indeterminate diagnostic is not raised for this cause: %s", changes[0].Evidence)
		Expect(changes[0].Evidence).NotTo(ContainSubstring("see the project_lifecycle_indeterminate"))
	})
})
