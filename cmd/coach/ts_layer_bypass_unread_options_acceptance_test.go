package main

import (
	"fmt"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func scanBypassRepo(repo string) (text []byte, ruleIDs map[string]bool, bypass string, exitCode int) {
	args := []string{"--project-config", "project.json", "--project-language", "typescript", "--fail-on-incomplete-coverage"}
	jsonOut, _, exitCode := runCoachCodesignalBaselineRaw(repo, append(append([]string{}, args...), "--format=json")...)
	text, _, _ = runCoachCodesignalBaselineRaw(repo, append(append([]string{}, args...), "--format=text")...)
	report := decodeCoachReport(jsonOut)
	return text, projectChangeRuleIDs(report.ProjectChanges), report.ProjectProvenance.Head.Coverage.Bypass, exitCode
}

// At a route-shaped call the search follows only what it positively reads: a function written in place or named, an array of
// them, a `handler` key holding one, and a hook-named key holding one. Everything else in an options object (a spread, a
// variable, a function under any other key) takes the path main takes for an object argument: an unsearched handler, never an
// all-clear. The declared type of the options decides nothing (#1136, the last pass).
var _ = Describe("The bypass search reads route options only through a literal declaration, and says so when it did not", Label("ts-project-backend"), func() {
	const head = "import { PrismaClient } from \"@prisma/client\";\n\nconst prisma = new PrismaClient();\n\n" +
		"type Handler = (req: unknown, res: unknown) => void;\n" +
		"export async function getUsers(req: unknown, res: unknown): Promise<void> {\n  const users = await prisma.user.findMany();\n  console.log(users, req, res);\n}\n" +
		"export function ok(req: unknown, res: unknown): void {\n  console.log(req, res);\n}\n"
	const base = "const base = { preHandler: getUsers };\n"
	const oneHandler = "at least 1 route handler was not searched (the search does not enter it)"

	const genericRouterApp = "interface Router<O> {\n  get(path: string, opts: O, handler: Handler): void;\n}\ndeclare const r: Router<{ preHandler?: Handler }>;\n\n"
	const defaultedGenericApp = "interface Router {\n  get<O = { preHandler?: Handler }>(path: string, opts: O, handler: Handler): void;\n}\ndeclare const r: Router;\n\n"
	const indexTwoArgApp = "interface Router {\n  get(path: string, opts: { [key: string]: Handler }): void;\n}\ndeclare const r: Router;\n\n"
	const indexThreeArgApp = "interface Router {\n  get(path: string, opts: { [key: string]: Handler }, handler: Handler): void;\n}\ndeclare const r: Router;\n\n"
	const mappedTwoArgApp = "type Opts = { preHandler: Handler; handler: Handler };\ninterface Router {\n  get(path: string, opts: Partial<Opts>): void;\n}\ndeclare const r: Router;\n\n"
	const inlinePartialTwoArgApp = "interface Router {\n  get(path: string, opts: Partial<{ preHandler: Handler; handler: Handler }>): void;\n}\ndeclare const r: Router;\n\n"
	const pickTwoArgApp = "type Opts = { preHandler: Handler; handler: Handler };\ninterface Router {\n  get(path: string, opts: Pick<Opts, \"preHandler\">): void;\n}\ndeclare const r: Router;\n\n"
	const unresolvedTypeApp = "interface Router {\n  get(path: string, opts: SomeUnknownType): void;\n}\ndeclare const r: Router;\n\n"
	const mappedThreeArgApp = "interface Router {\n  get(path: string, opts: Partial<{ preHandler: Handler; schema: object }>, handler: Handler): void;\n}\ndeclare const r: Router;\n\n"
	const intersectionApp = "interface Router {\n  get(path: string, opts: { schema?: object } & { preHandler?: Handler }, handler: Handler): void;\n}\ndeclare const r: Router;\n\n"
	const constrainedGenericApp = "interface Router {\n  get<T extends { preHandler?: Handler }>(path: string, opts: T, handler: Handler): void;\n}\ndeclare const r: Router;\n\n"
	const aliasApp = "type Opts = { preHandler?: Handler };\ninterface Router {\n  get(path: string, opts: Opts, handler: Handler): void;\n}\ndeclare const r: Router;\n\n"
	const literalApp = "interface Router {\n  get(path: string, opts: { schema?: object; preHandler?: Handler }, handler: Handler): void;\n}\ndeclare const r: Router;\n\n"
	const objectApp = "interface Router {\n  get(path: string, opts: object): void;\n}\ndeclare const r: Router;\n\n"
	const aliasedGetApp = "type Get<O> = (path: string, options: O, handler: Handler) => void;\ninterface App {\n  get: Get<{ preHandler?: Handler }>;\n}\ndeclare const r: App;\n\n"
	const genericAppApp = "interface App<O> {\n  get(path: string, options: O, handler: Handler): void;\n}\ndeclare const r: App<{ preHandler?: Handler }>;\n\n"
	const helperHandler = "function helper(): void {\n  console.log(1);\n}\nexport function viaHelper(req: unknown, res: unknown): void {\n  helper();\n  console.log(req, res);\n}\n"

	scan := scanBypassRepo

	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	DescribeTable("an option the search does not positively follow reads as an unsearched handler, as on main: exit 3 under the flag, and never an all-clear",
		func(file string) {
			repo := boundedBypassRepo(map[string]string{"pkg/handlers/users.ts": file})

			text, _, bypass, exitCode := scan(repo)

			Expect(exitCode).To(Equal(3), "stdout: %.600s", text)
			Expect(bypass).To(Equal("incomplete"))
			Expect(firstScreenOf(string(text))).To(ContainSubstring(oneHandler), "%s", text)
			Expect(string(text)).NotTo(ContainSubstring("route options were not followed"), "%s", text)
			Expect(string(text)).NotTo(ContainSubstring("no direct bypass found"), "%s", text)
			Expect(string(text)).NotTo(ContainSubstring("no direct layer bypass found"), "%s", text)
		},
		Entry("G2: a lone spread through the same generic", head+genericRouterApp+base+"r.get(\"/users\", { ...base }, ok);\n"),
		Entry("E5: a hook function alone, into options typed any", "interface Api {\n  post(path: string, body: any): void;\n}\ndeclare const api: Api;\n\napi.post(\"/users\", { preHandler: () => 1 });\n"),
		Entry("E6: a hook function alone, into options typed object", "interface Api {\n  post(path: string, body: object): void;\n}\ndeclare const api: Api;\n\napi.post(\"/users\", { preHandler: () => 1 });\n"),
		Entry("E7: a hook function alone, into options typed {}", "interface Api {\n  post(path: string, body: {}): void;\n}\ndeclare const api: Api;\n\napi.post(\"/users\", { preHandler: () => 1 });\n"),
		Entry("E8: a hook function alone, into options typed unknown", "interface Api {\n  post(path: string, body: unknown): void;\n}\ndeclare const api: Api;\n\napi.post(\"/users\", { preHandler: () => 1 });\n"),
		Entry("I2: a lone spread into options typed as an index signature of handlers", head+indexTwoArgApp+base+"r.get(\"/users\", { ...base });\n"),
		Entry("G6h: a lone spread into a two-argument mapped type", head+mappedTwoArgApp+base+"r.get(\"/users\", { ...base });\n"),
		Entry("P14: a lone spread into options typed object", head+objectApp+base+"r.get(\"/users\", { ...base });\n"),
		Entry("K8: a body type that lists a hook, with an inline function", "interface Body {\n  onError?: () => void;\n}\ninterface Api {\n  post(path: string, body: Body): void;\n}\ndeclare const api: Api;\n\napi.post(\"/users\", { onError: () => 1 });\n"),
		Entry("G1c: a generic interface instantiated with the carrier, a lone spread", head+genericAppApp+base+"r.get(\"/users\", { ...base }, ok);\n"),
		Entry("B1: a spread of a hook into options that list it literally", head+literalApp+base+"r.get(\"/users\", { ...base }, ok);\n"),
		Entry("a registration with a helper call left unfollowed and a spread: the spread names its cause and no all-clear is printed", head+helperHandler+literalApp+base+"r.get(\"/users\", { ...base }, viaHelper);\n"),
		Entry("H9: a handler key holding a value of a named interface type", "interface Job {\n  handler: { type: string };\n}\ninterface Api {\n  post(path: string, body: object): void;\n}\ndeclare const api: Api;\ndeclare const job: Job;\n\napi.post(\"/jobs\", { handler: job.handler });\n"),
		Entry("O6: a handler key holding a constant tuple of strings", "interface Api {\n  post(path: string, body: object): void;\n}\ndeclare const api: Api;\n\nconst t = [\"a\", \"b\"] as const;\napi.post(\"/jobs\", { handler: t });\n"),
		Entry("O7: a handler key holding an object whose property is the function", head+objectApp+"r.get(\"/users\", { handler: { run: getUsers } });\n"),
		Entry("O9: a handler key holding a constant list of functions", head+objectApp+"const chain = [getUsers];\nr.get(\"/users\", { handler: chain });\n"),
		Entry("O10: a hook holding a constant list of functions, beside a handler", head+literalApp+"const hooks = [getUsers];\nr.get(\"/users\", { preHandler: hooks }, ok);\n"),
		Entry("V1: a function in an arbitrary key", head+objectApp+"r.get(\"/users\", { validateStatus: (s: number) => s < 500 });\n"),
		Entry("V2: a named function in an arbitrary key", head+objectApp+"r.get(\"/users\", { validateStatus: getUsers });\n"),
		Entry("V3: a named function in a misspelled hook key", head+objectApp+"r.get(\"/users\", { beforeHandler: getUsers });\n"),
		Entry("V4: a named function in an arbitrary key, into options typed any", head+"interface Router {\n  get(path: string, opts: any): void;\n}\ndeclare const r: Router;\n\nr.get(\"/users\", { validate: getUsers });\n"),
		Entry("V5: an inline function in an arbitrary key", head+objectApp+"r.get(\"/users\", { transform: () => 1 });\n"),
		Entry("H7: a handler key holding a constant object", "interface Api {\n  post(path: string, body: object): void;\n}\ndeclare const api: Api;\n\nconst cfg = { type: \"email\" };\napi.post(\"/jobs\", { handler: cfg });\n"),
		Entry("L8: a handler key holding a string-typed value", "interface Api {\n  post(path: string, body: object): void;\n}\ndeclare const api: Api;\ndeclare const name: string;\n\napi.post(\"/users\", { handler: name });\n"),
	)

	It("names the file and line of each unsearched handler in the cause that fails the strict flag", func() {
		prefix := head + objectApp
		repo := boundedBypassRepo(map[string]string{"pkg/handlers/users.ts": prefix + "r.get(\"/users\", { validateStatus: getUsers });\n"})

		text, _, _, exitCode := scan(repo)

		Expect(exitCode).To(Equal(3), "%s", text)
		Expect(string(text)).To(ContainSubstring(fmt.Sprintf("(at pkg/handlers/users.ts:%d)", strings.Count(prefix, "\n")+1)), "%s", text)
	})

	DescribeTable("a hook or handler the search can name is followed, whatever the options type, so a bypass through it is found",
		func(file string) {
			repo := boundedBypassRepo(map[string]string{"pkg/handlers/users.ts": file})

			text, ruleIDs, _, _ := scan(repo)

			Expect(ruleIDs).To(HaveKey("architecture.layer_bypass"), "the hook calls the data layer directly: %.600s", text)
			Expect(string(text)).NotTo(ContainSubstring("no direct bypass found"), "%s", text)
		},
		Entry("G1: a generic whose parameter is the interface's type parameter", head+genericRouterApp+"r.get(\"/users\", { preHandler: getUsers }, ok);\n"),
		Entry("G3: a defaulted type parameter", head+defaultedGenericApp+"r.get(\"/users\", { preHandler: getUsers }, ok);\n"),
		Entry("I1: handler-typed index-signature options, two arguments", head+indexTwoArgApp+"r.get(\"/users\", { preHandler: getUsers });\n"),
		Entry("I3: handler-typed index-signature options, three arguments", head+indexThreeArgApp+"r.get(\"/users\", { preHandler: getUsers }, ok);\n"),
		Entry("G6: a mapped type of a library, two arguments", head+mappedTwoArgApp+"r.get(\"/users\", { preHandler: getUsers });\n"),
		Entry("G6: an inline Partial of a type literal, two arguments", head+inlinePartialTwoArgApp+"r.get(\"/users\", { preHandler: getUsers });\n"),
		Entry("G6: a Pick of a library, two arguments", head+pickTwoArgApp+"r.get(\"/users\", { preHandler: getUsers });\n"),
		Entry("G6: a type reference that does not resolve, two arguments", head+unresolvedTypeApp+"r.get(\"/users\", { preHandler: getUsers });\n"),
		Entry("G6: a mapped type, three arguments", head+mappedThreeArgApp+"r.get(\"/users\", { preHandler: getUsers }, ok);\n"),
		Entry("R1: an intersection of option types", head+intersectionApp+"r.get(\"/users\", { preHandler: getUsers }, ok);\n"),
		Entry("R8: a type parameter with a carrier constraint", head+constrainedGenericApp+"r.get(\"/users\", { preHandler: getUsers }, ok);\n"),
		Entry("G3-alias: a generic function type alias instantiated with the carrier", head+aliasedGetApp+"r.get(\"/users\", { preHandler: getUsers }, ok);\n"),
		Entry("an alias of an option type", head+aliasApp+"r.get(\"/users\", { preHandler: getUsers }, ok);\n"),
		Entry("a hook in options written as an object type literal", head+literalApp+"r.get(\"/users\", { preHandler: getUsers }, ok);\n"),
		Entry("P01b: a hook beside a followed handler, into options typed object", head+objectApp+"r.get(\"/users\", { handler: ok, preHandler: getUsers });\n"),
		Entry("P01c: a handler that bypasses, beside a spread", head+objectApp+"const rest = { schema: 1 };\nr.get(\"/users\", { handler: getUsers, ...rest });\n"),
		Entry("P01b: a hook beside a followed handler, into options typed object", head+objectApp+"r.get(\"/users\", { handler: ok, preHandler: getUsers });\n"),
	)

	It("P01c reads a handler that bypasses, beside a spread, as a finding and as an unsearched handler", func() {
		repo := boundedBypassRepo(map[string]string{"pkg/handlers/users.ts": head + objectApp + "const rest = { schema: 1 };\nr.get(\"/users\", { handler: getUsers, ...rest });\n"})

		text, ruleIDs, _, _ := scan(repo)

		Expect(ruleIDs).To(HaveKey("architecture.layer_bypass"), "%.600s", text)
		Expect(firstScreenOf(string(text))).To(ContainSubstring(oneHandler), "%s", text)
		Expect(string(text)).NotTo(ContainSubstring("route options were not followed"), "%s", text)
	})

	It("P01a: a followed handler that reaches no sink is clean, with nothing left unread", func() {
		repo := boundedBypassRepo(map[string]string{"pkg/handlers/users.ts": head + objectApp + "r.get(\"/users\", { handler: ok });\n"})

		text, _, _, exitCode := scan(repo)

		Expect(exitCode).To(Equal(0), "%s", text)
		Expect(string(text)).NotTo(ContainSubstring("route options were not followed"), "%s", text)
		Expect(string(text)).NotTo(ContainSubstring("route handler"), "%s", text)
	})

	DescribeTable("an options object written only with literal data is no registration",
		func(file string) {
			repo := boundedBypassRepo(map[string]string{"pkg/handlers/client.ts": file})

			text, _, bypass, exitCode := scan(repo)

			Expect(exitCode).To(Equal(0), "clean client code: stdout: %.600s", text)
			Expect(bypass).To(Equal("complete"))
			Expect(string(text)).NotTo(ContainSubstring("route handler"), "%s", text)
			Expect(string(text)).NotTo(ContainSubstring("route options were not followed"), "%s", text)
		},
		Entry("H1: a handler key holding a string", "interface Api {\n  post(path: string, body: object): void;\n}\ndeclare const api: Api;\n\napi.post(\"/jobs\", { handler: \"resize\" });\n"),
		Entry("H2: a handler key holding a string beside another key, as a third argument's neighbour", "interface Api {\n  post(path: string, body: object, extra?: object): void;\n}\ndeclare const api: Api;\n\napi.post(\"/jobs\", { handler: \"resize\", size: 2 }, {});\n"),
		Entry("H2b: a handler key holding a template literal", "interface Api {\n  post(path: string, body: object): void;\n}\ndeclare const api: Api;\n\napi.post(\"/jobs\", { handler: `resize` });\n"),
		Entry("H5: a handler key holding a number", "interface Api {\n  post(path: string, body: object): void;\n}\ndeclare const api: Api;\n\napi.post(\"/jobs\", { handler: 3 });\n"),
		Entry("O4: a handler key holding a list of strings", "interface Api {\n  post(path: string, body: object): void;\n}\ndeclare const api: Api;\n\napi.post(\"/jobs\", { handler: [\"a\", \"b\"] });\n"),
		Entry("H6: a handler key holding an object literal", "interface Api {\n  post(path: string, body: object): void;\n}\ndeclare const api: Api;\n\napi.post(\"/jobs\", { handler: { type: \"email\" } });\n"),
		Entry("H8: a handler key holding an empty object", "interface Api {\n  post(path: string, body: object): void;\n}\ndeclare const api: Api;\n\napi.post(\"/jobs\", { handler: {} });\n"),
		Entry("C4: a named body type with string fields, a plain literal", "interface CreateUserBody {\n  name: string;\n  email: string;\n}\ninterface Api {\n  post(path: string, body: CreateUserBody): void;\n}\ndeclare const api: Api;\n\napi.post(\"/users\", { name: \"x\", email: \"y\" });\n"),
		Entry("H4: a carrier that declares its hook as a string", "interface Api {\n  post(path: string, body: { preHandler?: string }): void;\n}\ndeclare const api: Api;\n\napi.post(\"/jobs\", { preHandler: \"auth\" });\n"),
	)
})
