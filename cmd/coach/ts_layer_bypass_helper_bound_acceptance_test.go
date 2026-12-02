package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// tsBoundedHelperHandlerFile is a route handler that calls allUsers, which another file declares and which reaches the
// Prisma sink. The depth-1 walk does not follow that call, so the bypass search can see only the handler's own body.
const tsBoundedHelperHandlerFile = "import { allUsers } from \"../util/users\";\n\ninterface App {\n  get(path: string, handler: (req: unknown, res: unknown) => void): void;\n}\ndeclare const app: App;\n\nexport async function getUsers(req: unknown, res: unknown): Promise<void> {\n  const users = await allUsers();\n  console.log(users, req, res);\n}\napp.get(\"/users\", getUsers);\n"

const tsCleanHandlerFile = "interface App {\n  get(path: string, handler: (req: unknown, res: unknown) => void): void;\n}\ndeclare const app: App;\n\nexport function health(req: unknown, res: unknown): number {\n  return 1 + 1;\n}\napp.get(\"/health\", health);\n"

const tsBoundedHelperFile = "import { PrismaClient } from \"@prisma/client\";\n\nconst prisma = new PrismaClient();\n\nexport async function allUsers(): Promise<unknown[]> {\n  return prisma.user.findMany();\n}\n"

// boundedBypassRepo commits a TypeScript project whose required service layer is matched, with the Prisma sink vendored
// so the sidecar resolves @prisma/client, and then the given handler and helper files.
func boundedBypassRepo(files map[string]string) string {
	repo := newTempGitRepo()
	commitFile(repo, "package.json", tsRealCompilerPackageJSON(realTypescriptVersion()))
	commitFile(repo, "tsconfig.json", tsProjectTSConfigJSON)
	commitFile(repo, "pkg/db/d.ts", tsRealDbFile)
	commitFile(repo, "pkg/service/svc.ts", tsServiceNoopFile)
	commitFile(repo, "vendor/prisma-client/package.json", tsPrismaClientPackageJSON)
	commitFile(repo, "vendor/prisma-client/index.ts", tsPrismaClientIndexTS)
	for name, contents := range files {
		commitFile(repo, name, contents)
	}
	commitFile(repo, "project.json", tsLayerBypassRequiredConfigJSON)
	installRealTypescriptCompiler(repo, true)
	return repo
}

