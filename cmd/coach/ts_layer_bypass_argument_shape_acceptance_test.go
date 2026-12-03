package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

const (
	argShapePrismaHead = "import { PrismaClient } from \"@prisma/client\";\n\nconst prisma = new PrismaClient();\n\n"
	argShapeBadHandler = "export async function bad(req: unknown, res: unknown): Promise<void> {\n  const users = await prisma.user.findMany();\n  console.log(users, req, res);\n}\n"
	argShapeHandlerFn  = "(req: unknown, res: unknown) => void"
	argShapeUnentered  = "ts_reachability_unresolved_handler_gap"
)

// argShapeRoute is one route-shaped file: a handler `bad` that reaches the Prisma sink, a registration method whose
// parameter list is params, and the statements that register.
func argShapeRoute(params, statements string) string {
	return argShapePrismaHead + argShapeBadHandler +
		"declare const flag: boolean;\ninterface App {\n  get(path: string, " + params + "): void;\n}\ndeclare const app: App;\n" + statements
}

// argShapeAxios is an HTTP-client-shaped file: a call whose data and config positions are optional.
func argShapeAxios(config, statements string) string {
	return argShapePrismaHead + argShapeBadHandler +
		"interface Axios {\n  post(url: string, data?: unknown, config?: " + config + "): void;\n}\ndeclare const axios: Axios;\n" + statements
}

