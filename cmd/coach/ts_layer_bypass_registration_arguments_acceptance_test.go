package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// A route registration can carry its handler in any argument after the path, and the search enters each one it can name: a
// handler behind middleware, in an array literal or a constant that holds one, or in a route-options object (#1136, Key B). A
// handler it cannot name is counted as a route handler it did not search (ts_layer_bypass_unsearched_handlers_acceptance_test.go).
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

	DescribeTable("a handler the registration names is searched, wherever its argument sits",
		func(file string) {
			repo := boundedBypassRepo(map[string]string{"pkg/handlers/users.ts": file})

			text, ruleIDs, bypass, _ := scan(repo)

			Expect(ruleIDs).To(HaveKey("architecture.layer_bypass"), "the handler calls the data layer directly: %.600s", text)
			Expect(bypass).NotTo(BeEmpty())
			Expect(string(text)).NotTo(ContainSubstring("no direct bypass found"), "%s", text)
		},
		Entry("a handler after middleware that is itself a function", tsHandlerBehindMiddlewareFile),
		Entry("a handler in an array with nothing after it", tsHandlerInArrayAloneFile),
		Entry("a handler in a route-options object with nothing after it", tsHandlerInOptionsAloneFile),
		Entry("a handler in route options as a shorthand property", tsHandlerShorthandFile),
		Entry("a Fastify hook and the handler, both named", tsHookAndHandlerFile),
	)

	DescribeTable("a handler position the search cannot enter is counted as not searched, never read as clean",
		func(file string) {
			repo := boundedBypassRepo(map[string]string{"pkg/handlers/users.ts": file})

			text, _, bypass, exitCode := scan(repo)

			Expect(exitCode).To(Equal(3), "stdout: %.600s", text)
			Expect(bypass).To(Equal("incomplete"))
			Expect(firstScreenOf(string(text))).To(ContainSubstring(oneHandler))
			Expect(string(text)).NotTo(ContainSubstring("no direct bypass found"), "%s", text)
		},
		Entry("an array held in a constant", tsChainConstantFile),
		Entry("an array that is pushed to after it is declared", tsChainPushFile),
		Entry("an array reassigned after it is declared", tsChainReassignedFile),
		Entry("an array spread into the call", tsChainSpreadFile),
		Entry("an array a call returns", tsChainFromCallFile),
		Entry("an array from an import that does not resolve", tsChainFromUnresolvedImportFile),
		Entry("a handler cast to any", tsHandlerCastToAnyFile),
		Entry("a handler declared any", tsHandlerDeclaredAnyFile),
		Entry("a handler declared any, inside an array", tsHandlerAnyInArrayFile),
		Entry("an inline handler in route options typed any", tsInlineHandlerInAnyOptionsFile),
		Entry("an inline handler in route options typed Record", tsInlineHandlerInRecordOptionsFile),
	)
})
