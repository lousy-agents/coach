package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

// An object a route registration or an HTTP client call is handed is read as main reads it, an unsearched handler, whatever
// its type and whatever slot takes it: required, optional, or a union with undefined or null. A closed object of data is no
// exception. These rows were written by a reviewing key, not the builder (#1147).
var _ = Describe("An object argument is read as an unsearched handler, whatever its type", Label("ts-project-backend"), func() {
	const oneHandler = "at least 1 route handler was not searched (the search does not enter it)"
	const handlerType = "type Handler = (req: unknown, res: unknown) => void;\n"
	const okHandler = "export function ok(req: unknown, res: unknown): void {\n  console.log(req, res);\n}\n"
	const bypassHandler = "import { PrismaClient } from \"@prisma/client\";\n\nconst prisma = new PrismaClient();\n\nexport async function getUsers(req: unknown, res: unknown): Promise<void> {\n  const users = await prisma.user.findMany();\n  console.log(users, req, res);\n}\n"

	type slot struct {
		name  string
		param func(t string) string
	}
	slots := []slot{
		{"a required parameter", func(t string) string { return "config: " + t }},
		{"an optional parameter", func(t string) string { return "config?: " + t }},
		{"a parameter typed with | undefined", func(t string) string { return "config: (" + t + ") | undefined" }},
		{"a parameter typed with | null", func(t string) string { return "config: (" + t + ") | null" }},
	}

	type shape struct {
		name string
		typ  string
		decl string
	}
	openOrFunctionShapes := []shape{
		{"an index signature", "{ [k: string]: unknown }", ""},
		{"Record<string, number>", "Record<string, number>", ""},
		{"a member typed any", "{ timeout: number; extra: any }", ""},
		{"a member typed unknown", "{ timeout: number; extra: unknown }", ""},
		{"a declared function member", "{ validateStatus: (s: number) => boolean }", ""},
		{"a method", "{ check(s: number): boolean }", ""},
		{"a class instance with a method", "Cfg", "class Cfg {\n  timeout = 5;\n  validate(s: number): boolean {\n    return s < 500;\n  }\n}\n"},
		{"a nested function member", "{ retry: { onRetry: (n: number) => void } }", ""},
		{"an optional function member", "{ timeout?: number; validateStatus?: (s: number) => boolean }", ""},
		{"an intersection with a function member", "{ timeout: number } & { validateStatus: (s: number) => boolean }", ""},
		{"a member that is an array of functions", "{ hooks: Array<() => void> }", ""},
		{"a member typed Function", "{ f: Function }", ""},
		{"a recursive type with a function member below the top", "Rec", "interface Rec {\n  next?: Rec;\n  f?: () => void;\n}\n"},
	}
	closedData := "{ timeout: number }"

	clientFile := func(param, decl, value string) string {
		return decl + "interface Api {\n  post(path: string, data: unknown, " + param + "): void;\n}\ndeclare const api: Api;\n" + value + "\napi.post(\"/x\", { a: 1 }, config);\n"
	}
	optionsOnlyFile := func(param, decl, value string) string {
		return decl + "interface App {\n  get(path: string, " + param + "): void;\n}\ndeclare const app: App;\n" + value + "\napp.get(\"/users\", config);\n"
	}
	optionsAndHandlerFile := func(param, decl, value string) string {
		return decl + handlerType + "interface App {\n  get(path: string, " + param + ", handler: Handler): void;\n}\ndeclare const app: App;\n" + okHandler + value + "\napp.get(\"/users\", config, ok);\n"
	}
	declared := func(t string) string { return "declare const config: " + t + ";\n" }

	// The table samples the slot × shape cross-product to keep the ts-project-backend leg inside its test budget. Each shape is
	// read in two slots; the declared function member is read in every slot in both forms, and the inferred function member in
	// every slot as a client config, because the optional and nullable slots are where the original false all-clear lived; each
	// union with closed data is read in one of the two slots it broke in.
	sweptShape := "a declared function member"
	var unsearched []TableEntry
	addIn := func(label string, in []slot, file func(s slot) string) {
		for _, s := range in {
			unsearched = append(unsearched, Entry(label+", in "+s.name, file(s)))
		}
	}
	for j, sh := range openOrFunctionShapes {
		clientSlots, optionsSlots := []slot{slots[j%4]}, []slot{slots[(j+1)%4]}
		if sh.name == sweptShape {
			clientSlots, optionsSlots = slots, slots
		}
		addIn("an HTTP client config with "+sh.name, clientSlots, func(s slot) string { return clientFile(s.param(sh.typ), sh.decl, declared(sh.typ)) })
		addIn("route options alone with "+sh.name, optionsSlots, func(s slot) string { return optionsOnlyFile(s.param(sh.typ), sh.decl, declared(sh.typ)) })
	}
	beside := func(sh shape) func(s slot) string {
		return func(s slot) string { return optionsAndHandlerFile(s.param(sh.typ), sh.decl, declared(sh.typ)) }
	}
	addIn("route options beside a named handler with "+openOrFunctionShapes[4].name, slots[:1], beside(openOrFunctionShapes[4]))
	addIn("route options beside a named handler with "+openOrFunctionShapes[2].name, slots[1:2], beside(openOrFunctionShapes[2]))
	inferred := "{ validateStatus?: (s: number) => boolean }"
	inferredValue := "const config = { validateStatus: (s: number) => s < 500 };\n"
	addIn("an HTTP client config with an inferred function member", slots, func(s slot) string { return clientFile(s.param(inferred), "", inferredValue) })
	addIn("route options alone with an inferred function member", []slot{slots[1], slots[3]}, func(s slot) string { return optionsOnlyFile(s.param(inferred), "", inferredValue) })
	unionSlots := func(j int) []slot { return []slot{[]slot{slots[1], slots[3]}[j%2]} }
	for j, sh := range openOrFunctionShapes {
		union := closedData + " | " + sh.typ
		addIn("an HTTP client config typed as a closed data type or "+sh.name, unionSlots(j), func(s slot) string { return clientFile(s.param(union), sh.decl, declared(union)) })
	}
	for j, sh := range openOrFunctionShapes[:2] {
		union := closedData + " | " + sh.typ
		addIn("route options alone typed as a closed data type or "+sh.name, unionSlots(j), func(s slot) string { return optionsOnlyFile(s.param(union), sh.decl, declared(union)) })
	}

	scan := func(file string) (text []byte, report *codesignal.Report, exitCode int) {
		repo := boundedBypassRepo(map[string]string{"pkg/handlers/client.ts": file})
		args := []string{"--project-config", "project.json", "--project-language", "typescript", "--fail-on-incomplete-coverage"}
		jsonOut, _, exitCode := runCoachCodesignalBaselineRaw(repo, append(append([]string{}, args...), "--format=json")...)
		text, _, _ = runCoachCodesignalBaselineRaw(repo, append(append([]string{}, args...), "--format=text")...)
		return text, decodeCoachReport(jsonOut), exitCode
	}
	expectUnsearched := func(text []byte, report *codesignal.Report, exitCode int) {
		ExpectWithOffset(1, exitCode).To(Equal(0), "changed by the strict exclusion (unread route handlers do not fail the strict flag in this release): stdout: %.600s", text)
		ExpectWithOffset(1, report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("incomplete"), "%s", text)
		ExpectWithOffset(1, hasProjectCoverageDiagnostic(report, "ts_reachability_unresolved_handler_gap")).To(BeTrue(), "%s", text)
		ExpectWithOffset(1, firstScreenOf(string(text))).To(ContainSubstring(oneHandler), "%s", text)
		ExpectWithOffset(1, string(text)).NotTo(ContainSubstring("no direct bypass found"), "%s", text)
		ExpectWithOffset(1, string(text)).NotTo(ContainSubstring("no direct layer bypass found"), "%s", text)
	}

	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	DescribeTable("an object whose type is open or holds a function reads as an unsearched handler, never as clean, as it does on main",
		func(file string) {
			text, report, exitCode := scan(file)
			expectUnsearched(text, report, exitCode)
		},
		unsearched,
	)

	DescribeTable("an object that holds a handler which reaches the data layer is never read as clean",
		func(file string) {
			text, report, exitCode := scan(file)
			expectUnsearched(text, report, exitCode)
			Expect(projectChangeRuleIDs(report.ProjectChanges)["architecture.layer_bypass"]).To(BeFalse(), "the handler was not entered, so nothing is found through it: %s", text)
		},
		Entry("route options in an optional parameter, held in a variable, whose handler key holds the handler",
			bypassHandler+handlerType+"interface App {\n  get(path: string, opts?: { handler: Handler }): void;\n}\ndeclare const app: App;\n\nconst opts = { handler: getUsers };\napp.get(\"/users\", opts);\n"),
		Entry("an HTTP client config held in a variable whose validateStatus key holds the handler",
			bypassHandler+handlerType+"interface Api {\n  post(path: string, data: unknown, config?: { validateStatus?: Handler }): void;\n}\ndeclare const api: Api;\n\nconst config = { validateStatus: getUsers };\napi.post(\"/users\", { a: 1 }, config);\n"),
		Entry("an HTTP client config typed with an index signature that holds the handler",
			bypassHandler+"interface Api {\n  post(path: string, data: unknown, config?: { [k: string]: unknown }): void;\n}\ndeclare const api: Api;\n\nconst config: { [k: string]: unknown } = { validateStatus: getUsers };\napi.post(\"/users\", { a: 1 }, config);\n"),
		Entry("an HTTP client config whose nested member holds the handler",
			bypassHandler+handlerType+"interface Api {\n  post(path: string, data: unknown, config?: { retry?: { onRetry?: Handler } }): void;\n}\ndeclare const api: Api;\n\nconst config = { retry: { onRetry: getUsers } };\napi.post(\"/users\", { a: 1 }, config);\n"),
		Entry("an HTTP client config that is a class instance whose method calls the handler",
			bypassHandler+"class Cfg {\n  run(): void {\n    void getUsers(1, 2);\n  }\n}\ninterface Api {\n  post(path: string, data: unknown, config?: Cfg | null): void;\n}\ndeclare const api: Api;\n\nconst config = new Cfg();\napi.post(\"/users\", { a: 1 }, config);\n"),
		Entry("an HTTP client config typed as a closed data type or one holding the handler",
			bypassHandler+handlerType+"type Cfg = { timeout: number } | { validateStatus: Handler };\ninterface Api {\n  post(path: string, data: unknown, config: Cfg | undefined): void;\n}\ndeclare const api: Api;\n\nconst config: Cfg = { validateStatus: getUsers };\napi.post(\"/users\", { a: 1 }, config);\n"),
	)

	DescribeTable("an object whose type is a closed object of data still reads as an unsearched handler, as it does on main",
		func(file string) {
			text, report, exitCode := scan(file)
			expectUnsearched(text, report, exitCode)
		},
		Entry("an HTTP client config { timeout?: number } in an optional parameter", clientFile("config?: { timeout?: number }", "", declared("{ timeout?: number }"))),
		Entry("an HTTP client config { timeout: number } in a parameter typed with | undefined", clientFile("config: { timeout: number } | undefined", "", declared("{ timeout: number }"))),
		Entry("an HTTP client config { timeout: number } in a parameter typed with | null", clientFile("config: { timeout: number } | null", "", declared("{ timeout: number } | null"))),
		Entry("an HTTP client config with a nested object of data, in an optional parameter", clientFile("config?: { meta: { x: number; y: string } }", "", declared("{ meta: { x: number; y: string } }"))),
		Entry("an HTTP client config typed as an intersection of closed data types, in an optional parameter", clientFile("config?: { a: number } & { b: string }", "", declared("{ a: number } & { b: string }"))),
		Entry("an HTTP client config typed as a recursive closed data type, in an optional parameter", clientFile("config?: Rec", "interface Rec {\n  next?: Rec;\n  v: number;\n}\n", declared("Rec"))),
		Entry("route options beside a named handler, typed { timeout?: number }, in an optional parameter", optionsAndHandlerFile("config?: { timeout?: number }", "", declared("{ timeout?: number }"))),
	)
})

func hasProjectCoverageDiagnostic(report *codesignal.Report, code string) bool {
	if report.ProjectCoverage == nil {
		return false
	}
	for _, diagnostic := range report.ProjectCoverage.Diagnostics {
		if diagnostic.Code == code {
			return true
		}
	}
	return false
}
