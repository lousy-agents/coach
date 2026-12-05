package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// A handler position holds a handler by what it is, not by how it is written: a name bound to an array of handlers, a value
// typed as an array, a union or a conditional with a handler in it, and the arguments of a use call are read by the same rule as
// the arguments of a get (the strategist's rulings on #1265, closing the definition by type).

const namedValueArrayLib = "export {};\ndeclare global {\n  interface Array<T> {\n    [index: number]: T;\n    length: number;\n  }\n}\n"

const namedValuePrelude = namedValueArrayLib +
	"type Handler = (req: unknown, res: unknown) => void;\n" +
	"function auth(req: unknown, res: unknown, next: () => void): void {\n  next();\n}\n" +
	unenteredGapNamed +
	"const chain = [auth, h];\nconst emptyList = [];\nconst numberList = [1, 2];\n" +
	"declare const typedChain: Handler[];\ndeclare const either: Handler | undefined;\ndeclare const cond: boolean;\n" +
	"declare const server: any;\ndeclare const maybe: { get(path: string, ...handlers: unknown[]): void } | undefined;\n"

var _ = Describe("a handler position holds a handler by what it is (#1265, closing the definition by type)", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	scan := unenteredGapScan

	DescribeTable("a value that is a handler by its type or its binding raises the gap and reads incomplete",
		func(registration string) {
			read := scan(unenteredGapHead+namedValuePrelude+registration, nil)

			Expect(read.unresolvedHandlerGaps).To(Equal(1), "%+v", read.report.ProjectCoverage.Diagnostics)
			Expect(read.report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("incomplete"))
			Expect(read.strictExit).To(Equal(0))
			Expect(read.allClear).To(BeFalse())
			expectIncompleteReading(read)
		},
		Entry("a name bound to an array of handlers", "server.get(\"/x\", chain);\n"),
		Entry("a name bound to an array, in parentheses", "server.get(\"/x\", (chain));\n"),
		Entry("a name bound to an array, asserted to any", "server.get(\"/x\", chain as any);\n"),
		Entry("a value typed as an array of handlers", "server.get(\"/x\", typedChain);\n"),
		Entry("an object whose handler is a name bound to an array", "server.get(\"/x\", { handler: chain });\n"),
		Entry("a name bound to an array on an optional-chained receiver", "maybe?.get(\"/x\", chain);\n"),
		Entry("a value typed as a union with a handler", "server.get(\"/x\", either);\n"),
		Entry("a conditional with a handler in one branch", "server.get(\"/x\", cond ? h : auth);\n"),
		Entry("a conditional beside a number", "server.get(\"/x\", cond ? h : 1);\n"),
	)

	DescribeTable("a name bound to nothing a framework runs stays complete",
		func(registration string) {
			read := scan(unenteredGapHead+namedValuePrelude+registration, nil)

			Expect(read.unresolvedHandlerGaps).To(Equal(0), "%+v", read.report.ProjectCoverage.Diagnostics)
			Expect(read.report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("complete"))
		},
		Entry("a name bound to an empty array", "server.get(\"/x\", emptyList);\n"),
		Entry("a name bound to an array of numbers", "server.get(\"/x\", numberList);\n"),
		Entry("a conditional of numbers", "server.get(\"/x\", cond ? 1 : 2);\n"),
		Entry("an object whose handler is a name bound to numbers", "server.get(\"/x\", { handler: numberList });\n"),
	)

	It("a name bound to an array of numbers on a client call with a computed URL keeps the all-clear", func() {
		read := scan(handlerLikeHead+handlerLikeClients+"const headers = [1, 2];\nclient.get(base + \"/u\", headers);\n", nil)

		Expect(read.unresolvedHandlerGaps).To(Equal(0), "%+v", read.report.ProjectCoverage.Diagnostics)
		Expect(read.allClear).To(BeTrue())
	})

	Describe("use calls read the same definition", func() {
		const useApp = "interface App {\n  use(...handlers: unknown[]): void;\n}\ndeclare const app: App;\n" +
			"import cors from \"cors\";\nfunction makeMw(): (req: unknown, res: unknown, next: () => void) => void {\n  return auth;\n}\n" +
			"declare const router: { (req: unknown, res: unknown, next: () => void): void; get(path: string, ...handlers: unknown[]): void };\n"

		DescribeTable("a handler in an array, a spread, parentheses or an assertion raises the gap",
			func(registration string) {
				read := scan(unenteredGapHead+namedValuePrelude+useApp+registration, nil)

				Expect(read.unresolvedHandlerGaps).To(Equal(1), "%+v", read.report.ProjectCoverage.Diagnostics)
				Expect(read.report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("incomplete"))
				Expect(read.strictExit).To(Equal(0))
				expectIncompleteReading(read)
			},
			Entry("an array of one middleware", "app.use([auth]);\n"),
			Entry("an array of a middleware and a handler", "app.use([auth, h]);\n"),
			Entry("a spread of a name bound to an array", "app.use(...chain);\n"),
			Entry("a middleware in parentheses", "app.use((auth));\n"),
			Entry("a middleware asserted to a handler type", "app.use(auth as Handler);\n"),
			Entry("an array of a first-party factory call", "app.use([makeMw()]);\n"),
			Entry("a name bound to an array", "app.use(chain);\n"),
			Entry("an array with a package call and a handler", "app.use([cors(), h]);\n"),
			Entry("a path and an array", "app.use(\"/api\", [auth, h]);\n"),
		)

		DescribeTable("a router held in a name and a package call stay silent",
			func(registration string) {
				read := scan(unenteredGapHead+namedValuePrelude+useApp+registration, nil)

				Expect(read.unresolvedHandlerGaps).To(Equal(0), "%+v", read.report.ProjectCoverage.Diagnostics)
				Expect(read.report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("complete"))
			},
			Entry("a router with a path", "app.use(\"/api\", router);\n"),
			Entry("a package call", "app.use(cors());\n"),
			Entry("an array of package calls", "app.use([cors(), cors()]);\n"),
		)

		It("a package call beside a handler in an array names the handler only", func() {
			read := scan(unenteredGapHead+namedValuePrelude+useApp+"app.use([cors(), h]);\n", nil)

			Expect(read.unresolvedHandlerGaps).To(Equal(1), "%+v", read.report.ProjectCoverage.Diagnostics)
		})
	})

	Describe("a name that refers back to itself ends the reading", func() {
		const cycles = namedValueArrayLib + "declare const server: any;\n" + "const base: string = String(process.argv[2]);\n" +
			unenteredGapNamed + "type Handler = (req: unknown, res: unknown) => void;\n"

		DescribeTable("a cycle contributes nothing, and no handler position makes the project backend unavailable",
			func(declarations, registration string, gaps int) {
				read := scan(unenteredGapHead+cycles+declarations+registration, nil)

				Expect(read.report.ProjectCoverage.Diagnostics).NotTo(ContainElement(HaveField("Code", "project_backend_unavailable")))
				Expect(read.strictExit).To(Equal(0))
				Expect(read.unresolvedHandlerGaps).To(Equal(gaps), "%+v", read.report.ProjectCoverage.Diagnostics)
			},
			Entry("an array that spreads itself", "var loop = [...loop];\n", "server.get(base + \"/x\", ...loop);\n", 0),
			Entry("two arrays that spread each other", "var first = [...second];\nvar second = [...first];\n", "server.get(base + \"/x\", ...first);\n", 0),
			Entry("an array that spreads itself beside a handler", "var loop = [...loop, h];\n", "server.get(base + \"/x\", ...loop);\n", 1),
			Entry("an array declared as handlers that spreads itself, which its type says holds handlers", "var loop: Handler[] = [...loop];\n", "server.get(base + \"/x\", ...loop);\n", 1),
			Entry("two arrays that spread each other beside a handler", "var first = [...second, h];\nvar second = [...first];\n", "server.get(base + \"/x\", first);\n", 1),
		)
	})
})
