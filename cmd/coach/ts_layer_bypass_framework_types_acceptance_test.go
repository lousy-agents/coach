package main

import (
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

const (
	frameworkTypesUnavailableCode = "ts_reachability_framework_types_unavailable"

	expressTypesUnavailableMessage = "types for express were not available to the scan; routes registered on it were not searched"
	prismaTypesUnavailableMessage  = "types for @prisma/client were not available to the scan; calls through it were not searched for the data layer"

	tsExpressPackageJSON = `{"name":"express","main":"index"}`
	tsExpressIndexTS     = "export interface Express {\n  get(path: string, handler: (req: unknown, res: unknown) => unknown): void;\n}\n\nexport default function express(): Express {\n  return { get(): void {} };\n}\n"

	tsExpressHandlersFile = "import express from \"express\";\nimport { PrismaClient } from \"@prisma/client\";\n\nconst prisma = new PrismaClient();\nconst app = express();\n\nexport async function getUsers(req: unknown, res: unknown): Promise<void> {\n  const users = await prisma.user.findMany();\n  console.log(users, req, res);\n}\napp.get(\"/users\", getUsers);\n"

	tsUnrelatedImportFile = "import { pick } from \"lodash\";\n\nexport function choose(value: unknown): unknown {\n  return pick(value);\n}\n"

	tsLayerPolicyWithoutRequiredLayerJSON = `{"schema_version":"1","roots":["."],"layers":[{"name":"handlers","prefixes":["pkg/handlers"]},{"name":"db","prefixes":["pkg/db"]},{"name":"service","prefixes":["pkg/service"]}],"forbidden_imports":[{"from":"handlers","to":"db"}]}`
)

type frameworkTypesLab struct {
	vendorExpress bool
	vendorPrisma  bool
	unrelated     bool
	config        string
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

	DescribeTable("a required_layer policy over a program that imports a registry framework whose types did not resolve",
		func(lab frameworkTypesLab, wantMessage string) {
			stdout, stderr, exitCode := scan(lab, "--format=json", "--fail-on-incomplete-coverage")

			Expect(exitCode).To(Equal(3), "stderr: %s stdout: %s", stderr, stdout)
			report := decodeCoachReport(stdout)
			Expect(frameworkTypesMessages(report)).To(Equal([]string{wantMessage}))
			Expect(report.ProjectProvenance).NotTo(BeNil())
			Expect(report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("incomplete"))
			Expect(report.ProjectCoverage.Complete).To(BeTrue(), "the cause is the bypass search's alone; the layer_violation coverage stays complete: %+v", report.ProjectCoverage)

			text, textStderr, _ := scan(lab)
			firstScreen := strings.SplitN(string(text), "\n\n", 2)[0]
			Expect(firstScreen).To(ContainSubstring(wantMessage), "the cause is on the first screen; stderr: %s", textStderr)
		},
		Entry("express is imported and its types are absent", frameworkTypesLab{vendorPrisma: true, config: tsLayerBypassRequiredConfigJSON}, expressTypesUnavailableMessage),
		Entry("@prisma/client is imported and its types are absent", frameworkTypesLab{vendorExpress: true, config: tsLayerBypassRequiredConfigJSON}, prismaTypesUnavailableMessage),
	)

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
