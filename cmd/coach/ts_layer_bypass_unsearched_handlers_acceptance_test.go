package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

// A route handler whose body the search never entered, and a call through a dynamic import that it did not follow, are not a
// bounded search: the report must say the search is incomplete, count each separately, and make no all-clear claim (#1136). A
// named handler that reaches the layer through a helper stays bounded (ts_layer_bypass_helper_bound_acceptance_test.go).
var _ = Describe("A route handler the bypass search never entered makes the search incomplete", Label("ts-project-backend"), func() {
	const oneHandler = "at least 1 route handler was not searched (the search does not enter it)"
	const twoHandlers = "at least 2 route handlers were not searched (the search does not enter them)"
	const helperClause = "calls through helper functions were not searched"

	const tsSecondUnenteredHandlerFile = "import { PrismaClient } from \"@prisma/client\";\n\nconst prisma = new PrismaClient();\n\ninterface App {\n  post(path: string, handler: (req: unknown, res: unknown) => void): void;\n}\ndeclare const app: App;\n\nconst handlers = {\n  listOrders: async (req: unknown, res: unknown) => {\n    const orders = await prisma.order.findMany();\n    console.log(orders, req, res);\n  },\n};\n\napp.post(\"/orders\", handlers.listOrders);\n"

	const tsDynamicImportHandlerFile = "interface App {\n  get(path: string, handler: (req: unknown, res: unknown) => void): void;\n}\ndeclare const app: App;\ndeclare function lazy(load: () => Promise<unknown>): (req: unknown, res: unknown) => void;\n\napp.get(\"/lazy\", lazy(() => import(\"../util/users\")));\n"

	const tsMiddlewareHandlerFile = "interface App {\n  get(path: string, ...handlers: Array<(req: unknown, res: unknown) => void>): void;\n}\ndeclare const app: App;\ndeclare function auth(): (req: unknown, res: unknown) => void;\n\nexport function list(req: unknown, res: unknown): number {\n  return 1;\n}\napp.get(\"/u\", auth(), list);\n"

	const tsDynamicImportCallInBodyFile = "interface App {\n  get(path: string, handler: (req: unknown, res: unknown) => void): void;\n}\ndeclare const app: App;\n\nexport async function lazyUsers(req: unknown, res: unknown): Promise<void> {\n  const users = await import(\"../util/users\");\n  console.log(await users.allUsers(), req, res);\n}\napp.get(\"/lazy-users\", lazyUsers);\n"
	const oneDynamicCall = "at least 1 call through a dynamic import was not followed"

	const tsAxiosValidateStatusFile = "interface Axios {\n  get(url: string, config?: { validateStatus?: (status: number) => boolean }): void;\n}\ndeclare const axios: Axios;\n\naxios.get(\"/x\", { validateStatus: (status: number) => status < 500 });\n"
	const tsAxiosProgressMethodFile = "interface Axios {\n  post(url: string, data?: unknown, config?: { onUploadProgress?: (event: unknown) => void }): void;\n}\ndeclare const axios: Axios;\n\naxios.post(\"/x\", { a: 1 }, {\n  onUploadProgress(event) {\n    console.log(event);\n  },\n});\n"
	const tsAxiosTypedConfigFile = "interface Axios {\n  post(url: string, data?: unknown, config?: { timeout?: number }): void;\n}\ndeclare const axios: Axios;\ndeclare const config: { timeout: number };\n\naxios.post(\"/x\", { a: 1 }, config);\n"
	const tsAxiosIndexSignatureConfigFile = "interface Axios {\n  post(url: string, data?: unknown, config?: { timeout?: number; [k: string]: unknown }): void;\n}\ndeclare const axios: Axios;\ndeclare const config: { timeout: number; [k: string]: unknown };\n\naxios.post(\"/x\", { a: 1 }, config);\n"
	const tsAxiosFunctionMemberConfigFile = "interface Axios {\n  post(url: string, data?: unknown, config?: { timeout?: number; onDone?: () => void }): void;\n}\ndeclare const axios: Axios;\ndeclare const config: { timeout: number; onDone: () => void };\n\naxios.post(\"/x\", { a: 1 }, config);\n"
	const tsConfigIndexUnknownFile = "interface Axios {\n  post(url: string, data?: unknown, config?: unknown): void;\n}\ndeclare const axios: Axios;\ndeclare const config: { [k: string]: unknown };\n\naxios.post(\"/x\", { a: 1 }, config);\n"
	const tsConfigIndexFunctionFile = "interface Axios {\n  post(url: string, data?: unknown, config?: unknown): void;\n}\ndeclare const axios: Axios;\ndeclare const config: { [k: string]: (status: number) => boolean };\n\naxios.post(\"/x\", { a: 1 }, config);\n"
	const tsConfigMemberAnyFile = "interface Axios {\n  post(url: string, data?: unknown, config?: unknown): void;\n}\ndeclare const axios: Axios;\ndeclare const config: { extra: any };\n\naxios.post(\"/x\", { a: 1 }, config);\n"
	const tsConfigMemberUnknownFile = "interface Axios {\n  post(url: string, data?: unknown, config?: unknown): void;\n}\ndeclare const axios: Axios;\ndeclare const config: { extra: unknown };\n\naxios.post(\"/x\", { a: 1 }, config);\n"
	const tsConfigDeclaredFunctionMemberFile = "interface Axios {\n  post(url: string, data?: unknown, config?: unknown): void;\n}\ndeclare const axios: Axios;\ndeclare const config: { validateStatus: (status: number) => boolean };\n\naxios.post(\"/x\", { a: 1 }, config);\n"
	const tsConfigInferredFunctionMemberFile = "interface Axios {\n  post(url: string, data?: unknown, config?: unknown): void;\n}\ndeclare const axios: Axios;\nconst config = { validateStatus: (status: number) => status < 500 };\n\naxios.post(\"/x\", { a: 1 }, config);\n"
	const tsConfigNestedUnknownFile = "interface Axios {\n  post(url: string, data?: unknown, config?: unknown): void;\n}\ndeclare const axios: Axios;\ndeclare const config: { timeout: number; retry: { extra: unknown } };\n\naxios.post(\"/x\", { a: 1 }, config);\n"
	const tsConfigBypassFunctionMemberFile = "import { PrismaClient } from \"@prisma/client\";\n\nconst prisma = new PrismaClient();\n\ninterface Api {\n  post(url: string, data?: unknown, config?: unknown): void;\n}\ndeclare const api: Api;\n\nexport function getUsers(status: number): boolean {\n  void prisma.user.findMany();\n  return status < 500;\n}\nconst config = { validateStatus: getUsers };\n\napi.post(\"/users\", { a: 1 }, config);\n"
	const tsConfigBypassIndexSignatureFile = "import { PrismaClient } from \"@prisma/client\";\n\nconst prisma = new PrismaClient();\n\ninterface Api {\n  post(url: string, data?: unknown, config?: unknown): void;\n}\ndeclare const api: Api;\n\nexport function getUsers(status: number): boolean {\n  void prisma.user.findMany();\n  return status < 500;\n}\nconst config: { [k: string]: unknown } = { validateStatus: getUsers };\n\napi.post(\"/users\", { a: 1 }, config);\n"
	const tsAxiosNestedClosedConfigFile = "interface Axios {\n  post(url: string, data?: unknown, config?: unknown): void;\n}\ndeclare const axios: Axios;\ndeclare const config: { timeout: number; retry: { limit: number; label: string } };\n\naxios.post(\"/x\", { a: 1 }, config);\n"
	const tsConfigNestedFourDeepFile = "interface Axios {\n  post(url: string, data?: unknown, config?: unknown): void;\n}\ndeclare const axios: Axios;\ndeclare const config: { a: { b: { c: { d: number } } } };\n\naxios.post(\"/x\", { a: 1 }, config);\n"
	const tsAxiosAnyConfigFile = "interface Axios {\n  post(url: string, data?: unknown, config?: { timeout?: number }): void;\n}\ndeclare const axios: Axios;\ndeclare const config: any;\n\naxios.post(\"/x\", { a: 1 }, config);\n"
	const tsOptionalHandlerFile = "type Handler = (req: unknown, res: unknown) => void;\ninterface App {\n  get(path: string, handler?: Handler): void;\n}\ndeclare const app: App;\ndeclare const flag: boolean;\n\nconst maybe: Handler | undefined = flag ? (req, res) => { console.log(req, res); } : undefined;\napp.get(\"/users\", maybe);\n"
	const tsAnyHandlerFile = "interface App {\n  get(path: string, handler: (req: unknown, res: unknown) => void): void;\n}\ndeclare const app: App;\ndeclare const handler: any;\n\napp.get(\"/users\", handler);\n"
	const tsOptionsHandlerFile = "interface Fastify {\n  get(path: string, options: { handler: (req: unknown, res: unknown) => void }): void;\n}\ndeclare const fastify: Fastify;\n\nfastify.get(\"/users\", {\n  handler: (req, res) => {\n    console.log(req, res);\n  },\n});\n"

	scan := func(repo string, extra ...string) (text []byte, report *codesignal.Report, exitCode int) {
		args := append([]string{"--project-config", "project.json", "--project-language", "typescript"}, extra...)
		jsonOut, _, exitCode := runCoachCodesignalBaselineRaw(repo, append(append([]string{}, args...), "--format=json")...)
		text, _, _ = runCoachCodesignalBaselineRaw(repo, append(append([]string{}, args...), "--format=text")...)
		return text, decodeCoachReport(jsonOut), exitCode
	}
	expectNoAllClear := func(text []byte) {
		ExpectWithOffset(1, string(text)).NotTo(ContainSubstring("no direct bypass found"), "%s", text)
		ExpectWithOffset(1, string(text)).NotTo(ContainSubstring("no direct layer bypass found"), "%s", text)
	}

	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	When("the only handler is one the search cannot enter, a member access with a direct call to the data layer", func() {
		It("is incomplete, names the handler it did not enter on the first screen, makes no all-clear claim, and exits 3 under the flag", func() {
			repo := boundedBypassRepo(map[string]string{"pkg/handlers/users.ts": tsUnenteredHandlerFile})

			text, report, exitCode := scan(repo, "--fail-on-incomplete-coverage")

			Expect(exitCode).To(Equal(0), "changed by the strict exclusion (unread route handlers do not fail the strict flag in this release): stdout: %.600s", text)
			Expect(report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("incomplete"), "neither complete nor bounded: the body was never read")
			Expect(report.ProjectCoverage.Complete).To(BeFalse(), "%+v", report.ProjectCoverage)
			Expect(report.IncompleteCauses).NotTo(BeEmpty())
			screen := firstScreenOf(string(text))
			Expect(screen).To(ContainSubstring("project coverage: INCOMPLETE"), "%s", screen)
			Expect(screen).To(ContainSubstring("layer bypass: checks only calls in the handler's own body; "+oneHandler), "%s", screen)
			expectNoAllClear(text)
		})

		It("exits 0 without the flag, as for any incomplete project coverage, and still says so", func() {
			repo := boundedBypassRepo(map[string]string{"pkg/handlers/users.ts": tsUnenteredHandlerFile})

			text, report, exitCode := scan(repo)

			Expect(exitCode).To(Equal(0))
			Expect(report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("incomplete"))
			Expect(firstScreenOf(string(text))).To(ContainSubstring(oneHandler))
		})
	})

	When("a handlers layer holds an HTTP client that makes calls through get and post with a path", func() {
		It("reads each options and body object as a handler not searched, as on main, and exits 3 under the flag", func() {
			client := "interface Http {\n  get(url: string, config: { headers: Record<string, string> }): Promise<unknown>;\n  post(url: string, body: { a: number }, config: { retry: number }): Promise<unknown>;\n}\ndeclare const http: Http;\n\nexport async function fetchUsers(): Promise<unknown> {\n  await http.post(\"/x\", { a: 1 }, { retry: 1 });\n  return http.get(\"/users\", { headers: {} });\n}\n"
			repo := boundedBypassRepo(map[string]string{"pkg/handlers/client.ts": client, "pkg/handlers/health.ts": tsEnteredHealthRouteFile})

			text, report, exitCode := scan(repo, "--fail-on-incomplete-coverage")

			Expect(exitCode).To(Equal(0), "changed by the strict exclusion (unread route handlers do not fail the strict flag in this release): stdout: %.600s", text)
			Expect(report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("incomplete"))
			Expect(firstScreenOf(string(text))).To(MatchRegexp(`at least \d+ route handlers? w`), "%s", text)
			expectNoAllClear(text)
		})
	})

	DescribeTable("a config argument that is not a function declaration, whatever it holds or is typed as, reads as an unsearched handler, as it does on main",
		func(file string) {
			repo := boundedBypassRepo(map[string]string{"pkg/handlers/client.ts": file, "pkg/handlers/health.ts": tsEnteredHealthRouteFile})

			text, report, exitCode := scan(repo, "--fail-on-incomplete-coverage")

			Expect(exitCode).To(Equal(0), "changed by the strict exclusion (unread route handlers do not fail the strict flag in this release): stdout: %.600s", text)
			Expect(report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("incomplete"))
			Expect(firstScreenOf(string(text))).To(ContainSubstring(oneHandler))
			expectNoAllClear(text)
		},
		Entry("a validateStatus callback in the config", tsAxiosValidateStatusFile),
		Entry("a method in the config", tsAxiosProgressMethodFile),
		Entry("a config the compiler types as a closed object with no function in it", tsAxiosTypedConfigFile),
		Entry("a config the compiler types as a closed object whose members are closed objects of data", tsAxiosNestedClosedConfigFile),
		Entry("a config the compiler types as any", tsAxiosAnyConfigFile),
		Entry("a config typed with an index signature that can hold a function", tsAxiosIndexSignatureConfigFile),
		Entry("a config typed with a function member", tsAxiosFunctionMemberConfigFile),
		Entry("a config of plain data nested four objects deep, past what the search reads", tsConfigNestedFourDeepFile),
		Entry("a config indexed by string with unknown values", tsConfigIndexUnknownFile),
		Entry("a config indexed by string with function values", tsConfigIndexFunctionFile),
		Entry("a config with a member typed any", tsConfigMemberAnyFile),
		Entry("a config with a member typed unknown", tsConfigMemberUnknownFile),
		Entry("a config with a declared function member", tsConfigDeclaredFunctionMemberFile),
		Entry("a config with an inferred function member", tsConfigInferredFunctionMemberFile),
		Entry("a config with an unknown member one object down", tsConfigNestedUnknownFile),
		Entry("a config whose function member reaches the data layer", tsConfigBypassFunctionMemberFile),
		Entry("a config typed as an index signature that holds a function reaching the data layer", tsConfigBypassIndexSignatureFile),
	)

	DescribeTable("a handler the parameter takes is a registration whatever its own type is",
		func(file string) {
			repo := boundedBypassRepo(map[string]string{"pkg/handlers/users.ts": file})

			text, report, exitCode := scan(repo, "--fail-on-incomplete-coverage")

			Expect(exitCode).To(Equal(0), "changed by the strict exclusion (unread route handlers do not fail the strict flag in this release): stdout: %.600s", text)
			Expect(report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("incomplete"))
			Expect(firstScreenOf(string(text))).To(ContainSubstring(oneHandler))
			expectNoAllClear(text)
		},
		Entry("a handler typed as itself or undefined", tsOptionalHandlerFile),
		Entry("a handler the compiler types as any, into a parameter that takes one", tsAnyHandlerFile),
		Entry("route options that carry the handler, into a parameter whose type has one", tsOptionsHandlerFile),
	)

	When("a cache's get is called with a key and a callback the search cannot enter, beside real routes", func() {
		It("is read as a registration, as on main, so the callback is a handler not searched", func() {
			file := "interface App {\n  get(path: string, handler: (req: unknown, res: unknown) => void): void;\n}\ninterface Cache {\n  get(key: string, done: (value: unknown) => void): void;\n}\ndeclare const app: App;\ndeclare const cache: Cache;\n\nexport function health(req: unknown, res: unknown): number {\n  return 1;\n}\napp.get(\"/health\", health);\ndeclare const callbacks: { onValue: (value: unknown) => void };\ncache.get(\"session\", callbacks.onValue);\n"
			repo := boundedBypassRepo(map[string]string{"pkg/handlers/cache.ts": file})

			text, report, exitCode := scan(repo, "--fail-on-incomplete-coverage")

			Expect(exitCode).To(Equal(0), "changed by the strict exclusion (unread route handlers do not fail the strict flag in this release): stdout: %.600s", text)
			Expect(report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("incomplete"))
			Expect(firstScreenOf(string(text))).To(ContainSubstring(oneHandler))
			expectNoAllClear(text)
		})
	})

	When("two handlers the search cannot enter are registered on one source line", func() {
		It("never says more than it knows: the count is a floor, because one diagnostic is raised per line", func() {
			oneLine := "interface App {\n  get(path: string, handler: (req: unknown, res: unknown) => void): void;\n  post(path: string, handler: (req: unknown, res: unknown) => void): void;\n}\ndeclare const app: App;\ndeclare const h: { a: (req: unknown, res: unknown) => void; b: (req: unknown, res: unknown) => void };\n\napp.get(\"/a\", h.a); app.post(\"/b\", h.b);\n"
			repo := boundedBypassRepo(map[string]string{"pkg/handlers/one_line.ts": oneLine})

			text, _, exitCode := scan(repo, "--fail-on-incomplete-coverage")

			Expect(exitCode).To(Equal(0), "changed by the strict exclusion (unread route handlers do not fail the strict flag in this release): stdout: %.600s", text)
			screen := firstScreenOf(string(text))
			Expect(screen).To(ContainSubstring("at least 1 route handler was not searched"), "%s", screen)
			Expect(screen).NotTo(MatchRegexp(`(^|[^t] )2 route handlers were not searched`), "two handlers on one line are one diagnostic: %s", screen)
		})
	})

	When("two handlers are ones the search cannot enter", func() {
		It("counts both", func() {
			repo := boundedBypassRepo(map[string]string{
				"pkg/handlers/users.ts":  tsUnenteredHandlerFile,
				"pkg/handlers/orders.ts": tsSecondUnenteredHandlerFile,
			})

			text, _, _ := scan(repo, "--fail-on-incomplete-coverage")

			Expect(firstScreenOf(string(text))).To(ContainSubstring(twoHandlers), "%s", firstScreenOf(string(text)))
		})
	})

	When("the route handler is the result of a call, as with middleware: app.get(path, auth(), handler)", func() {
		It("is incomplete in project_coverage and in the report's causes, and exits 3 under the flag", func() {
			repo := boundedBypassRepo(map[string]string{"pkg/handlers/users.ts": tsMiddlewareHandlerFile})

			text, report, exitCode := scan(repo, "--fail-on-incomplete-coverage")

			Expect(exitCode).To(Equal(0), "changed by the strict exclusion (unread route handlers do not fail the strict flag in this release): stdout: %.600s", text)
			Expect(report.ProjectCoverage.Complete).To(BeFalse(), "an unentered handler is not a complete project coverage: %+v", report.ProjectCoverage)
			Expect(report.IncompleteCauses).NotTo(BeEmpty(), "the report names why it is incomplete")
			Expect(report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("incomplete"))
			Expect(firstScreenOf(string(text))).To(ContainSubstring(oneHandler))
			expectNoAllClear(text)
		})
	})

	When("a handler is resolved through a dynamic import", func() {
		It("is counted among the handlers the search did not enter", func() {
			repo := boundedBypassRepo(map[string]string{
				"pkg/handlers/lazy.ts": tsDynamicImportHandlerFile,
				"pkg/util/users.ts":    tsBoundedHelperFile,
			})

			text, report, exitCode := scan(repo, "--fail-on-incomplete-coverage")

			Expect(exitCode).To(Equal(3), "stdout: %.600s", text)
			Expect(report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("incomplete"))
			Expect(firstScreenOf(string(text))).To(ContainSubstring(oneHandler))
		})
	})

	When("a handler the search entered calls through a dynamic import", func() {
		It("is incomplete, and says a call was not followed, not that a route handler was not searched", func() {
			repo := boundedBypassRepo(map[string]string{
				"pkg/handlers/lazy.ts": tsDynamicImportCallInBodyFile,
				"pkg/util/users.ts":    tsBoundedHelperFile,
			})

			text, report, exitCode := scan(repo, "--fail-on-incomplete-coverage")

			Expect(exitCode).To(Equal(3), "stdout: %.600s", text)
			Expect(report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("incomplete"))
			Expect(report.ProjectCoverage.Complete).To(BeFalse())
			screen := firstScreenOf(string(text))
			Expect(screen).To(ContainSubstring("; "+oneDynamicCall), "%s", screen)
			Expect(screen).NotTo(ContainSubstring("route handler was not searched"), "the handler was entered: %s", screen)
			Expect(screen).NotTo(ContainSubstring("route handlers were not searched"), "%s", screen)
			expectNoAllClear(text)
		})
	})

	When("one handler is never entered and another that was entered calls through a dynamic import", func() {
		It("says both, each counted once, and the two statements do not merge", func() {
			repo := boundedBypassRepo(map[string]string{
				"pkg/handlers/lazy.ts":      tsDynamicImportCallInBodyFile,
				"pkg/handlers/unentered.ts": tsDynamicImportHandlerFile,
				"pkg/util/users.ts":         tsBoundedHelperFile,
			})

			text, _, exitCode := scan(repo, "--fail-on-incomplete-coverage")

			Expect(exitCode).To(Equal(3), "a handler resolved through a dynamic import and a call through one are not the exempt cause: stdout: %.600s", text)
			screen := firstScreenOf(string(text))
			Expect(screen).To(ContainSubstring("; "+oneHandler), "%s", screen)
			Expect(screen).To(ContainSubstring("; "+oneDynamicCall), "%s", screen)
		})
	})

	When("one handler calls a helper and another is one the search cannot enter", func() {
		It("is incomplete, and the first screen says both what the bound left unsearched and which handler was not entered", func() {
			repo := boundedBypassRepo(map[string]string{
				"pkg/handlers/users.ts":     tsBoundedHelperHandlerFile,
				"pkg/util/users.ts":         tsBoundedHelperFile,
				"pkg/handlers/unentered.ts": tsUnenteredHandlerFile,
			})

			text, report, exitCode := scan(repo, "--fail-on-incomplete-coverage")

			Expect(exitCode).To(Equal(0), "changed by the strict exclusion (unread route handlers do not fail the strict flag in this release): stdout: %.600s", text)
			Expect(report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("incomplete"), "an unentered handler is not the bounded case, whatever else was left unfollowed")
			screen := firstScreenOf(string(text))
			Expect(screen).To(ContainSubstring("; "+helperClause), "%s", screen)
			Expect(screen).To(ContainSubstring("; "+oneHandler), "%s", screen)
			Expect(screen).To(ContainSubstring("partly evaluated: architecture.layer_bypass"), "the search ran on the handlers it entered: %s", screen)
			Expect(screen).NotTo(ContainSubstring("cause: ts_reachability_local_call_not_followed_gap"), "a call left unfollowed bounds the search and is no cause of incompleteness: %s", screen)
			expectNoAllClear(text)
		})
	})

	When("a handler that calls the helper is the only handler", func() {
		It("stays bounded and exits 0 under the flag, with no unsearched-handler statement", func() {
			repo := boundedBypassRepo(map[string]string{
				"pkg/handlers/users.ts": tsBoundedHelperHandlerFile,
				"pkg/util/users.ts":     tsBoundedHelperFile,
			})

			text, report, exitCode := scan(repo, "--fail-on-incomplete-coverage")

			Expect(exitCode).To(Equal(0), "stdout: %.600s", text)
			Expect(report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("bounded"))
			Expect(string(text)).NotTo(ContainSubstring("was not searched ("), "no handler went unentered: %s", text)
			Expect(string(text)).NotTo(ContainSubstring("were not searched ("), "%s", text)
		})
	})

	When("a named handler with a direct call sits beside a handler the search cannot enter", func() {
		It("still reports the finding, and the search is incomplete", func() {
			repo := boundedBypassRepo(map[string]string{
				"pkg/handlers/bypass.ts":    tsHandlersBypassFile,
				"pkg/handlers/unentered.ts": tsUnenteredHandlerFile,
			})

			text, report, exitCode := scan(repo, "--fail-on-incomplete-coverage")

			Expect(exitCode).To(Equal(0), "changed by the strict exclusion (unread route handlers do not fail the strict flag in this release): stdout: %.600s", text)
			Expect(report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("incomplete"))
			Expect(projectChangeRuleIDs(report.ProjectChanges)).To(HaveKey("architecture.layer_bypass"), "a witness the search found is still reported")
			Expect(firstScreenOf(string(text))).To(ContainSubstring(oneHandler))
		})
	})
})
