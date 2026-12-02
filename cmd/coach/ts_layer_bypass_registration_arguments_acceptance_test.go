package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// A route registration can carry its handler in any argument after the path, and the search enters each one it can name or says
// it did not. A handler that sits behind middleware, inside an array, or in a route-options object is searched, and a value the
// search cannot enumerate (an array held in a variable) is counted as a route handler it did not search, never read as clean
// (#1136, Key B).
var _ = Describe("The bypass search enters every handler a route registration carries, or counts it as not searched", Label("ts-project-backend"), func() {
	const oneHandler = "at least 1 route handler was not searched (the search does not enter it)"

	const prismaHead = "import { PrismaClient } from \"@prisma/client\";\n\nconst prisma = new PrismaClient();\n\n"
	const bypassHandler = "export async function getUsers(req: unknown, res: unknown): Promise<void> {\n  const users = await prisma.user.findMany();\n  console.log(users, req, res);\n}\n"
	const middleware = "export function auth(req: unknown, res: unknown, next: () => void): void {\n  next();\n}\n"

	const tsHandlerBehindMiddlewareFile = prismaHead + "interface App {\n  get(path: string, ...handlers: Array<(req: unknown, res: unknown, next: () => void) => void>): void;\n}\ndeclare const app: App;\n\n" + middleware + bypassHandler + "app.get(\"/users\", auth, getUsers);\n"
	const tsHandlerInArrayAloneFile = prismaHead + "interface App {\n  get(path: string, ...handlers: unknown[]): void;\n}\ndeclare const app: App;\n\n" + middleware + bypassHandler + "app.get(\"/users\", [auth, getUsers]);\n"
	const tsHandlerInOptionsAloneFile = prismaHead + "interface Fastify {\n  get(path: string, options: { schema?: object; handler: (req: unknown, res: unknown) => void }): void;\n}\ndeclare const fastify: Fastify;\n\n" + bypassHandler + "fastify.get(\"/users\", { schema: {}, handler: getUsers });\n"
	const tsHandlerShorthandFile = prismaHead + "interface Fastify {\n  get(path: string, options: { schema?: object; handler: (req: unknown, res: unknown) => void }): void;\n}\ndeclare const fastify: Fastify;\ndeclare const schema: object;\n\nexport async function handler(req: unknown, res: unknown): Promise<void> {\n  const users = await prisma.user.findMany();\n  console.log(users, req, res);\n}\nfastify.get(\"/users\", { schema, handler });\n"
	const tsArrayHeldInVariableFile = prismaHead + "interface App {\n  get(path: string, ...handlers: unknown[]): void;\n}\ndeclare const app: App;\n\n" + middleware + bypassHandler + "const chain = [auth, getUsers];\napp.get(\"/users\", chain);\n"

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
	)

	It("counts an array held in a variable as a route handler the search did not enter, and makes no all-clear claim", func() {
		repo := boundedBypassRepo(map[string]string{"pkg/handlers/users.ts": tsArrayHeldInVariableFile})

		text, _, bypass, exitCode := scan(repo)

		Expect(exitCode).To(Equal(3), "stdout: %.600s", text)
		Expect(bypass).To(Equal("incomplete"))
		Expect(firstScreenOf(string(text))).To(ContainSubstring(oneHandler))
		Expect(string(text)).NotTo(ContainSubstring("no direct bypass found"), "%s", text)
	})
})
