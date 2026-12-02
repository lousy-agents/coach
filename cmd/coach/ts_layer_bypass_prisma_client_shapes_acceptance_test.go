package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

const unmatchedSinkCallGapCode = "ts_reachability_unmatched_sink_call_gap"

// tsGeneratedPrismaClientDTS is the shape prisma-client-js generates, cut to one model: the client reaches each model through
// a getter whose delegate is an interface, so findMany is a method signature of interface UserDelegate, not a method of
// class PrismaClient.
const tsGeneratedPrismaClientDTS = `export declare namespace Prisma {
  export type PrismaPromise<T> = Promise<T>;
  export interface UserFindManyArgs {
    where?: unknown;
  }
  export interface UserDelegate<ExtArgs = {}, ClientOptions = {}> {
    findMany<T extends UserFindManyArgs>(args?: T): Prisma.PrismaPromise<unknown[]>;
  }
}

export declare class PrismaClient<ClientOptions = {}, ExtArgs = {}> {
  constructor(options?: ClientOptions);
  get user(): Prisma.UserDelegate<ExtArgs, ClientOptions>;
}
`

func prismaHandlersFile(importPath string) string {
	return "import { PrismaClient } from \"" + importPath + "\";\n\nconst prisma = new PrismaClient();\n\ninterface App {\n  get(path: string, handler: (req: unknown, res: unknown) => void): void;\n}\ndeclare const app: App;\n\nexport async function getUsersBypass(req: unknown, res: unknown): Promise<void> {\n  const users = await prisma.user.findMany();\n  console.log(users, req, res);\n}\napp.get(\"/users-bypass\", getUsersBypass);\n"
}

func unmatchedSinkCallGaps(report *codesignal.Report) []string {
	var gaps []string
	for _, diagnostic := range report.ProjectCoverage.Diagnostics {
		if diagnostic.Code == unmatchedSinkCallGapCode {
			gaps = append(gaps, diagnostic.Path+": "+diagnostic.Message)
		}
	}
	return gaps
}

const unmatchedPrismaCallMessage = "pkg/handlers/bypass.ts: pkg/handlers/bypass.ts: prisma.user.findMany at line 11 calls a PrismaClient method whose declaration the data-layer registry does not recognise, so it was not searched as a data-layer call"

var _ = Describe("coach codesignal --project-language typescript does not drop a Prisma call it resolves but cannot match (#1185)", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	scan := func(tsconfig string, files map[string]string) (*codesignal.Report, int) {
		GinkgoHelper()
		repo := newTempGitRepo()
		commitFile(repo, "package.json", tsRealCompilerPackageJSON(realTypescriptVersion()))
		commitFile(repo, "tsconfig.json", tsconfig)
		commitFile(repo, "pkg/db/d.ts", tsRealDbFile)
		commitFile(repo, "pkg/service/noop.ts", tsServiceNoopFile)
		commitFile(repo, "project.json", tsLayerBypassRequiredConfigJSON)
		commitFiles(repo, files)
		installRealTypescriptCompiler(repo, true)
		stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, "--project-config", "project.json", "--project-language", "typescript", "--no-interactive", "--format=json", "--fail-on-incomplete-coverage")
		Expect(stdout).NotTo(BeEmpty(), "stderr: %s", stderr)
		return decodeCoachReport(stdout), exitCode
	}

	DescribeTable("a generated client the registry does not match leaves the bypass search incomplete and names the call",
		func(tsconfig string, files map[string]string) {
			report, exitCode := scan(tsconfig, files)

			Expect(exitCode).To(Equal(3))
			Expect(report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("incomplete"))
			Expect(unmatchedSinkCallGaps(report)).To(Equal([]string{unmatchedPrismaCallMessage}))
			Expect(changeLifecycles(report, "architecture.layer_violation")).To(BeEmpty(), "this lab has no forbidden import, and gains none")
		},
		Entry("A1: the generated client reached through a tsconfig paths alias",
			`{"compilerOptions":{"module":"commonjs","moduleResolution":"node10","baseUrl":".","paths":{"@prisma/client":["vendor/prisma-generated/index.d.ts"]}}}`,
			map[string]string{
				"vendor/prisma-generated/index.d.ts": tsGeneratedPrismaClientDTS,
				"pkg/handlers/bypass.ts":             prismaHandlersFile("@prisma/client"),
			}),
		Entry("A2: the generated client committed as the @prisma/client package",
			tsProjectTSConfigJSON,
			map[string]string{
				"vendor/prisma-client/package.json": `{"name":"@prisma/client","types":"index.d.ts"}`,
				"vendor/prisma-client/index.d.ts":   tsGeneratedPrismaClientDTS,
				"pkg/handlers/bypass.ts":            prismaHandlersFile("@prisma/client"),
			}),
		Entry("A3: the generated client inside the committed @prisma/client package",
			tsProjectTSConfigJSON,
			map[string]string{
				"vendor/prisma-client/package.json":           `{"name":"@prisma/client","types":"index.d.ts"}`,
				"vendor/prisma-client/index.d.ts":             "export * from \"./generated/default\";\n",
				"vendor/prisma-client/generated/default.d.ts": tsGeneratedPrismaClientDTS,
				"pkg/handlers/bypass.ts":                      prismaHandlersFile("@prisma/client"),
			}),
		Entry("B2: prisma-client-js output to a source directory, declarations committed",
			tsProjectTSConfigJSON,
			map[string]string{
				"pkg/generated/prisma/index.d.ts": tsGeneratedPrismaClientDTS,
				"pkg/handlers/bypass.ts":          prismaHandlersFile("../generated/prisma"),
			}),
	)

	It("A0: @prisma/client committed without its generated client is the framework-types cause, incomplete", func() {
		report, exitCode := scan(tsProjectTSConfigJSON, map[string]string{
			"vendor/prisma-client/package.json": `{"name":"@prisma/client","types":"index.d.ts"}`,
			"vendor/prisma-client/index.d.ts":   "export * from \".prisma/client/default\";\n",
			"pkg/handlers/bypass.ts":            prismaHandlersFile("@prisma/client"),
		})

		Expect(exitCode).To(Equal(3))
		Expect(report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("incomplete"))
		Expect(frameworkTypesMessages(report)).To(Equal([]string{
			"types for @prisma/client were not available to the scan (imported by pkg/handlers/bypass.ts); calls through it were not searched for the data layer",
		}))
	})

	It("still finds the bypass through a client class whose methods the registry matches, with no gap", func() {
		report, exitCode := scan(tsProjectTSConfigJSON, map[string]string{
			"vendor/prisma-client/package.json": tsPrismaClientPackageJSON,
			"vendor/prisma-client/index.ts":     tsPrismaClientIndexTS,
			"pkg/handlers/bypass.ts":            prismaHandlersFile("@prisma/client"),
		})

		Expect(exitCode).To(Equal(0))
		Expect(unmatchedSinkCallGaps(report)).To(BeEmpty())
		Expect(layerBypassChangeCount(report)).To(Equal(1))
	})

	It("raises nothing for a project with no Prisma client", func() {
		report, exitCode := scan(tsProjectTSConfigJSON, map[string]string{
			"pkg/handlers/plain.ts": "export function hello(): string {\n  return \"hi\";\n}\n",
		})

		Expect(exitCode).To(Equal(0))
		Expect(unmatchedSinkCallGaps(report)).To(BeEmpty())
		Expect(frameworkTypesMessages(report)).To(BeEmpty())
	})
})