var _ = Describe("An options value the bypass search cannot read is counted as not searched, whatever the parameter that takes it", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	scan := func(file string, extra ...string) (text []byte, report *codesignal.Report, exitCode int) {
		repo := boundedBypassRepo(map[string]string{"pkg/handlers/shape.ts": file})
		args := append([]string{"--project-config", "project.json", "--project-language", "typescript"}, extra...)
		jsonOut, _, exitCode := runCoachCodesignalBaselineRaw(repo, append(append([]string{}, args...), "--format=json")...)
		text, _, _ = runCoachCodesignalBaselineRaw(repo, append(append([]string{}, args...), "--format=text")...)
		return text, decodeCoachReport(jsonOut), exitCode
	}

	unread := func(file string) {
		text, report, exitCode := scan(file, "--fail-on-incomplete-coverage")

		Expect(exitCode).To(Equal(3), "strict flag, stdout: %.600s", text)
		Expect(containsProjectModelDiagnosticCode(report.ProjectCoverage.Diagnostics, argShapeUnentered)).To(BeTrue(), "%+v", report.ProjectCoverage.Diagnostics)
		Expect(report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("incomplete"))
		Expect(string(text)).NotTo(ContainSubstring("no direct bypass found"), "%s", text)
		Expect(string(text)).NotTo(ContainSubstring("no direct layer bypass found"), "%s", text)

		_, _, defaultExit := scan(file)
		Expect(defaultExit).To(Equal(0), "without the flag an incomplete scan still exits 0")
	}

	DescribeTable("a conditional, a logical or, an array of options and a cast in the options position are not read, in a required slot or an optional one (trigger B)",
		unread,
		Entry("B1: a conditional that yields options or undefined, into a required parameter",
			argShapeRoute("opts: { handler?: "+argShapeHandlerFn+" }", "app.get(\"/x\", flag ? { handler: bad } : undefined);\n")),
		Entry("B2: a conditional that yields options or undefined, into an optional parameter",
			argShapeRoute("opts?: { handler?: "+argShapeHandlerFn+" }", "app.get(\"/x\", flag ? { handler: bad } : undefined);\n")),
		Entry("B3: a logical or that falls back to a literal, into an optional parameter",
			argShapeRoute("opts?: { handler?: "+argShapeHandlerFn+" }", "declare const maybe: { handler?: "+argShapeHandlerFn+" } | undefined;\napp.get(\"/x\", maybe || { handler: bad });\n")),
		Entry("B4: an array of options objects, into an optional parameter",
			argShapeRoute("opts?: { handler?: "+argShapeHandlerFn+" }", "app.get(\"/x\", [{ handler: bad }]);\n")),
		Entry("B5: an options literal under a cast, into an optional parameter",
			argShapeRoute("opts?: { handler?: "+argShapeHandlerFn+" }", "app.get(\"/x\", { handler: bad } as { handler: "+argShapeHandlerFn+" });\n")),
		Entry("B6: an options literal under a cast, into a required parameter",
			argShapeRoute("opts: { handler?: "+argShapeHandlerFn+" }", "app.get(\"/x\", { handler: bad } as { handler: "+argShapeHandlerFn+" });\n")),
		Entry("B7: an options literal in parentheses, into an optional parameter",
			argShapeRoute("opts?: { handler?: "+argShapeHandlerFn+" }", "app.get(\"/x\", ({ handler: bad }));\n")),
		Entry("B8: a satisfies expression, into an optional parameter",
			argShapeRoute("opts?: { handler?: "+argShapeHandlerFn+" }", "app.get(\"/x\", { handler: bad } satisfies { handler: "+argShapeHandlerFn+" });\n")),
	)

	DescribeTable("an options object held in a variable, or returned by a call, is not read when its type can hold a handler, whether the parameter is required, optional or nullable (trigger A)",
		unread,
		Entry("A1: a constant that holds the handler, into an optional parameter",
			argShapeRoute("opts?: { handler: "+argShapeHandlerFn+" }", "const opts = { handler: bad };\napp.get(\"/x\", opts);\n")),
		Entry("A2: a constant that holds the handler, into a required parameter",
			argShapeRoute("opts: { handler: "+argShapeHandlerFn+" }", "const opts = { handler: bad };\napp.get(\"/x\", opts);\n")),
		Entry("A3: a declared constant typed with a handler member, into an optional parameter",
			argShapeRoute("opts?: { handler: "+argShapeHandlerFn+" }", "declare const opts: { handler: "+argShapeHandlerFn+" };\napp.get(\"/x\", opts);\n")),
		Entry("A4: a call that returns options with a handler, into an optional parameter",
			argShapeRoute("opts?: { handler: "+argShapeHandlerFn+" }", "declare function make(): { handler: "+argShapeHandlerFn+" };\napp.get(\"/x\", make());\n")),
		Entry("A5: a hook held in a constant, into an optional parameter that lists hooks",
			argShapeRoute("opts?: { handler?: "+argShapeHandlerFn+"; preHandler?: "+argShapeHandlerFn+" }", "const opts = { preHandler: bad };\napp.get(\"/x\", opts);\n")),
		Entry("A6: a constant typed through an alias, into an optional parameter",
			"type Opts = { handler: "+argShapeHandlerFn+" };\n"+argShapeRoute("opts?: Opts", "const opts: Opts = { handler: bad };\napp.get(\"/x\", opts);\n")),
		Entry("A7: a handler-typed member, into a parameter that is the type or undefined",
			argShapeRoute("opts: { handler: "+argShapeHandlerFn+" } | undefined", "const opts = { handler: bad };\napp.get(\"/x\", opts);\n")),
		Entry("A8: a handler-typed member, into a parameter that is the type or null",
			argShapeRoute("opts: { handler: "+argShapeHandlerFn+" } | null", "const opts = { handler: bad };\napp.get(\"/x\", opts);\n")),
		Entry("A9: an optional parameter that is followed by a rest parameter",
			argShapeRoute("opts?: { handler: "+argShapeHandlerFn+" }, ...rest: unknown[]", "const opts = { handler: bad };\napp.get(\"/x\", opts);\n")),
		Entry("A10: a class instance that carries the handler, into an optional parameter",
			argShapeRoute("opts?: { handler: "+argShapeHandlerFn+" }", "class Route {\n  handler = bad;\n}\napp.get(\"/x\", new Route());\n")),
	)

	DescribeTable("a config whose type is open, callable, any or unknown is not read, in the optional slot of an HTTP client call",
		unread,
		Entry("C1: a config with an index signature",
			argShapeAxios("{ [key: string]: unknown }", "declare const config: { [key: string]: unknown };\naxios.post(\"/x\", { a: 1 }, config);\n")),
		Entry("C2: a config with an any member",
			argShapeAxios("{ timeout?: number; extra?: any }", "declare const config: { timeout: number; extra: any };\naxios.post(\"/x\", { a: 1 }, config);\n")),
		Entry("C3: a config with an unknown member",
			argShapeAxios("{ timeout?: number; extra?: unknown }", "declare const config: { timeout: number; extra: unknown };\naxios.post(\"/x\", { a: 1 }, config);\n")),
		Entry("C4: a config with a function member",
			argShapeAxios("{ timeout?: number; transform?: (value: unknown) => unknown }", "declare const config: { timeout: number; transform: (value: unknown) => unknown };\naxios.post(\"/x\", { a: 1 }, config);\n")),
		Entry("C5: a config with a handler-typed member",
			argShapeAxios("{ handler?: "+argShapeHandlerFn+" }", "declare const config: { handler: "+argShapeHandlerFn+" };\naxios.post(\"/x\", { a: 1 }, config);\n")),
		Entry("C6: a config whose interface declares a method",
			argShapeAxios("{ timeout?: number }", "interface Config {\n  timeout: number;\n  done(): void;\n}\ndeclare const config: Config;\naxios.post(\"/x\", { a: 1 }, config);\n")),
		Entry("C7: a config that is a class instance with a method",
			argShapeAxios("{ timeout?: number }", "class Config {\n  timeout = 1;\n  run(): void {}\n}\ndeclare const config: Config;\naxios.post(\"/x\", { a: 1 }, config);\n")),
		Entry("C8: a config typed unknown",
			argShapeAxios("{ timeout?: number }", "declare const config: unknown;\naxios.post(\"/x\", { a: 1 }, config);\n")),
		Entry("C9: a config typed unknown or undefined",
			argShapeAxios("{ timeout?: number }", "declare const config: unknown | undefined;\naxios.post(\"/x\", { a: 1 }, config);\n")),
		Entry("C10: a body typed unknown, in the data position",
			argShapeAxios("{ timeout?: number }", "declare const data: unknown;\naxios.post(\"/x\", data);\n")),
		Entry("C11: a config typed any, in the data position",
			argShapeAxios("{ timeout?: number }", "declare const data: any;\naxios.post(\"/x\", data);\n")),
		Entry("C12: a config with a function member in a constant the client call takes",
			argShapeAxios("{ timeout?: number; transform?: (value: unknown) => unknown }", "const config = { timeout: 5, transform: bad };\naxios.post(\"/x\", { a: 1 }, config);\n")),
	)

	DescribeTable("an array is read as data only when every element is data, so a function or a name inside one is not data (L7, U2)",
		unread,
		Entry("L1: a non-hook key that holds a number and a handler",
			argShapeRoute("opts: object", "app.get(\"/x\", { tags: [1, bad] });\n")),
		Entry("L2: a non-hook key that holds a handler and a number",
			argShapeRoute("opts: object", "app.get(\"/x\", { tags: [bad, 1] });\n")),
		Entry("L3: a non-hook key that holds an inline function among strings",
			argShapeRoute("opts: object", "app.get(\"/x\", { tags: [\"a\", () => 1] });\n")),
		Entry("L4: a non-hook key that holds a nested array with a handler",
			argShapeRoute("opts: object", "app.get(\"/x\", { tags: [[1], [bad]] });\n")),
		Entry("L5: a non-hook key that holds an object with a handler inside an array",
			argShapeRoute("opts: object", "app.get(\"/x\", { tags: [{ run: bad }] });\n")),
	)

	DescribeTable("a hook that holds an array literal of names is followed, so the bypass through it is found (L7, U2)",
		func(file string, gap bool) {
			text, report, exitCode := scan(file, "--fail-on-incomplete-coverage")

			Expect(projectChangeRuleIDs(report.ProjectChanges)).To(HaveKey("architecture.layer_bypass"), "%s", text)
			Expect(containsProjectModelDiagnosticCode(report.ProjectCoverage.Diagnostics, argShapeUnentered)).To(Equal(gap), "%+v", report.ProjectCoverage.Diagnostics)
			if gap {
				Expect(exitCode).To(Equal(3), "%s", text)
			} else {
				Expect(exitCode).To(Equal(0), "%s", text)
			}
		},
		Entry("H1: a hook that holds an array of one named handler",
			argShapeRoute("opts: object", "app.get(\"/x\", { preHandler: [bad] });\n"), false),
		Entry("H2: a hook that holds an array of a number and a named handler: the handler is followed, the number is not a handler",
			argShapeRoute("opts: object", "app.get(\"/x\", { preHandler: [1, bad] });\n"), true),
		Entry("H3: an errorHandler that holds an array of one named handler",
			argShapeRoute("opts: object", "app.get(\"/x\", { errorHandler: [bad] });\n"), false),
	)

	DescribeTable("a closed object that holds only data stays clean, in any slot, so the rules above do not over-reach",
		func(file string) {
			text, report, exitCode := scan(file, "--fail-on-incomplete-coverage")

			Expect(exitCode).To(Equal(0), "%s", text)
			Expect(containsProjectModelDiagnosticCode(report.ProjectCoverage.Diagnostics, argShapeUnentered)).To(BeFalse(), "%+v", report.ProjectCoverage.Diagnostics)
			Expect(report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("complete"))
			Expect(string(text)).NotTo(ContainSubstring("route handler"), "%s", text)
		},
		Entry("K1: a declared closed config, into an optional config parameter",
			argShapeAxios("{ timeout?: number }", "declare const config: { timeout: number };\naxios.post(\"/x\", { a: 1 }, config);\n")),
		Entry("K2: a constant closed config, into an optional config parameter",
			argShapeAxios("{ timeout?: number }", "const config = { timeout: 5 };\naxios.post(\"/x\", { a: 1 }, config);\n")),
		Entry("K3: a closed config with a nested closed object",
			argShapeAxios("{ timeout?: number; headers?: { accept: string } }", "declare const config: { timeout: number; headers: { accept: string } };\naxios.post(\"/x\", { a: 1 }, config);\n")),
		Entry("K4: a closed config under a literal-only options object",
			argShapeRoute("opts: object", "app.get(\"/x\", { timeout: 5, tags: [\"a\", \"b\"], on: true, off: false, none: null });\n")),
	)
})