var _ = Describe("coach codesignal --project-language typescript with a required_layer: the bypass search follows direct calls from a handler only (#1136)", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	When("a route handler calls the sink directly, with no call the depth-1 walk leaves unfollowed", func() {
		var stdout, text []byte
		var exitCode int

		BeforeEach(func() {
			repo := boundedBypassRepo(map[string]string{"pkg/handlers/bypass.ts": tsHandlersBypassFile})
			stdout, _, exitCode = runCoachCodesignalBaselineRaw(repo, "--project-config", "project.json", "--project-language", "typescript", "--fail-on-incomplete-coverage", "--format=json")
			text, _, _ = runCoachCodesignalBaselineRaw(repo, "--project-config", "project.json", "--project-language", "typescript", "--fail-on-incomplete-coverage", "--format=text")
		})

		It("reports the bypass as architecture.layer_bypass and exits 0", func() {
			Expect(exitCode).To(Equal(0))
			Expect(projectChangeRuleIDs(decodeCoachReport(stdout).ProjectChanges)).To(HaveKey("architecture.layer_bypass"))
		})

		It("keeps the bypass phase complete, because the search is exhaustive over the direct calls", func() {
			report := decodeCoachReport(stdout)
			Expect(containsProjectModelDiagnosticCode(report.ProjectCoverage.Diagnostics, "ts_reachability_local_call_not_followed_gap")).To(BeFalse(), "a direct call leaves no gap, so the bypass search is exhaustive: %+v", report.ProjectCoverage.Diagnostics)
			Expect(report.ProjectProvenance).NotTo(BeNil())
			Expect(report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("complete"))
		})

		It("still prints the first-screen bypass line whenever a required_layer rule ran", func() {
			Expect(firstScreenOf(string(text))).To(ContainSubstring("project coverage: complete"), "%q", firstScreenOf(string(text)))
			Expect(firstScreenOf(string(text))).To(ContainSubstring("layer bypass: checks only calls in the handler's own body"), "the no-gap first screen names the bound: %q", firstScreenOf(string(text)))
		})
	})

	When("a route handler calls nothing that reaches the sink, with no gap and no bypass", func() {
		var stdout, text []byte
		var exitCode int

		BeforeEach(func() {
			repo := boundedBypassRepo(map[string]string{"pkg/handlers/clean.ts": tsCleanHandlerFile})
			stdout, _, exitCode = runCoachCodesignalBaselineRaw(repo, "--project-config", "project.json", "--project-language", "typescript", "--fail-on-incomplete-coverage", "--format=json")
			text, _, _ = runCoachCodesignalBaselineRaw(repo, "--project-config", "project.json", "--project-language", "typescript", "--fail-on-incomplete-coverage", "--format=text")
		})

		It("exits 0 with no architecture.layer_bypass", func() {
			Expect(exitCode).To(Equal(0))
			Expect(projectChangeRuleIDs(decodeCoachReport(stdout).ProjectChanges)).NotTo(HaveKey("architecture.layer_bypass"))
		})

		It("keeps the bypass phase complete, because there is no gap to bound it", func() {
			report := decodeCoachReport(stdout)
			Expect(report.ProjectProvenance).NotTo(BeNil())
			Expect(report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("complete"))
		})

		It("prints the full no-finding line on the first screen", func() {
			Expect(firstScreenOf(string(text))).To(ContainSubstring("layer bypass: checks only calls in the handler's own body; no direct bypass found"), "%q", firstScreenOf(string(text)))
		})
	})

	When("a route handler reaches the sink through a helper declared in another file", func() {
		var stdout, text []byte
		var exitCode int

		BeforeEach(func() {
			repo := boundedBypassRepo(map[string]string{
				"pkg/handlers/users.ts": tsBoundedHelperHandlerFile,
				"pkg/util/users.ts":     tsBoundedHelperFile,
			})
			stdout, _, exitCode = runCoachCodesignalBaselineRaw(repo, "--project-config", "project.json", "--project-language", "typescript", "--fail-on-incomplete-coverage", "--format=json")
			text, _, _ = runCoachCodesignalBaselineRaw(repo, "--project-config", "project.json", "--project-language", "typescript", "--fail-on-incomplete-coverage", "--format=text")
		})

		It("exits 0 and reports no direct bypass, with no finding", func() {
			Expect(exitCode).To(Equal(0))
			Expect(projectChangeRuleIDs(decodeCoachReport(stdout).ProjectChanges)).NotTo(HaveKey("architecture.layer_bypass"))
		})

		It("does not report the bypass phase as complete, because the search stopped at the handler's own body", func() {
			report := decodeCoachReport(stdout)
			Expect(containsProjectModelDiagnosticCode(report.ProjectCoverage.Diagnostics, "ts_reachability_local_call_not_followed_gap")).To(BeTrue(), "the helper call is the gap that makes the search bounded: %+v", report.ProjectCoverage.Diagnostics)
			provenance := report.ProjectProvenance
			Expect(provenance).NotTo(BeNil())
			bypass := provenance.Head.Coverage.Bypass
			Expect(bypass).NotTo(Equal("complete"), "a search bounded to the handler's direct calls is not a complete bypass search")
			Expect(bypass).NotTo(BeElementOf("incomplete", "not_run", "not_requested"), "bounded by design is a distinct value from cut short by a budget")
		})

		It("states the bound on the first screen and never reads as a bare all-clear", func() {
			firstScreen := firstScreenOf(string(text))
			Expect(firstScreen).To(ContainSubstring("project coverage: bounded; the project model is complete"), "the bounded headline: %q", firstScreen)
			Expect(firstScreen).To(ContainSubstring("calls in the handler's own body"), "the first screen states what the bypass search covered: %q", firstScreen)
			Expect(firstScreen).To(ContainSubstring("no direct bypass found"), "the no-finding wording is not a bare all-clear: %q", firstScreen)
			Expect(firstScreen).NotTo(ContainSubstring("project coverage: complete"), "%q", firstScreen)
		})
	})
})

// firstScreenOf is the text report up to its first blank line, which is what a reader sees before the details.
func firstScreenOf(text string) string {
	for i := 0; i+1 < len(text); i++ {
		if text[i] == '\n' && text[i+1] == '\n' {
			return text[:i]
		}
	}
	return text
}
