package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

const (
	// A first-party module named express whose app has no get method: the import resolves inside the snapshot, so its types
	// decide and no route may be recognised from the specifier. The handler is a named function calling a vendored Prisma
	// client, so a route recognised by mistake would be walked and reported as a bypass.
	tsLocalExpressShim = "export interface App {\n  listen(port: number): void;\n}\n\nexport default function express(): App {\n  return { listen(): void {} };\n}\n"

	tsShimRoutesFile = "import express from \"express\";\nimport { PrismaClient } from \"@prisma/client\";\n\nconst prisma = new PrismaClient();\nconst app: any = express();\n\nexport async function getUsers(req: unknown, res: unknown): Promise<void> {\n  await prisma.user.findMany();\n  console.log(req, res);\n}\napp.get(\"/users\", getUsers);\n"

	tsSpecifierGuardExpressIndex = "export interface Express {\n  get(path: string, handler: (req: unknown, res: unknown) => unknown): void;\n}\n\nexport default function express(): Express {\n  return { get(): void {} };\n}\n"

	tsSpecifierGuardRoutesFile = "import express from \"express\";\nimport { PrismaClient } from \"@prisma/client\";\n\nconst prisma = new PrismaClient();\nconst app = express();\n\nexport async function getUsers(req: unknown, res: unknown): Promise<void> {\n  await prisma.user.findMany();\n  console.log(req, res);\n}\napp.get(\"/users\", getUsers);\n"

	tsExpressPathsAliasTSConfigJSON = `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10","baseUrl":".","paths":{"express":["pkg/lib/express.ts"]}}}`
)

func layerBypassConfidences(report *codesignal.Report) []string {
	var confidences []string
	for _, change := range report.ProjectChanges {
		if change.RuleID == "architecture.layer_bypass" {
			confidences = append(confidences, string(change.Confidence))
		}
	}
	return confidences
}

var _ = Describe("Recognising Express and Prisma by import specifier never overrides the types the snapshot resolves (#1185)", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	scanJSONReport := func(repo string) *codesignal.Report {
		GinkgoHelper()
		stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, "--project-config", "project.json", "--project-language", "typescript", "--no-interactive", "--format=json")
		Expect(exitCode).To(Equal(0), "stderr: %s stdout: %s", stderr, stdout)
		return decodeCoachReport(stdout)
	}

	commonFiles := func(repo, tsconfig string) {
		GinkgoHelper()
		commitFile(repo, "package.json", tsRealCompilerPackageJSON(realTypescriptVersion()))
		commitFile(repo, "tsconfig.json", tsconfig)
		commitFile(repo, "pkg/service/noop.ts", tsServiceNoopFile)
		commitFile(repo, "pkg/db/d.ts", tsRealDbFile)
		commitFile(repo, "vendor/prisma-client/package.json", tsPrismaClientPackageJSON)
		commitFile(repo, "vendor/prisma-client/index.ts", tsPrismaClientIndexTS)
		commitFile(repo, "pkg/handlers/routes.ts", tsShimRoutesFile)
		commitFile(repo, "project.json", tsLayerBypassRequiredConfigJSON)
	}

	It("matches no route for a workspace package named express that the snapshot resolves", func() {
		repo := newTempGitRepo()
		commonFiles(repo, tsProjectTSConfigJSON)
		commitFile(repo, "packages/express/package.json", `{"name":"express","main":"index"}`)
		commitFile(repo, "packages/express/index.ts", tsLocalExpressShim)
		installRealTypescriptCompiler(repo, true)

		Expect(layerBypassConfidences(scanJSONReport(repo))).To(BeEmpty())
	})

	It("matches no route for a paths alias named express that the snapshot resolves", func() {
		repo := newTempGitRepo()
		commonFiles(repo, tsExpressPathsAliasTSConfigJSON)
		commitFile(repo, "pkg/lib/express.ts", tsLocalExpressShim)
		installRealTypescriptCompiler(repo, true)

		Expect(layerBypassConfidences(scanJSONReport(repo))).To(BeEmpty())
	})

	It("reports the same resolved_direct bypass as before when express's types are vendored", func() {
		repo := newTempGitRepo()
		commonFiles(repo, tsProjectTSConfigJSON)
		commitFile(repo, "vendor/express/package.json", `{"name":"express","main":"index"}`)
		commitFile(repo, "vendor/express/index.ts", tsSpecifierGuardExpressIndex)
		commitFile(repo, "pkg/handlers/routes.ts", tsSpecifierGuardRoutesFile)
		installRealTypescriptCompiler(repo, true)

		report := scanJSONReport(repo)
		Expect(layerBypassConfidences(report)).To(Equal([]string{"high"}))
		Expect(report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("complete"))
	})
})
