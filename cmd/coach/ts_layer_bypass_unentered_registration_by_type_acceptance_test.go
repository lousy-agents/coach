package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// The sweep of the closing candidate on #1265: a handler position holds a handler when its type says so, wherever the value
// came from, and a use call reads a property or a typed array name the same way, while a router stays silent.

const byTypeLib = "export {};\ndeclare global {\n  interface Array<T> { [index: number]: T; length: number }\n  interface ReadonlyArray<T> { readonly [index: number]: T; readonly length: number }\n" +
	"  interface Promise<T> { then(done: (value: T) => void): void }\n  interface Function { apply(this: Function, target?: unknown): unknown }\n}\n"

const byTypePrelude = byTypeLib + "type Handler = (req: unknown, res: unknown) => void;\ntype Chain = Handler[];\n" + unenteredGapNamed +
	"declare function load(): Promise<Handler>;\ndeclare function loadAll(): Promise<Handler[]>;\nfunction mk(): Handler[] {\n  return [h];\n}\n" +
	"declare const server: any;\nconst base: string = String(process.argv[2]);\n"

var _ = Describe("a handler position holds a handler by its type, wherever the value came from (#1265, sweep)", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	scan := unenteredGapScan

	expectUnread := func(read unenteredGapReading) {
		GinkgoHelper()
		Expect(read.unresolvedHandlerGaps).To(Equal(1), "%+v", read.report.ProjectCoverage.Diagnostics)
		Expect(read.report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("incomplete"))
		Expect(read.strictExit).To(Equal(0))
		Expect(read.allClear).To(BeFalse())
		expectIncompleteReading(read)
	}
	expectRead := func(read unenteredGapReading) {
		GinkgoHelper()
		Expect(read.unresolvedHandlerGaps).To(Equal(0), "%+v", read.report.ProjectCoverage.Diagnostics)
		Expect(read.report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("complete"))
	}

	DescribeTable("a value typed as, or bound to, something a framework runs raises the gap",
		func(declarations, registration string) {
			expectUnread(scan(unenteredGapHead+byTypePrelude+declarations+registration, nil))
		},
		Entry("an Array<Handler> name", "declare const named: Array<Handler>;\n", "server.get(base + \"/x\", named);\n"),
		Entry("a name typed by an alias of an array", "declare const named: Chain;\n", "server.get(base + \"/x\", named);\n"),
		Entry("a ReadonlyArray<Handler> name", "declare const named: ReadonlyArray<Handler>;\n", "server.get(base + \"/x\", named);\n"),
		Entry("a let declared as an array of handlers and initialised empty", "let named: Handler[] = [];\n", "server.get(base + \"/x\", named);\n"),
		Entry("a const declared as an array of handlers and initialised empty", "const named: Handler[] = [];\n", "server.get(base + \"/x\", named);\n"),
		Entry("a spread of a call that returns an array of handlers", "", "server.get(base + \"/x\", ...mk());\n"),
		Entry("a property whose type is a handler", "declare const table: { [key: string]: Handler };\n", "server.get(base + \"/x\", table.x);\n"),
		Entry("the global Function type", "declare const named: Function;\n", "server.get(base + \"/x\", named);\n"),
		Entry("a name typed as an object with a handler", "declare const opts: { handler: Handler };\n", "server.get(base + \"/x\", opts);\n"),
		Entry("a spread of a name typed as an object with a handler", "declare const opts: { handler: Handler };\n", "server.get(base + \"/x\", { ...opts });\n"),
		Entry("an object typed with an array of handlers as its handler", "declare const opts: { handler: Handler[] };\n", "server.get(base + \"/x\", opts);\n"),
		Entry("a hook beside a handler, in the options", "declare const auth: Handler;\n", "server.get(base + \"/x\", { preHandler: auth, handler: h });\n"),
		Entry("a hook object followed by a handler as the last argument", "declare const auth: Handler;\n", "server.get(base + \"/x\", { preHandler: auth }, h);\n"),
		Entry("a call to a first-party function that a client config is handed through (accepted over-report)", "declare const client: { get(url: string, options?: unknown): void };\nfunction cfg(): object {\n  return {};\n}\n", "client.get(base + \"/u\", cfg());\n"),
	)

	DescribeTable("an await is judged by the awaited type, in a function body as at the top level",
		func(registration string) {
			expectUnread(scan(unenteredGapHead+byTypePrelude+registration, nil))
		},
		Entry("an awaited promise of a handler in an async function", "async function mount(): Promise<void> {\n  server.get(base + \"/x\", await load());\n}\n"),
		Entry("an awaited promise of an array of handlers in an async function", "async function mount(): Promise<void> {\n  server.get(base + \"/x\", await loadAll());\n}\n"),
		Entry("a named handler in a plain function body", "function mount(): void {\n  server.get(base + \"/x\", h);\n}\n"),
		Entry("a named handler in an async function body", "async function mount(): Promise<void> {\n  server.get(base + \"/x\", h);\n}\n"),
	)

	DescribeTable("a value that holds no handler, or one the search does not follow, is read as complete",
		func(declarations, registration string) {
			expectRead(scan(unenteredGapHead+byTypePrelude+declarations+registration, nil))
		},
		Entry("a client config without a handler", "declare const cfg: { headers: object };\ndeclare const client: { get(url: string, options?: unknown): void };\n", "client.get(base + \"/u\", cfg);\n"),
		Entry("a spread of a client config without a handler", "declare const cfg: { headers: object };\ndeclare const client: { get(url: string, options?: unknown): void };\n", "client.get(base + \"/u\", { ...cfg });\n"),
		Entry("an array of numbers typed by a declaration", "let named: number[] = [];\n", "server.get(base + \"/x\", named);\n"),
		Entry("a function held under a key other than handler (known limit)", "declare const auth: Handler;\n", "server.get(base + \"/x\", { preHandler: auth });\n"),
		Entry("a class reference (known limit)", "class Controller {}\n", "server.get(base + \"/x\", Controller);\n"),
	)

	Describe("use calls read a property or a typed name by what it holds, and leave a router alone", func() {
		const useApp = "interface Router {\n  (req: unknown, res: unknown, next: () => void): void;\n  get(path: string, ...handlers: unknown[]): void;\n  use(...handlers: unknown[]): void;\n}\n" +
			"interface App {\n  use(...handlers: unknown[]): void;\n}\ndeclare const app: App;\ndeclare const router: Router;\ndeclare const routers: { api: Router };\n" +
			"const ctrl = {\n  auth(req: unknown, res: unknown, next: () => void): void {\n    next();\n  },\n};\n" +
			"declare const typedCtrl: { auth: Handler };\ndeclare const handlers: Handler[];\ndeclare const pair: [Handler, Handler];\n"

		DescribeTable("a method, a typed property and a typed array raise the gap",
			func(registration string) {
				expectUnread(scan(unenteredGapHead+byTypePrelude+useApp+registration, nil))
			},
			Entry("a method declared with a body", "app.use(ctrl.auth);\n"),
			Entry("a property typed as a handler", "app.use(typedCtrl.auth);\n"),
			Entry("a name typed as an array of handlers", "app.use(handlers);\n"),
			Entry("a name typed as a tuple of handlers", "app.use(pair);\n"),
			Entry("a path and a name typed as an array of handlers", "app.use(\"/api\", handlers);\n"),
		)

		DescribeTable("a router, held in a name or a property, stays silent",
			func(registration string) {
				expectRead(scan(unenteredGapHead+byTypePrelude+useApp+registration, nil))
			},
			Entry("a router in a name", "app.use(router);\n"),
			Entry("a router in a name, with a path", "app.use(\"/api\", router);\n"),
			Entry("a router in a property", "app.use(routers.api);\n"),
			Entry("a router in a property, with a path", "app.use(\"/api\", routers.api);\n"),
		)
	})
})
