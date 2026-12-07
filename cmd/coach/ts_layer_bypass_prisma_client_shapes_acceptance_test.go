package main

import (
	"strconv"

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

// tsEnteredHealthRouteFileForPrisma registers a handler the search enters, so a row about framework types is not also a run
// that entered no route handler.
const tsEnteredHealthRouteFileForPrisma = "interface App {\n  get(path: string, handler: (req: unknown, res: unknown) => void): void;\n}\ndeclare const app: App;\nexport function health(req: unknown, res: unknown): void {\n  console.log(req, res);\n}\napp.get(\"/health\", health);\n"

func unmatchedSinkCallGaps(report *codesignal.Report) []string {
	var gaps []string
	for _, diagnostic := range report.ProjectCoverage.Diagnostics {
		if diagnostic.Code == unmatchedSinkCallGapCode {
			gaps = append(gaps, diagnostic.Path+": "+diagnostic.Message)
		}
	}
	return gaps
}

func unmatchedPrismaCall(call string, line int) string {
	return "pkg/handlers/bypass.ts: pkg/handlers/bypass.ts: " + call + " at line " + strconv.Itoa(line) +
		" calls a PrismaClient method whose declaration the data-layer registry does not recognise, so it was not searched as a data-layer call. " +
		"To clear this, run without --fail-on-incomplete-coverage, or remove required_layer, which turns the bypass search off."
}

var unmatchedPrismaCallMessage = unmatchedPrismaCall("prisma.user.findMany", 11)

// tsGeneratedPrismaClientWithExtendsDTS adds $extends, whose client reaches each model through declarations in the package's
// runtime library rather than through the generated delegate.
const tsGeneratedPrismaClientWithExtendsDTS = `import type { ExtendedClient } from "./runtime/library";
export declare namespace Prisma {
  export type PrismaPromise<T> = Promise<T>;
  export interface UserDelegate {
    findMany(args?: unknown): Prisma.PrismaPromise<unknown[]>;
  }
}

export declare class PrismaClient {
  constructor(options?: unknown);
  get user(): Prisma.UserDelegate;
  $extends(extension: unknown): ExtendedClient;
}
`

const tsPrismaRuntimeLibraryDTS = `export interface ExtendedModel {
  findMany(args?: unknown): Promise<unknown[]>;
}
export interface ExtendedClient {
  user: ExtendedModel;
}
export declare class Decimal {}
`

func prismaHandlerCalling(lines ...string) string {
	return untracedSource(append([]string{
		`import { PrismaClient } from "@prisma/client";`,
		``,
		`const prisma = new PrismaClient();`,
		``,
		`interface App {`,
		`  get(path: string, handler: (req: unknown, res: unknown) => void): void;`,
		`}`,
		`declare const app: App;`,
		``,
		`export async function getUsersBypass(req: unknown, res: unknown): Promise<void> {`,
	}, append(lines,
		`  console.log(req, res);`,
		`}`,
		`app.get("/users-bypass", getUsersBypass);`,
	)...)...)
}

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

	DescribeTable("names a generated client's sink call reached by a shape other than the client's own property",
		func(call string, line int, body ...string) {
			report, exitCode := scan(tsProjectTSConfigJSON, map[string]string{
				"vendor/prisma-client/package.json":         `{"name":"@prisma/client","types":"index.d.ts"}`,
				"vendor/prisma-client/index.d.ts":           tsGeneratedPrismaClientWithExtendsDTS,
				"vendor/prisma-client/runtime/library.d.ts": tsPrismaRuntimeLibraryDTS,
				"pkg/handlers/bypass.ts":                    prismaHandlerCalling(body...),
			})

			Expect(unmatchedSinkCallGaps(report)).To(Equal([]string{unmatchedPrismaCall(call, line)}))
			Expect(frameworkTypesMessages(report)).To(BeEmpty(), "the client and its runtime library both resolve")
			Expect(report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("incomplete"))
			Expect(exitCode).To(Equal(3))
		},
		Entry("a delegate destructured from the client", "user.findMany", 12,
			`  const { user } = prisma;`,
			`  await user.findMany();`),
		Entry("a client extended with $extends", "extended.user.findMany", 12,
			`  const extended = prisma.$extends({});`,
			`  await extended.user.findMany();`),
	)

	DescribeTable("k1: an import of a subpath of @prisma/client whose types resolve raises no framework-types cause",
		func(files map[string]string, bypasses int) {
			report, exitCode := scan(tsProjectTSConfigJSON, files)

			Expect(frameworkTypesMessages(report)).To(BeEmpty())
			Expect(changeLifecycles(report, "architecture.layer_bypass")).NotTo(ContainElement("unknown"))
			Expect(layerBypassChangeCount(report)).To(Equal(bypasses))
			Expect(exitCode).To(Equal(0))
		},
		Entry("from a handler beside a client the registry matches", map[string]string{
			"vendor/prisma-client/package.json":         tsPrismaClientPackageJSON,
			"vendor/prisma-client/index.ts":             tsPrismaClientIndexTS,
			"vendor/prisma-client/runtime/library.d.ts": tsPrismaRuntimeLibraryDTS,
			"pkg/handlers/bypass.ts": "import type { Decimal } from \"@prisma/client/runtime/library\";\nexport type Money = Decimal;\n" +
				prismaHandlersFile("@prisma/client"),
		}, 1),
		Entry("from the package's own declarations, with no handler importing the client", map[string]string{
			"vendor/prisma-client/package.json":         `{"name":"@prisma/client","types":"index.d.ts"}`,
			"vendor/prisma-client/index.d.ts":           tsGeneratedPrismaClientWithExtendsDTS,
			"vendor/prisma-client/runtime/library.d.ts": tsPrismaRuntimeLibraryDTS,
			"pkg/handlers/plain.ts":                     "import type { Decimal } from \"@prisma/client/runtime/library\";\nexport type Money = Decimal;\n",
			"pkg/handlers/health.ts":                    tsEnteredHealthRouteFile,
		}, 0),
	)

	DescribeTable("K1: an import that binds PrismaClient from a subpath whose generated client is not committed is the framework-types cause",
		func(subpath string) {
			report, exitCode := scan(tsProjectTSConfigJSON, map[string]string{
				"vendor/prisma-client/package.json": `{"name":"@prisma/client","types":"index.d.ts"}`,
				"vendor/prisma-client/index.d.ts":   "export * from \".prisma/client/default\";\n",
				"vendor/prisma-client/edge.d.ts":    "export * from \".prisma/client/edge\";\n",
				"pkg/handlers/bypass.ts":            prismaHandlersFile("@prisma/client/" + subpath),
			})

			Expect(frameworkTypesMessages(report)).To(Equal([]string{
				"types for @prisma/client were not available to the scan (imported by pkg/handlers/bypass.ts); calls through it were not searched for the data layer",
			}))
			Expect(report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("incomplete"))
			Expect(exitCode).To(Equal(3))
		},
		Entry("the edge client", "edge"),
		Entry("the index entry", "index"),
	)

	DescribeTable("K1: an import that may bind PrismaClient without naming it is asked for the export too",
		func(binding string) {
			report, exitCode := scan(tsProjectTSConfigJSON, map[string]string{
				"vendor/prisma-client/package.json": `{"name":"@prisma/client","types":"index.d.ts"}`,
				"vendor/prisma-client/index.d.ts":   "export * from \".prisma/client/default\";\n",
				"vendor/prisma-client/edge.d.ts":    "export * from \".prisma/client/edge\";\n",
				"pkg/handlers/bypass.ts":            binding + "\nexport const client = Prisma;\n" + tsEnteredHealthRouteFileForPrisma,
			})

			Expect(frameworkTypesMessages(report)).To(Equal([]string{
				"types for @prisma/client were not available to the scan (imported by pkg/handlers/bypass.ts); calls through it were not searched for the data layer",
			}))
			Expect(exitCode).To(Equal(3))
		},
		Entry("a default import", `import Prisma from "@prisma/client/edge";`),
		Entry("a namespace import", `import * as Prisma from "@prisma/client/edge";`),
		Entry("a require held by a top-level variable", "declare function require(name: string): any;\nconst Prisma = require(\"@prisma/client/edge\");"),
	)

	It("N4: names a delegate destructured from a generated client in a source directory, which only its declaring file ties to PrismaClient", func() {
		report, exitCode := scan(tsProjectTSConfigJSON, map[string]string{
			"pkg/generated/prisma/index.d.ts": tsGeneratedPrismaClientDTS,
			"pkg/handlers/bypass.ts": untracedSource(
				`import { PrismaClient } from "../generated/prisma";`,
				``,
				`const prisma = new PrismaClient();`,
				``,
				`interface App {`,
				`  get(path: string, handler: (req: unknown, res: unknown) => void): void;`,
				`}`,
				`declare const app: App;`,
				``,
				`export async function getUsersBypass(req: unknown, res: unknown): Promise<void> {`,
				`  const { user } = prisma;`,
				`  await user.findMany();`,
				`  console.log(req, res);`,
				`}`,
				`app.get("/users-bypass", getUsersBypass);`,
			),
		})

		Expect(unmatchedSinkCallGaps(report)).To(Equal([]string{unmatchedPrismaCall("user.findMany", 12)}))
		Expect(exitCode).To(Equal(3))
	})

	It("raises nothing for a project with no Prisma client", func() {
		report, exitCode := scan(tsProjectTSConfigJSON, map[string]string{
			"pkg/handlers/plain.ts":  "export function hello(): string {\n  return \"hi\";\n}\n",
			"pkg/handlers/health.ts": tsEnteredHealthRouteFile,
		})

		Expect(exitCode).To(Equal(0))
		Expect(unmatchedSinkCallGaps(report)).To(BeEmpty())
		Expect(frameworkTypesMessages(report)).To(BeEmpty())
	})
})
