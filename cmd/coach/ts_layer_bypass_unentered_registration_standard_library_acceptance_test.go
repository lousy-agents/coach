package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// Without the standard library declarations a type checker has no Array, Promise or Function: a value typed by one reads as
// nothing, so the search cannot say whether a registration hands the framework a handler. The scan says so once, as a cause of
// its own, and only when such a registration is there to be unjudged (the strategist's ruling on #1265).

const (
	standardLibraryCause   = "ts_reachability_standard_library_gap"
	standardLibraryMessage = "standard library types were not available, so route handler forms that depend on them were not judged"
)

const standardLibraryPrelude = "type Handler = (req: unknown, res: unknown) => void;\ntype Chain = Handler[];\n" + unenteredGapNamed +
	"declare function load(): Promise<Handler>;\ndeclare function loadAll(): Promise<Handler[]>;\nfunction mk(): Handler[] {\n  return [h];\n}\n" +
	"declare const server: any;\ndeclare const loose: any;\nconst base: string = String(process.argv[2]);\n" +
	"interface App {\n  use(...handlers: unknown[]): void;\n}\ndeclare const app: App;\n"

var _ = Describe("a registration the search cannot judge without the standard library reads incomplete, once (#1265)", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	scan := func(source string, extra map[string]string) unenteredGapReading {
		GinkgoHelper()
		repo := unenteredGapRepo(source, extra)
		removeStandardLibrary(repo)
		return unenteredGapReadRepo(repo)
	}
	causes := func(read unenteredGapReading) int {
		GinkgoHelper()
		return countProjectModelDiagnosticCode(read.report.ProjectCoverage.Diagnostics, standardLibraryCause)
	}

	DescribeTable("a handler form that needs the standard library to be judged",
		func(declarations, registration string) {
			read := scan(unenteredGapHead+standardLibraryPrelude+declarations+registration, nil)

			Expect(causes(read)).To(Equal(1), "%+v", read.report.ProjectCoverage.Diagnostics)
			Expect(read.report.ProjectCoverage.Diagnostics).To(ContainElement(And(HaveField("Code", standardLibraryCause), HaveField("Message", standardLibraryMessage))))
			Expect(read.report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("incomplete"))
			Expect(read.allClear).To(BeFalse())
			Expect(read.strictExit).To(Equal(0))
			Expect(read.strictExempt).To(BeTrue())
			Expect(read.text).To(ContainSubstring(unenteredGapIncompleteHeadline))
			Expect(read.text).To(ContainSubstring(standardLibraryMessage))
			Expect(read.strictText).To(ContainSubstring(unenteredGapStrictLine))
		},
		Entry("an Array<Handler> name", "declare const named: Array<Handler>;\n", "server.get(base + \"/x\", named);\n"),
		Entry("a name typed by an alias of an array", "declare const named: Chain;\n", "server.get(base + \"/x\", named);\n"),
		Entry("a ReadonlyArray<Handler> name", "declare const named: ReadonlyArray<Handler>;\n", "server.get(base + \"/x\", named);\n"),
		Entry("a name declared as an array of handlers and bound to an empty array", "let named: Handler[] = [];\n", "server.get(base + \"/x\", named);\n"),
		Entry("a spread of a call that returns an array of handlers", "", "server.get(base + \"/x\", ...mk());\n"),
		Entry("a spread of a name typed as an array of handlers", "declare const named: Handler[];\n", "server.get(base + \"/x\", ...named);\n"),
		Entry("the global Function type", "declare const named: Function;\n", "server.get(base + \"/x\", named);\n"),
		Entry("an object whose handler is typed as an array", "declare const opts: { handler: Handler[] };\n", "server.get(base + \"/x\", opts);\n"),
		Entry("an awaited promise of a handler", "", "async function mount(): Promise<void> {\n  server.get(base + \"/x\", await load());\n}\n"),
		Entry("an awaited promise of an array of handlers", "", "async function mount(): Promise<void> {\n  server.get(base + \"/x\", await loadAll());\n}\n"),
		Entry("a use call handed a name typed as an array of handlers", "declare const named: Handler[];\n", "app.use(named);\n"),
		Entry("a use call handed a path and a name typed as an array of handlers", "declare const named: Handler[];\n", "app.use(\"/api\", named);\n"),
	)

	It("several such registrations raise the cause once", func() {
		read := scan(unenteredGapHead+standardLibraryPrelude+"declare const named: Handler[];\nserver.get(base + \"/x\", named);\nserver.get(base + \"/y\", ...named);\napp.use(named);\n", nil)

		Expect(causes(read)).To(Equal(1), "%+v", read.report.ProjectCoverage.Diagnostics)
	})

	It("a registration the search does read beside one it cannot judge raises both", func() {
		read := scan(unenteredGapHead+standardLibraryPrelude+"declare const named: Handler[];\nserver.get(base + \"/x\", named);\nserver.get(base + \"/y\", h);\n", nil)

		Expect(causes(read)).To(Equal(1), "%+v", read.report.ProjectCoverage.Diagnostics)
		Expect(read.unresolvedHandlerGaps).To(Equal(1), "%+v", read.report.ProjectCoverage.Diagnostics)
	})

	DescribeTable("a project with nothing the search cannot judge reads as it did, with no cause",
		func(declarations, registration string, gaps int) {
			read := scan(unenteredGapHead+standardLibraryPrelude+declarations+registration, nil)

			Expect(causes(read)).To(Equal(0), "%+v", read.report.ProjectCoverage.Diagnostics)
			Expect(read.unresolvedHandlerGaps).To(Equal(gaps), "%+v", read.report.ProjectCoverage.Diagnostics)
		},
		Entry("no registration at all", "", "export const nothing = 1;\n", 0),
		Entry("a handler the search reads syntactically", "", "server.get(base + \"/x\", h);\n", 1),
		Entry("a name bound to an array of handlers", "const chain = [h];\n", "server.get(base + \"/x\", chain);\n", 1),
		Entry("a name bound to an array of numbers", "const numbers = [1, 2];\n", "server.get(base + \"/x\", numbers);\n", 0),
		Entry("a name typed as any, which no library would change", "", "server.get(base + \"/x\", loose);\n", 0),
		Entry("a client config typed as an object without a handler", "declare const cfg: { headers: object };\ndeclare const client: { get(url: string, options?: unknown): void };\n", "client.get(base + \"/u\", cfg);\n", 0),
	)
})
