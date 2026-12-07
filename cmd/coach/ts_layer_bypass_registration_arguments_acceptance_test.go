package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// Every argument after the path is a handler: a name that resolves to a function declaration, or an array literal of them
// written at the call, is searched. Anything else, an options object of any type included, is a route handler that was not
// searched (ts_layer_bypass_unsearched_handlers_acceptance_test.go), as on main (#1136).
var _ = Describe("The bypass search enters every handler a route registration carries, or counts it as not searched", Label("ts-project-backend"), func() {
	const oneHandler = "at least 1 route handler was not searched (the search does not enter it)"

	const prismaHead = "import { PrismaClient } from \"@prisma/client\";\n\nconst prisma = new PrismaClient();\n\n"
	const bypassHandler = "export async function getUsers(req: unknown, res: unknown): Promise<void> {\n  const users = await prisma.user.findMany();\n  console.log(users, req, res);\n}\n"
	const middleware = "export function auth(req: unknown, res: unknown, next: () => void): void {\n  next();\n}\n"

	const tsHandlerBehindMiddlewareFile = prismaHead + "interface App {\n  get(path: string, ...handlers: Array<(req: unknown, res: unknown, next: () => void) => void>): void;\n}\ndeclare const app: App;\n\n" + middleware + bypassHandler + "app.get(\"/users\", auth, getUsers);\n"
	const tsHandlerInArrayAloneFile = prismaHead + "interface App {\n  get(path: string, ...handlers: unknown[]): void;\n}\ndeclare const app: App;\n\n" + middleware + bypassHandler + "app.get(\"/users\", [auth, getUsers]);\n"
	const tsHandlerInOptionsAloneFile = prismaHead + "interface Fastify {\n  get(path: string, options: { schema?: object; handler: (req: unknown, res: unknown) => void }): void;\n}\ndeclare const fastify: Fastify;\n\n" + bypassHandler + "fastify.get(\"/users\", { schema: {}, handler: getUsers });\n"
	const tsHandlerShorthandFile = prismaHead + "interface Fastify {\n  get(path: string, options: { schema?: object; handler: (req: unknown, res: unknown) => void }): void;\n}\ndeclare const fastify: Fastify;\ndeclare const schema: object;\n\nexport async function handler(req: unknown, res: unknown): Promise<void> {\n  const users = await prisma.user.findMany();\n  console.log(users, req, res);\n}\nfastify.get(\"/users\", { schema, handler });\n"
	const handlerArrayApp = "interface App {\n  get(path: string, ...handlers: Array<(req: unknown, res: unknown, next: () => void) => void>): void;\n}\ndeclare const app: App;\n\n"
	const hookedOptionsApp = "interface Fastify {\n  get(path: string, options: { schema?: object; preHandler?: (req: unknown, res: unknown) => void; handler: (req: unknown, res: unknown) => void }): void;\n}\ndeclare const fastify: Fastify;\n\n"
	const tsHookAndHandlerFile = prismaHead + hookedOptionsApp + bypassHandler + "export function ok(req: unknown, res: unknown): void {\n  console.log(req, res);\n}\nfastify.get(\"/users\", { preHandler: getUsers, handler: ok });\n"
	const tsChainConstantFile = prismaHead + handlerArrayApp + middleware + bypassHandler + "const chain = [auth, getUsers];\napp.get(\"/users\", chain);\n"
	const tsChainPushFile = prismaHead + handlerArrayApp + middleware + bypassHandler + "const chain = [auth];\nchain.push(getUsers);\napp.get(\"/users\", chain);\n"
	const tsChainReassignedFile = prismaHead + handlerArrayApp + middleware + bypassHandler + "let chain = [auth];\nchain = [auth, getUsers];\napp.get(\"/users\", chain);\n"
	const tsChainSpreadFile = prismaHead + handlerArrayApp + middleware + bypassHandler + "const chain = [auth, getUsers];\napp.get(\"/users\", ...chain);\n"
	const tsChainFromCallFile = prismaHead + handlerArrayApp + middleware + bypassHandler + "declare function buildChain(): any;\n\nconst chain = buildChain();\napp.get(\"/users\", chain);\n"
	const tsChainFromUnresolvedImportFile = prismaHead + handlerArrayApp + middleware + bypassHandler + "import { chain } from \"./not-there\";\n\napp.get(\"/users\", chain);\n"
	const tsHandlerCastToAnyFile = prismaHead + handlerArrayApp + middleware + bypassHandler + "app.get(\"/users\", getUsers as any);\n"
	const tsHandlerDeclaredAnyFile = prismaHead + handlerArrayApp + bypassHandler + "declare const legacy: any;\n\napp.get(\"/users\", legacy);\n"
	const tsHandlerAnyInArrayFile = prismaHead + handlerArrayApp + bypassHandler + "declare const legacy: any;\n\napp.get(\"/users\", [legacy]);\n"
	const inlineOptionsHandler = "{\n  handler: async (req: unknown, res: unknown) => {\n    const users = await prisma.user.findMany();\n    console.log(users, req, res);\n  },\n}"
	const tsInlineHandlerInAnyOptionsFile = prismaHead + "interface Fastify {\n  get(path: string, options: any): void;\n}\ndeclare const fastify: Fastify;\n\nfastify.get(\"/users\", " + inlineOptionsHandler + ");\n"
	const tsInlineHandlerInRecordOptionsFile = prismaHead + "interface Fastify {\n  get(path: string, options: Record<string, unknown>): void;\n}\ndeclare const fastify: Fastify;\n\nfastify.get(\"/users\", " + inlineOptionsHandler + ");\n"

	const unknownRestApp = "interface App {\n  get(path: string, ...handlers: unknown[]): void;\n}\ndeclare const app: App;\n\n"
	const aliasedRestApp = "type Handler = (req: unknown, res: unknown, next: () => void) => void;\ntype Handlers = Handler[];\ninterface App {\n  get(path: string, ...handlers: Handlers): void;\n}\ndeclare const app: App;\n\n"
	const tsAnyHandlerIntoUnknownRestFile = prismaHead + unknownRestApp + bypassHandler + "const h: any = getUsers;\napp.get(\"/users\", h);\n"
	const tsCastToAnyIntoAliasedRestFile = prismaHead + aliasedRestApp + bypassHandler + "app.get(\"/users\", getUsers as any);\n"
	const tsSpreadIntoAliasedRestFile = prismaHead + aliasedRestApp + middleware + bypassHandler + "const chain: Handlers = [auth, getUsers];\napp.get(\"/users\", ...chain);\n"
	const okHandler = "export function ok(req: unknown, res: unknown): void {\n  console.log(req, res);\n}\n"
	const tsSpreadInRouteOptionsFile = prismaHead + hookedOptionsApp + bypassHandler + okHandler + "const base = { preHandler: getUsers };\nfastify.get(\"/users\", { ...base, handler: ok });\n"
	const errorHandlerApp = "interface Fastify {\n  get(path: string, options: { errorHandler?: (req: unknown, res: unknown) => void; handler: (req: unknown, res: unknown) => void }): void;\n}\ndeclare const fastify: Fastify;\n\n"
	const tsErrorHandlerOptionFile = prismaHead + errorHandlerApp + bypassHandler + okHandler + "fastify.get(\"/users\", { errorHandler: getUsers, handler: ok });\n"
	const tsTemplatePathFile = prismaHead + handlerArrayApp + bypassHandler + "app.get(`/users`, getUsers);\n"
	const tsTemplatePathWithSubstitutionFile = prismaHead + handlerArrayApp + bypassHandler + "const id = 1;\napp.get(`/users/${id}`, getUsers);\n"
	const tsClientHookNamedOptionFile = "interface Client {\n  get(url: string, options?: { timeout?: number }): void;\n}\ndeclare const client: Client;\n\nclient.get(\"/x\", { onResponse: () => 1 });\n"

	const fastifyOptionsObjectApp = "interface Fastify {\n  get(path: string, options: object): void;\n}\ndeclare const fastify: Fastify;\n\n"
	const fastifyEmptyOptionsApp = "interface Fastify {\n  get(path: string, options: {}): void;\n}\ndeclare const fastify: Fastify;\n\n"
	const fastifyUnionOptionsApp = "type Handler = (req: unknown, res: unknown) => void;\ninterface Fastify {\n  get(path: string, options: { handler: Handler } | { preHandler: Handler; handler: Handler }): void;\n}\ndeclare const fastify: Fastify;\n\n"
	const fastifyStringUnionOptionsApp = "type Handler = (req: unknown, res: unknown) => void;\ninterface Fastify {\n  get(path: string, options: string | { preHandler?: Handler; handler: Handler }): void;\n}\ndeclare const fastify: Fastify;\n\n"
	const fastifyThreeArgApp = "type Handler = (req: unknown, res: unknown) => void;\ninterface Fastify {\n  get(path: string, options: { schema?: object; preHandler?: Handler }, handler: Handler): void;\n}\ndeclare const fastify: Fastify;\n\n"
	const fastifyClosedOptionsApp = "interface Fastify {\n  get(path: string, options: { schema?: object }): void;\n}\ndeclare const fastify: Fastify;\n\n"
	const tsHandlerInClosedOptionsFile = prismaHead + fastifyClosedOptionsApp + bypassHandler + "fastify.get(\"/users\", { handler: getUsers });\n"
	const tsHandlerIntoObjectOptionsFile = prismaHead + fastifyOptionsObjectApp + bypassHandler + "fastify.get(\"/users\", { handler: getUsers });\n"
	const tsHandlerIntoEmptyOptionsFile = prismaHead + fastifyEmptyOptionsApp + bypassHandler + "fastify.get(\"/users\", { handler: getUsers });\n"
	const fastifyErrorHandlerUnionApp = "type Handler = (req: unknown, res: unknown) => void;\ninterface Fastify {\n  get(path: string, options: { handler: Handler } | { errorHandler: Handler; handler: Handler }): void;\n}\ndeclare const fastify: Fastify;\n\n"
	const tsErrorHandlerInUnionOptionsFile = prismaHead + fastifyErrorHandlerUnionApp + bypassHandler + okHandler + "fastify.get(\"/users\", { errorHandler: getUsers, handler: ok });\n"
	const tsHookInUnionOptionsFile = prismaHead + fastifyUnionOptionsApp + bypassHandler + okHandler + "fastify.get(\"/users\", { preHandler: getUsers, handler: ok });\n"
	const tsHookInStringUnionOptionsFile = prismaHead + fastifyStringUnionOptionsApp + bypassHandler + okHandler + "fastify.get(\"/users\", { preHandler: getUsers, handler: ok });\n"
	const tsStringKeyHookFile = prismaHead + hookedOptionsApp + bypassHandler + okHandler + "fastify.get(\"/users\", { \"preHandler\": getUsers, handler: ok });\n"
	const tsLoneSpreadInThreeArgFile = prismaHead + fastifyThreeArgApp + bypassHandler + okHandler + "const base = { preHandler: getUsers };\nfastify.get(\"/users\", { ...base }, ok);\n"
	const tsSpreadWithSchemaInThreeArgFile = prismaHead + fastifyThreeArgApp + bypassHandler + okHandler + "const base = { preHandler: getUsers };\nfastify.get(\"/users\", { ...base, schema: {} }, ok);\n"
	const tsUnknownTypedHandlerIntoUnknownRestFile = prismaHead + unknownRestApp + bypassHandler + "const h: unknown = getUsers;\napp.get(\"/users\", h);\n"

	const fastifyIntersectionApp = "type Handler = (req: unknown, res: unknown) => void;\ninterface Fastify {\n  get(path: string, options: { schema?: object } & { preHandler?: Handler; handler: Handler }): void;\n}\ndeclare const fastify: Fastify;\n\n"
	const fastifyIntersectionThreeArgApp = "type Handler = (req: unknown, res: unknown) => void;\ninterface Fastify {\n  get(path: string, options: { schema?: object } & { preHandler?: Handler }, handler: Handler): void;\n}\ndeclare const fastify: Fastify;\n\n"
	const tsHookInIntersectionOptionsFile = prismaHead + fastifyIntersectionApp + bypassHandler + okHandler + "fastify.get(\"/users\", { preHandler: getUsers, handler: ok });\n"
	const tsLoneSpreadInIntersectionThreeArgFile = prismaHead + fastifyIntersectionThreeArgApp + bypassHandler + okHandler + "const base = { preHandler: getUsers };\nfastify.get(\"/users\", { ...base }, ok);\n"
	const fastifyEmptyOptionsApp2 = "interface Fastify {\n  get(path: string, options: {}): void;\n}\ndeclare const fastify: Fastify;\n\n"
	const tsHookAndHandlerIntoEmptyOptionsFile = prismaHead + fastifyEmptyOptionsApp2 + bypassHandler + okHandler + "fastify.get(\"/users\", { preHandler: getUsers, handler: ok });\n"
	const fastifyHandlerIndexApp = "type Handler = (req: unknown, res: unknown) => void;\ninterface Fastify {\n  get(path: string, options: { [key: string]: Handler }): void;\n}\ndeclare const fastify: Fastify;\n\n"
	const tsLoneSpreadIntoHandlerIndexFile = prismaHead + fastifyHandlerIndexApp + bypassHandler + "const base = { preHandler: getUsers };\nfastify.get(\"/users\", { ...base });\n"
	const genericCarrierApp = "type Handler = (req: unknown, res: unknown) => void;\ninterface Fastify {\n  get<T extends { preHandler?: Handler }>(path: string, options: T, handler: Handler): void;\n}\ndeclare const fastify: Fastify;\n\n"
	const tsLoneSpreadIntoGenericCarrierFile = prismaHead + genericCarrierApp + bypassHandler + okHandler + "const base = { preHandler: getUsers };\nfastify.get(\"/users\", { ...base }, ok);\n"
	const tsSpreadOfTypedObjectFile = prismaHead + fastifyThreeArgApp + bypassHandler + okHandler + "const base: { preHandler: (req: unknown, res: unknown) => void } = { preHandler: getUsers };\nfastify.get(\"/users\", { ...base }, ok);\n"
	clientFile := func(bodyType, call string) string {
		return "interface Api {\n  post(path: string, body: " + bodyType + "): void;\n  patch(path: string, body: " + bodyType + "): void;\n}\ndeclare const api: Api;\ndeclare const user: { name: string };\n\n" + call + "\n"
	}
	const axiosShapedApp = "interface Axios {\n  post<T = any, D = any>(url: string, data?: D): Promise<T>;\n}\ndeclare const axios: Axios;\ndeclare const req: { body: { name: string } };\n\n"

	scan := func(repo string) (text []byte, ruleIDs map[string]bool, bypass string, exitCode int) {
		args := []string{"--project-config", "project.json", "--project-language", "typescript", "--fail-on-incomplete-coverage"}
		jsonOut, _, exitCode := runCoachCodesignalBaselineRaw(repo, append(append([]string{}, args...), "--format=json")...)
		text, _, _ = runCoachCodesignalBaselineRaw(repo, append(append([]string{}, args...), "--format=text")...)
		report := decodeCoachReport(jsonOut)
		return text, projectChangeRuleIDs(report.ProjectChanges), report.ProjectProvenance.Head.Coverage.Bypass, exitCode
	}

	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	DescribeTable("a handler the registration names as an argument, or in an array written at the call, is searched",
		func(file string) {
			repo := boundedBypassRepo(map[string]string{"pkg/handlers/users.ts": file})

			text, ruleIDs, bypass, _ := scan(repo)

			Expect(ruleIDs).To(HaveKey("architecture.layer_bypass"), "the handler calls the data layer directly: %.600s", text)
			Expect(bypass).NotTo(BeEmpty())
			Expect(string(text)).NotTo(ContainSubstring("no direct bypass found"), "%s", text)
		},
		Entry("a handler after middleware that is itself a function", tsHandlerBehindMiddlewareFile),
		Entry("a handler in an array with nothing after it", tsHandlerInArrayAloneFile),
		Entry("a path written as a template literal", tsTemplatePathFile),
		Entry("a path written as a template literal with a substitution", tsTemplatePathWithSubstitutionFile),
	)

	DescribeTable("a handler position the search cannot enter, including a route-options object, is counted as not searched, never read as clean",
		func(file string) {
			repo := boundedBypassRepo(map[string]string{"pkg/handlers/users.ts": file})

			text, _, bypass, exitCode := scan(repo)

			Expect(exitCode).To(Equal(0), "changed by the strict exclusion (unread route handlers do not fail the strict flag in this release): stdout: %.600s", text)
			Expect(bypass).To(Equal("incomplete"))
			Expect(firstScreenOf(string(text))).To(ContainSubstring(oneHandler))
			Expect(string(text)).NotTo(ContainSubstring("no direct bypass found"), "%s", text)
		},
		Entry("a handler in a route-options object with nothing after it", tsHandlerInOptionsAloneFile),
		Entry("a handler in route options as a shorthand property", tsHandlerShorthandFile),
		Entry("a Fastify hook and the handler, both named", tsHookAndHandlerFile),
		Entry("a Fastify errorHandler and the handler, both named", tsErrorHandlerOptionFile),
		Entry("a handler in route options typed object", tsHandlerIntoObjectOptionsFile),
		Entry("a handler in route options whose type declares only a schema", tsHandlerInClosedOptionsFile),
		Entry("a handler in route options typed {}", tsHandlerIntoEmptyOptionsFile),
		Entry("a hook in route options typed as a union of option types", tsHookInUnionOptionsFile),
		Entry("an errorHandler in route options typed as a union of option types", tsErrorHandlerInUnionOptionsFile),
		Entry("a hook in route options typed string or an options type", tsHookInStringUnionOptionsFile),
		Entry("a hook written as a string-literal key", tsStringKeyHookFile),
		Entry("a hook and a handler in route options typed as an intersection", tsHookInIntersectionOptionsFile),
		Entry("a hook and a handler in route options typed {}", tsHookAndHandlerIntoEmptyOptionsFile),
		Entry("an array held in a constant", tsChainConstantFile),
		Entry("an array that is pushed to after it is declared", tsChainPushFile),
		Entry("an array reassigned after it is declared", tsChainReassignedFile),
		Entry("an array spread into the call", tsChainSpreadFile),
		Entry("an array a call returns", tsChainFromCallFile),
		Entry("a handler cast to any", tsHandlerCastToAnyFile),
		Entry("a handler declared any", tsHandlerDeclaredAnyFile),
		Entry("a handler declared any, inside an array", tsHandlerAnyInArrayFile),
		Entry("an inline handler in route options typed any", tsInlineHandlerInAnyOptionsFile),
		Entry("an inline handler in route options typed Record", tsInlineHandlerInRecordOptionsFile),
		Entry("an any-typed handler into a rest parameter typed unknown", tsAnyHandlerIntoUnknownRestFile),
		Entry("a handler cast to any into a rest parameter written as an alias", tsCastToAnyIntoAliasedRestFile),
		Entry("an array spread into a rest parameter written as an alias", tsSpreadIntoAliasedRestFile),
		Entry("an unknown-typed handler into a rest parameter typed unknown", tsUnknownTypedHandlerIntoUnknownRestFile),
	)

	It("an array from an import that does not resolve is not searched and fails the strict flag, because the unestablished import is on the handler search path", func() {
		repo := boundedBypassRepo(map[string]string{"pkg/handlers/users.ts": tsChainFromUnresolvedImportFile})

		text, _, bypass, exitCode := scan(repo)

		Expect(exitCode).To(Equal(3), "ts_reachability_unestablished_import_gap is an incompleteness cause the strict flag fails on (#1260): stdout: %.600s", text)
		Expect(bypass).To(Equal("incomplete"))
		Expect(string(text)).To(ContainSubstring("ts_reachability_unestablished_import_gap"))
		Expect(string(text)).To(ContainSubstring(`a static import of "./not-there" in pkg/handlers/users.ts`), "%s", text)
		Expect(string(text)).To(ContainSubstring("route handlers reachable through that import were not searched"))
		Expect(string(text)).NotTo(ContainSubstring("no direct bypass found"), "%s", text)
	})

	It("reads a hook-named function in an HTTP client's options as an unsearched handler, as main does", func() {
		repo := boundedBypassRepo(map[string]string{"pkg/handlers/client.ts": tsClientHookNamedOptionFile, "pkg/handlers/health.ts": tsEnteredHealthRouteFile})

		text, _, bypass, exitCode := scan(repo)

		Expect(exitCode).To(Equal(0), "changed by the strict exclusion (unread route handlers do not fail the strict flag in this release): stdout: %.600s", text)
		Expect(bypass).To(Equal("incomplete"))
		Expect(firstScreenOf(string(text))).To(ContainSubstring(oneHandler), "%s", text)
		Expect(string(text)).NotTo(ContainSubstring("route options were not followed"), "%s", text)
		Expect(string(text)).NotTo(ContainSubstring("no direct bypass found"), "%s", text)
	})

	DescribeTable("an object at a route-shaped call reads as an unsearched handler, as on main, whatever it holds and whatever the parameter type that takes it",
		func(file string) {
			repo := boundedBypassRepo(map[string]string{"pkg/handlers/client.ts": file, "pkg/handlers/health.ts": tsEnteredHealthRouteFile})

			text, _, bypass, exitCode := scan(repo)

			Expect(exitCode).To(Equal(0), "changed by the strict exclusion (unread route handlers do not fail the strict flag in this release): stdout: %.600s", text)
			Expect(bypass).To(Equal("incomplete"))
			Expect(firstScreenOf(string(text))).To(ContainSubstring(oneHandler), "%s", text)
			Expect(string(text)).NotTo(ContainSubstring("route options were not followed"), "%s", text)
			Expect(string(text)).NotTo(ContainSubstring("no direct bypass found"), "%s", text)
			Expect(string(text)).NotTo(ContainSubstring("no direct layer bypass found"), "%s", text)
		},
		Entry("a handler key holding a name rather than a function", clientFile("object", "api.post(\"/users\", { handler: \"name\" });")),
		Entry("a spread into a body typed Record<string, unknown>", clientFile("Record<string, unknown>", "api.post(\"/users\", { ...user });")),
		Entry("a spread into a body typed object", clientFile("object", "api.post(\"/users\", { ...user });")),
		Entry("a spread into a body typed unknown", clientFile("unknown", "api.post(\"/users\", { ...user });")),
		Entry("a spread into a body typed any", clientFile("any", "api.post(\"/users\", { ...user });")),
		Entry("a spread into an axios-shaped generic body", axiosShapedApp+"axios.post(\"/users\", { ...req.body });\n"),
		Entry("a hook-named key in a body typed object", clientFile("object", "api.patch(\"/users/1\", { name: \"x\", onError: () => 1 });")),
		Entry("a spread into a closed body type", clientFile("{ name?: string }", "api.post(\"/users\", { ...user });")),
		Entry("a spread into route options typed as an index signature of handlers", prismaHead+fastifyHandlerIndexApp+bypassHandler+"const base = { preHandler: getUsers };\nfastify.get(\"/users\", { ...base });\n"),
		Entry("a hook-named key into a body typed as a generic parameter constrained to object", "interface Api {\n  patch<D extends object>(path: string, body: D): void;\n}\ndeclare const api: Api;\n\napi.patch(\"/users/1\", { name: \"x\", onError: () => 1 });\n"),
	)

	DescribeTable("a spread inside a positively declared carrier is an unsearched handler at that call, as on main: the search says so and exits 3 under the strict flag",
		func(file string) {
			repo := boundedBypassRepo(map[string]string{"pkg/handlers/users.ts": file})

			text, _, bypass, exitCode := scan(repo)

			Expect(exitCode).To(Equal(0), "changed by the strict exclusion (unread route handlers do not fail the strict flag in this release): stdout: %.600s", text)
			Expect(bypass).To(Equal("incomplete"))
			Expect(firstScreenOf(string(text))).To(ContainSubstring(oneHandler), "%s", text)
			Expect(string(text)).NotTo(ContainSubstring("route options were not followed"), "%s", text)
			Expect(string(text)).NotTo(ContainSubstring("no direct bypass found"), "%s", text)
		},
		Entry("a spread beside a hook and a handler", tsSpreadInRouteOptionsFile),
		Entry("a lone spread as the options of a handler's route", tsLoneSpreadInThreeArgFile),
		Entry("a spread beside a schema as the options of a handler's route", tsSpreadWithSchemaInThreeArgFile),
		Entry("a lone spread in route options typed as an intersection that declares a hook", tsLoneSpreadInIntersectionThreeArgFile),
		Entry("a lone spread into options typed as a generic parameter with a carrier constraint", tsLoneSpreadIntoGenericCarrierFile),
		Entry("a spread of an object typed to declare the hook", tsSpreadOfTypedObjectFile),
	)
})
