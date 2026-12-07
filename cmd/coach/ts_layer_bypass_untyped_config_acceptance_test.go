package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// An argument after the path that is not a named function declaration, or an array literal of them, is read as main reads it:
// the search does not enter it, says so, and makes no all-clear claim. That holds whatever its type says, because a type
// parameter, `object`, `{}` and an inferred member can each hold a function the search never sees. These rows were written by
// a reviewing key, not the builder (#1147).
var _ = Describe("An argument the search does not enter is never read as clean, whatever its type", Label("ts-project-backend"), func() {
	const bypassHandler = "import { PrismaClient } from \"@prisma/client\";\n\nconst prisma = new PrismaClient();\n\nexport async function getUsers(req: unknown, res: unknown): Promise<void> {\n  const users = await prisma.user.findMany();\n  console.log(users, req, res);\n}\ntype Handler = (req: unknown, res: unknown) => void;\n"
	const genericApi = "interface Api {\n  post<C>(path: string, data: unknown, config?: C): void;\n}\ndeclare const api: Api;\n"
	const genericApp = "interface App {\n  get<O>(path: string, options?: O): void;\n}\ndeclare const app: App;\n"
	typedApi := func(t string) string {
		return "interface Api {\n  post(path: string, data: unknown, config?: " + t + "): void;\n}\ndeclare const api: Api;\n"
	}
	typedApp := func(t string) string {
		return "interface App {\n  get(path: string, options?: " + t + "): void;\n}\ndeclare const app: App;\n"
	}
	declaredConfig := func(decl, t string) string {
		return decl + typedApi(t) + "declare const config: " + t + ";\n\napi.post(\"/x\", { a: 1 }, config);\n"
	}

	expectNotEntered := func(file string) {
		repo := boundedBypassRepo(map[string]string{"pkg/handlers/client.ts": file})
		args := []string{"--project-config", "project.json", "--project-language", "typescript", "--fail-on-incomplete-coverage"}
		jsonOut, _, exitCode := runCoachCodesignalBaselineRaw(repo, append(append([]string{}, args...), "--format=json")...)
		text, _, _ := runCoachCodesignalBaselineRaw(repo, append(append([]string{}, args...), "--format=text")...)
		report := decodeCoachReport(jsonOut)

		ExpectWithOffset(1, exitCode).To(Equal(0), "changed by the strict exclusion (unread route handlers do not fail the strict flag in this release): stdout: %.600s", text)
		ExpectWithOffset(1, hasProjectCoverageDiagnostic(report, "ts_reachability_unresolved_handler_gap")).To(BeTrue(), "%s", text)
		ExpectWithOffset(1, string(text)).NotTo(ContainSubstring("no direct bypass found"), "%s", text)
		ExpectWithOffset(1, string(text)).NotTo(ContainSubstring("no direct layer bypass found"), "%s", text)
	}

	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	DescribeTable("an argument that holds a handler which reaches the data layer",
		func(file string) {
			expectNotEntered(file)
		},
		Entry("route options typed by a type parameter whose constraint has a handler key",
			bypassHandler+genericApp+"export function mount<T extends { handler: Handler }>(opts: T): void {\n  app.get(\"/users\", opts);\n}\nmount({ handler: getUsers });\n"),
		Entry("route options typed object", bypassHandler+typedApp("object")+"const opts: object = { handler: getUsers };\napp.get(\"/users\", opts);\n"),
		Entry("route options typed {}", bypassHandler+typedApp("{}")+"const opts: {} = { handler: getUsers };\napp.get(\"/users\", opts);\n"),
		Entry("an HTTP client config typed by a type parameter whose constraint has a function member",
			bypassHandler+genericApi+"export function send<T extends { f: Handler }>(config: T): void {\n  api.post(\"/users\", { a: 1 }, config);\n}\nsend({ f: getUsers });\n"),
		Entry("an HTTP client config typed by an unconstrained type parameter",
			bypassHandler+genericApi+"export function send<T>(config: T): void {\n  api.post(\"/users\", { a: 1 }, config);\n}\nsend({ f: getUsers });\n"),
		Entry("an HTTP client config typed by a type parameter constrained to object",
			bypassHandler+genericApi+"export function send<T extends object>(config: T): void {\n  api.post(\"/users\", { a: 1 }, config);\n}\nsend({ f: getUsers });\n"),
		Entry("an HTTP client config read through an indexed type parameter",
			bypassHandler+genericApi+"export function send<T extends { c: { f: Handler } }, K extends keyof T>(o: T, k: K): void {\n  api.post(\"/users\", { a: 1 }, o[k]);\n}\nsend({ c: { f: getUsers } }, \"c\");\n"),
		Entry("an HTTP client config typed object", bypassHandler+typedApi("object")+"const config: object = { f: getUsers };\napi.post(\"/users\", { a: 1 }, config);\n"),
		Entry("an HTTP client config typed {}", bypassHandler+typedApi("{}")+"const config: {} = { f: getUsers };\napi.post(\"/users\", { a: 1 }, config);\n"),
		Entry("an HTTP client config typed {} that is the handler itself", bypassHandler+typedApi("{}")+"const config: {} = getUsers;\napi.post(\"/users\", { a: 1 }, config);\n"),
		Entry("an HTTP client data argument typed object", bypassHandler+typedApi("{ timeout: number }")+"const data: object = { f: getUsers };\napi.post(\"/users\", data);\n"),
		Entry("an HTTP client config whose inferred member is a list holding the handler",
			bypassHandler+typedApi("{ hooks: Array<Handler> }")+"const config = { hooks: [getUsers] };\napi.post(\"/users\", { a: 1 }, config);\n"),
		Entry("an HTTP client config whose member typed object holds the handler",
			bypassHandler+typedApi("{ extra: object }")+"const config: { extra: object } = { extra: { f: getUsers } };\napi.post(\"/users\", { a: 1 }, config);\n"),
		Entry("an HTTP client config typed Object", bypassHandler+typedApi("Object")+"const config: Object = { f: getUsers };\napi.post(\"/users\", { a: 1 }, config);\n"),
		Entry("an HTTP client config typed Partial of a type parameter",
			bypassHandler+genericApi+"export function send<T extends { f: Handler }>(config: Partial<T>): void {\n  api.post(\"/users\", { a: 1 }, config);\n}\nsend({ f: getUsers });\n"),
	)

	DescribeTable("an argument whose type is closed data, which is still not entered",
		func(file string) {
			expectNotEntered(file)
		},
		Entry("a nested object of data", declaredConfig("", "{ meta: { x: number; y: string } }")),
		Entry("an intersection of data types", declaredConfig("", "{ a: number } & { b: string }")),
		Entry("a recursive type of data", declaredConfig("interface Rec {\n  next?: Rec;\n  v: number;\n}\n", "Rec")),
		Entry("a class instance of data", declaredConfig("class Cfg {\n  timeout = 5;\n}\n", "Cfg")),
		Entry("string, number and boolean members", declaredConfig("", "{ timeout: number; name: string; on: boolean }")),
		Entry("an enum member", declaredConfig("enum E {\n  A,\n  B,\n}\n", "{ e: E }")),
		Entry("a symbol member", declaredConfig("", "{ s: symbol }")),
		Entry("a never member", declaredConfig("", "{ n: never }")),
		Entry("a class instance with only a getter", declaredConfig("class G {\n  get t(): number {\n    return 1;\n  }\n}\n", "G")),
	)
})
