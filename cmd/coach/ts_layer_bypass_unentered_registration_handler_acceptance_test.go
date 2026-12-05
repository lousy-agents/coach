package main

import (
	"regexp"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// A call that hands the framework nothing to run is not an unread route handler. The gap fires only when an argument after the
// path is a handler: a function written in place, a value whose type has a call signature, a call to anything that is not
// positively package code, or an object literal whose handler property is one of those. An HTTP client's get with a computed URL
// and a config object, and a cache's get with a key, are none of those, so a project that reads complete without them reads
// complete with them (the strategist's ruling on #1265 B1).

const handlerLikeHead = unenteredGapHead + "interface App {\n  get(path: string, ...handlers: unknown[]): void;\n}\ndeclare const app: App;\n" +
	"function ok(req: unknown, res: unknown): void {\n  console.log(req, res);\n}\napp.get(\"/ok\", ok);\n"

const handlerLikeClients = "declare const client: { get(url: string, options?: unknown): void; post(url: string, body: unknown): void };\n" +
	"declare const cache: { get(key: string, fallback: number): number };\ndeclare const loose: any;\ndeclare const emitter: { on(event: string, listener: () => void): void };\n" +
	"const base: string = String(process.argv[2]);\ndeclare const url: string;\ndeclare const body: object;\n"

const handlerLikeArrayLib = "export {};\ndeclare global {\n  interface Array<T> {\n    [index: number]: T;\n    length: number;\n  }\n}\n"

const handlerLikeAuth = handlerLikeArrayLib + "function auth(req: unknown, res: unknown, next: () => void): void {\n  next();\n}\n" +
	"const chain = [auth, h];\ndeclare const typedChain: Array<(req: unknown) => void>;\ndeclare const tupleChain: [(req: unknown) => void, (req: unknown) => void];\ndeclare const numbers: number[];\n"

var unreadHandlerSite = regexp.MustCompile(`\(at [^)]+\.ts:\d+`)

// expectIncompleteReading is what a reader sees for a registration the search left unread: the headline, the registration's file
// and line in the gap, and a verdict that carries the incompleteness, never a bare "No layer findings." sentence.
func expectIncompleteReading(read unenteredGapReading) {
	GinkgoHelper()
	Expect(read.text).To(ContainSubstring(unenteredGapIncompleteHeadline))
	Expect(read.text).To(ContainSubstring("No active CodeSignal findings, but the analysis is incomplete"))
	Expect(read.text).NotTo(ContainSubstring("No layer findings."))
	for _, diagnostic := range read.report.ProjectCoverage.Diagnostics {
		if diagnostic.Code == "ts_reachability_unresolved_handler_gap" {
			Expect(diagnostic.Path).To(HaveSuffix(".ts"))
			Expect(unreadHandlerSite.MatchString(diagnostic.Message)).To(BeTrue(), "the gap names the registration's line: %s", diagnostic.Message)
		}
	}
}

var _ = Describe("a call that hands the framework nothing to run is not an unread route handler (#1265 B1)", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	scan := unenteredGapScan

	DescribeTable("a client call with a computed URL reads complete and keeps the all-clear, as on main",
		func(call string) {
			read := scan(handlerLikeHead+handlerLikeClients+call, nil)

			Expect(read.unresolvedHandlerGaps).To(Equal(0), "%+v", read.report.ProjectCoverage.Diagnostics)
			Expect(read.report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("complete"))
			Expect(read.allClear).To(BeTrue(), "the registration the search followed is the only one it counts")
			Expect(read.strictExit).To(Equal(0))
			Expect(read.strictExempt).To(BeFalse())
		},
		Entry("client.get(base + path, options)", "client.get(base + \"/users\", { headers: {} });\n"),
		Entry("cache.get(key + suffix, fallback)", "cache.get(base + \":n\", 0);\n"),
		Entry("a client typed any, with a computed URL and an options object", "loose.get(base + \"/x\", { headers: {} });\n"),
		Entry("emitter.on(event, listener), a method that is not a registration method", "emitter.on(\"x\", () => {});\n"),
	)

	DescribeTable("a client call whose URL is held in a name is counted, so no all-clear prints, and it raises no gap, as on main",
		func(call string) {
			read := scan(handlerLikeHead+handlerLikeClients+call, nil)

			Expect(read.unresolvedHandlerGaps).To(Equal(0), "%+v", read.report.ProjectCoverage.Diagnostics)
			Expect(read.report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("complete"))
			Expect(read.allClear).To(BeFalse(), "the call is counted among the registrations and was not searched")
			Expect(read.strictExit).To(Equal(0))
		},
		Entry("client.get(url, options)", "client.get(url, { headers: {} });\n"),
		Entry("client.post(url, body)", "client.post(url, body);\n"),
		Entry("a client typed any, with a template URL and an options object", "loose.get(`${base}/users`, { headers: {} });\n"),
	)

	DescribeTable("a registration that hands nothing that could run is counted and raises no gap",
		func(registration string) {
			read := scan(handlerLikeHead+"declare const server: any;\ndeclare const tag: { label: string };\nconst base: string = String(process.argv[2]);\n"+registration, nil)

			Expect(read.unresolvedHandlerGaps).To(Equal(0), "%+v", read.report.ProjectCoverage.Diagnostics)
			Expect(read.report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("complete"))
			Expect(read.allClear).To(BeFalse(), "an any-typed receiver is not traced, so the registration is counted and not searched")
		},
		Entry("a number", "server.get(\"/x\", 1);\n"),
		Entry("a string", "server.get(\"/x\", \"y\");\n"),
		Entry("an object literal with no handler property", "server.get(\"/x\", { headers: {} });\n"),
		Entry("an array", "server.get(\"/x\", [1, 2]);\n"),
		Entry("an identifier typed as a plain object", "server.get(\"/x\", tag);\n"),
		Entry("an object literal whose handler is not callable", "server.get(\"/x\", { handler: 1 });\n"),
	)

	It("an argument typed any does not count as a handler on its own, a known limit: an unresolved import is not read here", func() {
		read := scan(handlerLikeHead+"declare const server: any;\ndeclare const unknownHandler: any;\nserver.get(\"/x\", unknownHandler);\n", nil)

		Expect(read.unresolvedHandlerGaps).To(Equal(0), "%+v", read.report.ProjectCoverage.Diagnostics)
		Expect(read.report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("complete"))
	})

	DescribeTable("each handler form on a receiver the search could not trace raises the gap",
		func(registration string) {
			read := scan(unenteredGapHead+"declare const server: any;\nconst base: string = String(process.argv[2]);\n"+
				"function h(req: unknown, res: unknown): void {\n  console.log(req, res);\n}\nconst bound = (req: unknown, res: unknown): void => {\n  console.log(req, res);\n};\n"+
				"function makeAuth(): (req: unknown, res: unknown) => void {\n  return h;\n}\n"+handlerLikeAuth+registration, nil)

			Expect(read.unresolvedHandlerGaps).To(Equal(1), "%+v", read.report.ProjectCoverage.Diagnostics)
			Expect(read.report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("incomplete"))
			Expect(read.strictExit).To(Equal(0), "the unread-handler cause is exempt from the strict flag in this release")
			Expect(read.allClear).To(BeFalse())
			expectIncompleteReading(read)
		},
		Entry("a function written in place", "server.get(\"/x\", (req: unknown, res: unknown) => {\n  console.log(req, res);\n});\n"),
		Entry("a function expression written in place", "server.get(\"/x\", function (req: unknown, res: unknown) {\n  console.log(req, res);\n});\n"),
		Entry("a named function", "server.get(\"/x\", h);\n"),
		Entry("a const-bound arrow", "server.get(\"/x\", bound);\n"),
		Entry("a call to a first-party factory", "server.get(\"/x\", makeAuth());\n"),
		Entry("an object whose handler is a named function", "server.get(\"/x\", { handler: h });\n"),
		Entry("an object whose handler is a function written in place", "server.get(\"/x\", { handler: (req: unknown) => console.log(req) });\n"),
		Entry("an object whose handler is a method", "server.get(\"/x\", { handler(req: unknown) { console.log(req); } });\n"),
		Entry("an object whose handler is a shorthand name bound to a function", "const handler = h;\nserver.get(\"/x\", { handler });\n"),
		Entry("a computed path and a named function", "server.get(base + \"/x\", h);\n"),
		Entry("a computed path and an object with a handler", "server.get(base + \"/x\", { handler: h });\n"),
		Entry("an array holding a middleware and a handler", "server.get(\"/x\", [auth, h]);\n"),
		Entry("a spread of a const array of functions", "server.get(\"/x\", ...chain);\n"),
		Entry("a spread of a typed array whose elements are callable", "server.get(\"/x\", ...typedChain);\n"),
		Entry("a spread of a tuple whose elements are callable", "server.get(\"/x\", ...tupleChain);\n"),
		Entry("a spread of an array literal holding a handler", "server.get(\"/x\", ...[auth, h]);\n"),
		Entry("an object whose handler is an array holding a handler", "server.get(\"/x\", { handler: [h] });\n"),
		Entry("a handler asserted to any", "server.get(\"/x\", h as any);\n"),
		Entry("a handler in parentheses", "server.get(\"/x\", (h));\n"),
		Entry("a handler with a non-null assertion", "server.get(\"/x\", h!);\n"),
		Entry("a handler under satisfies", "server.get(\"/x\", h satisfies (req: unknown, res: unknown) => void);\n"),
		Entry("nested arrays holding a handler", "server.get(\"/x\", [[auth], [h]]);\n"),
		Entry("an array holding a handler asserted to any", "server.get(\"/x\", [auth, h as any]);\n"),
		Entry("an array on a computed path", "server.get(base + \"/x\", [auth, h]);\n"),
		Entry("an array on an element-access method", "server[\"get\"](\"/x\", [auth, h]);\n"),
	)

	It("an array of handlers on an optional-chained receiver raises the gap", func() {
		read := scan(unenteredGapHead+"declare const maybe: { get(path: string, ...handlers: unknown[]): void } | undefined;\n"+
			"function h(req: unknown, res: unknown): void {\n  console.log(req, res);\n}\n"+handlerLikeAuth+"maybe?.get(\"/x\", [auth, h]);\n", nil)

		Expect(read.unresolvedHandlerGaps).To(Equal(1), "%+v", read.report.ProjectCoverage.Diagnostics)
		Expect(read.report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("incomplete"))
		Expect(read.strictExit).To(Equal(0))
		Expect(read.allClear).To(BeFalse())
		expectIncompleteReading(read)
	})

	DescribeTable("an array or spread that holds nothing callable hands the framework nothing to run",
		func(call string) {
			read := scan(handlerLikeHead+handlerLikeClients+"const headers = [1, 2];\n"+call, nil)

			Expect(read.unresolvedHandlerGaps).To(Equal(0), "%+v", read.report.ProjectCoverage.Diagnostics)
			Expect(read.report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("complete"))
			Expect(read.allClear).To(BeTrue(), "a computed URL with nothing callable after it is not counted")
			Expect(read.strictExit).To(Equal(0))
			Expect(read.strictExempt).To(BeFalse())
		},
		Entry("an array of numbers", "client.get(base + \"/u\", [1, 2]);\n"),
		Entry("a spread of an array of numbers", "client.get(base + \"/u\", ...headers);\n"),
		Entry("an empty array", "client.get(base + \"/u\", []);\n"),
		Entry("nested arrays of numbers", "client.get(base + \"/u\", [[1], [2]]);\n"),
		Entry("an array of objects with no handler", "client.get(base + \"/u\", [{ headers: {} }]);\n"),
	)

	It("an array that holds nothing callable on an untraced receiver raises no gap and an empty array does not count", func() {
		for _, registration := range []string{"server.get(\"/x\", []);\n", "server.get(\"/x\", [1, 2]);\n", "server.get(\"/x\", ...numbers);\n", "server.get(\"/x\", [[], []]);\n"} {
			read := scan(unenteredGapHead+"declare const server: any;\ndeclare const numbers: number[];\n"+registration, nil)

			Expect(read.unresolvedHandlerGaps).To(Equal(0), "%s: %+v", registration, read.report.ProjectCoverage.Diagnostics)
			Expect(read.report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("complete"), registration)
		}
	})

	It("a handler imported from another file raises the gap on an untraced receiver", func() {
		read := scan(unenteredGapHead+"import { imported } from \"./imported\";\ndeclare const server: any;\nserver.get(\"/x\", imported);\n",
			map[string]string{"pkg/handlers/imported.ts": "export function imported(req: unknown, res: unknown): void {\n  console.log(req, res);\n}\n"})

		Expect(read.unresolvedHandlerGaps).To(Equal(1), "%+v", read.report.ProjectCoverage.Diagnostics)
		Expect(read.report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("incomplete"))
	})
})
