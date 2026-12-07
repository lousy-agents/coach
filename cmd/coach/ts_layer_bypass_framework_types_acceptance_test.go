package main

import (
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

const (
	frameworkTypesUnavailableCode = "ts_reachability_framework_types_unavailable"

	expressTypesUnavailableMessage = "types for express were not available to the scan (imported by pkg/handlers/routes.ts); routes registered on it were not searched"
	prismaTypesUnavailableMessage  = "types for @prisma/client were not available to the scan (imported by pkg/handlers/routes.ts); calls through it were not searched for the data layer"

	tsExpressPackageJSON = `{"name":"express","main":"index"}`
	tsExpressIndexTS     = "export interface Express {\n  get(path: string, handler: (req: unknown, res: unknown) => unknown): void;\n}\n\nexport default function express(): Express {\n  return { get(): void {} };\n}\n"

	tsExpressIndexDTS = "export interface Express {\n  get(path: string, handler: (req: unknown, res: unknown) => unknown): void;\n}\n\nexport default function express(): Express;\n"

	tsExpressHandlersFile = "import express from \"express\";\nimport { PrismaClient } from \"@prisma/client\";\n\nconst prisma = new PrismaClient();\nconst app = express();\n\nexport async function getUsers(req: unknown, res: unknown): Promise<void> {\n  const users = await prisma.user.findMany();\n  console.log(users, req, res);\n}\napp.get(\"/users\", getUsers);\n"

	tsUnrelatedImportFile = "import { pick } from \"lodash\";\n\nexport function choose(value: unknown): unknown {\n  return pick(value);\n}\n"

	tsLayerPolicyWithoutRequiredLayerJSON = `{"schema_version":"1","roots":["."],"layers":[{"name":"handlers","prefixes":["pkg/handlers"]},{"name":"db","prefixes":["pkg/db"]},{"name":"service","prefixes":["pkg/service"]}],"forbidden_imports":[{"from":"handlers","to":"db"}]}`
)

type frameworkTypesLab struct {
	installExpress bool
	vendorExpress  bool
	vendorPrisma   bool
	unrelated      bool
	config         string
}

func commitFrameworkTypesLab(repo string, lab frameworkTypesLab) {
	GinkgoHelper()
	commitFile(repo, "package.json", tsRealCompilerPackageJSON(realTypescriptVersion()))
	commitFile(repo, "tsconfig.json", tsProjectTSConfigJSON)
	commitFile(repo, "pkg/db/d.ts", tsRealDbFile)
	commitFile(repo, "pkg/handlers/h.ts", tsRealHandlersImportingDB)
	commitFile(repo, "pkg/service/noop.ts", tsServiceNoopFile)
	commitFile(repo, "pkg/handlers/routes.ts", tsExpressHandlersFile)
	if lab.vendorExpress {
		commitFile(repo, "vendor/express/package.json", tsExpressPackageJSON)
		commitFile(repo, "vendor/express/index.ts", tsExpressIndexTS)
	}
	if lab.vendorPrisma {
		commitFile(repo, "vendor/prisma-client/package.json", tsPrismaClientPackageJSON)
		commitFile(repo, "vendor/prisma-client/index.ts", tsPrismaClientIndexTS)
	}
	if lab.unrelated {
		commitFile(repo, "pkg/handlers/unrelated.ts", tsUnrelatedImportFile)
	}
	commitFile(repo, "project.json", lab.config)
	installRealTypescriptCompiler(repo, true)
	if lab.installExpress {
		writeUntrackedFile(repo, "node_modules/express/package.json", `{"name":"express","types":"index.d.ts"}`)
		writeUntrackedFile(repo, "node_modules/express/index.d.ts", tsExpressIndexDTS)
	}
}

func layerBypassChangeCount(report *codesignal.Report) int {
	count := 0
	for _, change := range report.ProjectChanges {
		if change.RuleID == "architecture.layer_bypass" {
			count++
		}
	}
	return count
}

func changeLifecycles(report *codesignal.Report, ruleID string) []codesignal.Lifecycle {
	var lifecycles []codesignal.Lifecycle
	for _, change := range report.ProjectChanges {
		if change.RuleID == ruleID {
			lifecycles = append(lifecycles, change.Lifecycle)
		}
	}
	return lifecycles
}

func frameworkTypesMessages(report *codesignal.Report) []string {
	var messages []string
	for _, diagnostic := range report.ProjectCoverage.Diagnostics {
		if diagnostic.Code == frameworkTypesUnavailableCode {
			messages = append(messages, diagnostic.Message)
		}
	}
	return messages
}

var _ = Describe("coach codesignal --project-language typescript says when a framework's types were not available to the layer-bypass search (#1185)", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	scan := func(lab frameworkTypesLab, extra ...string) (stdout, stderr []byte, exitCode int) {
		GinkgoHelper()
		repo := newTempGitRepo()
		commitFrameworkTypesLab(repo, lab)
		args := append([]string{"--project-config", "project.json", "--project-language", "typescript", "--no-interactive"}, extra...)
		return runCoachCodesignalBaselineRaw(repo, args...)
	}

	DescribeTable("express's types installed in an untracked node_modules, which the scan does not read",
		func(wantExit int, wantReason string, mode ...string) {
			repo := newTempGitRepo()
			commitFrameworkTypesLab(repo, frameworkTypesLab{installExpress: true, vendorPrisma: true, config: tsLayerBypassRequiredConfigJSON})
			args := append([]string{"codesignal"}, mode...)
			args = append(args, "--project-config", "project.json", "--project-language", "typescript", "--no-interactive", "--format=json", "--fail-on-incomplete-coverage")

			stdout, stderr, exitCode := runCoachBinary(commandPath, repo, nil, args...)

			Expect(exitCode).To(Equal(wantExit), "%s; stderr: %s stdout: %.1500s", wantReason, stderr, stdout)
			Expect(frameworkTypesMessages(decodeCoachReport(stdout))).To(Equal([]string{expressTypesUnavailableMessage}))
		},
		Entry("under --baseline", 0, "express's missing types leave route handlers unread, which the strict flag does not fail on in this release", "--baseline"),
		Entry("under --worktree", 3, "the installed node_modules files are untracked changes no rule analysed, which fails the strict flag whatever the cause", "--worktree"),
		Entry("under --baseline --worktree", 3, "the installed node_modules files are untracked changes no rule analysed, which fails the strict flag whatever the cause", "--baseline", "--worktree"),
	)

	It("reads an existing bypass as unknown, not resolved, once the framework's types are no longer available, and leaves the layer_violation lifecycle alone", func() {
		repo := newTempGitRepo()
		commitFrameworkTypesLab(repo, frameworkTypesLab{vendorExpress: true, vendorPrisma: true, config: tsLayerBypassRequiredConfigJSON})
		base := runGitInRepo(repo, "rev-parse", "HEAD")
		runGitInRepo(repo, "rm", "-q", "-r", "vendor/express")
		runGitInRepo(repo, "commit", "-q", "-m", "drop the vendored express types")

		stdout, stderr, _ := runCoachBinary(commandPath, repo, nil, "codesignal", "--base", base, "--project-config", "project.json", "--project-language", "typescript", "--no-interactive", "--format=json")

		report := decodeCoachReport(stdout)
		Expect(frameworkTypesMessages(report)).To(Equal([]string{expressTypesUnavailableMessage}), "stderr: %s", stderr)
		lifecycles := map[string][]codesignal.Lifecycle{}
		for _, change := range report.ProjectChanges {
			lifecycles[change.RuleID] = append(lifecycles[change.RuleID], change.Lifecycle)
		}
		Expect(lifecycles).To(Equal(map[string][]codesignal.Lifecycle{
			"architecture.layer_bypass":    {codesignal.Lifecycle("unknown")},
			"architecture.layer_violation": {codesignal.Lifecycle("existing")},
		}), "stdout: %s", stdout)
	})

	DescribeTable("a required_layer policy over a program that imports a registry framework whose types did not resolve",
		func(lab frameworkTypesLab, wantMessage string, wantExit int) {
			stdout, stderr, exitCode := scan(lab, "--format=json", "--fail-on-incomplete-coverage")

			Expect(exitCode).To(Equal(wantExit), "a route framework's missing types do not fail the strict flag, a data-layer package's do; stderr: %s stdout: %s", stderr, stdout)
			report := decodeCoachReport(stdout)
			Expect(frameworkTypesMessages(report)).To(Equal([]string{wantMessage}))
			Expect(report.ProjectProvenance).NotTo(BeNil())
			Expect(report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("incomplete"))
			Expect(report.ProjectCoverage.Complete).To(BeFalse(), "the bypass phase is incomplete, so the stated project coverage is: %+v", report.ProjectCoverage)
			Expect(changeLifecycles(report, "architecture.layer_violation")).To(Equal([]codesignal.Lifecycle{"baseline"}), "the cause is the bypass search's alone; layer_violation keeps its lifecycle")

			text, textStderr, _ := scan(lab)
			firstScreen := strings.SplitN(string(text), "\n\n", 2)[0]
			Expect(firstScreen).To(ContainSubstring(wantMessage), "the cause is on the first screen; stderr: %s", textStderr)
		},
		Entry("express is imported and its types are absent", frameworkTypesLab{vendorPrisma: true, config: tsLayerBypassRequiredConfigJSON}, expressTypesUnavailableMessage, 0),
		Entry("@prisma/client is imported and its types are absent", frameworkTypesLab{vendorExpress: true, config: tsLayerBypassRequiredConfigJSON}, prismaTypesUnavailableMessage, 3),
	)

	It("counts @prisma/client as unresolved when it is committed but its generated client is not", func() {
		repo := newTempGitRepo()
		commitFrameworkTypesLab(repo, frameworkTypesLab{vendorExpress: true, config: tsLayerBypassRequiredConfigJSON})
		commitFile(repo, "vendor/prisma-client/package.json", tsPrismaClientPackageJSON)
		commitFile(repo, "vendor/prisma-client/index.ts", "export * from \"./generated/client\";\n")
		stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, "--project-config", "project.json", "--project-language", "typescript", "--no-interactive", "--format=json", "--fail-on-incomplete-coverage")

		Expect(exitCode).To(Equal(3), "stderr: %s stdout: %s", stderr, stdout)
		report := decodeCoachReport(stdout)
		Expect(frameworkTypesMessages(report)).To(Equal([]string{prismaTypesUnavailableMessage}))
		Expect(report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("incomplete"))
	})

	It("raises no cause and finds the bypass when express's types are committed as @types/express", func() {
		repo := newTempGitRepo()
		commitFrameworkTypesLab(repo, frameworkTypesLab{vendorPrisma: true, config: tsLayerBypassRequiredConfigJSON})
		commitFile(repo, "vendor/types-express/package.json", `{"name":"@types/express","types":"index.d.ts"}`)
		commitFile(repo, "vendor/types-express/index.d.ts", tsExpressIndexDTS)
		stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, "--project-config", "project.json", "--project-language", "typescript", "--no-interactive", "--format=json", "--fail-on-incomplete-coverage")

		Expect(exitCode).To(Equal(0), "stderr: %s stdout: %s", stderr, stdout)
		report := decodeCoachReport(stdout)
		Expect(frameworkTypesMessages(report)).To(BeEmpty())
		Expect(layerBypassChangeCount(report)).To(Equal(1))
	})

	DescribeTable("no framework-types cause",
		func(lab frameworkTypesLab) {
			stdout, stderr, exitCode := scan(lab, "--format=json")

			Expect(exitCode).To(Equal(0), "stderr: %s stdout: %s", stderr, stdout)
			report := decodeCoachReport(stdout)
			Expect(frameworkTypesMessages(report)).To(BeEmpty())
		},
		Entry("when both frameworks' types are vendored", frameworkTypesLab{vendorExpress: true, vendorPrisma: true, config: tsLayerBypassRequiredConfigJSON}),
		Entry("when the policy has no required_layer", frameworkTypesLab{vendorPrisma: true, config: tsLayerPolicyWithoutRequiredLayerJSON}),
		Entry("when the only unresolved import is a package the registry does not know", frameworkTypesLab{vendorExpress: true, vendorPrisma: true, unrelated: true, config: tsLayerBypassRequiredConfigJSON}),
	)

	It("keeps the bypass search complete, and finds the bypass, when both frameworks' types are vendored", func() {
		stdout, stderr, exitCode := scan(frameworkTypesLab{vendorExpress: true, vendorPrisma: true, config: tsLayerBypassRequiredConfigJSON}, "--format=json", "--fail-on-incomplete-coverage")

		Expect(exitCode).To(Equal(0), "stderr: %s stdout: %s", stderr, stdout)
		report := decodeCoachReport(stdout)
		Expect(report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("complete"))
		Expect(layerBypassChangeCount(report)).To(Equal(1), "the vendored types let the search see the route and the sink, so the handler's direct Prisma call is the bypass")
	})
})
