package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("A config member whose type can hold a function without naming one is not data: the bypass search counts it as not searched", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	DescribeTable("a member typed object, {}, a list of any, unknown or functions, or a constructor makes the config an unsearched handler, in the optional slot of a route or a client call",
		func(file string) {
			repo := boundedBypassRepo(map[string]string{"pkg/handlers/shape.ts": file})
			args := []string{"--project-config", "project.json", "--project-language", "typescript", "--fail-on-incomplete-coverage"}
			jsonOut, _, exitCode := runCoachCodesignalBaselineRaw(repo, append(append([]string{}, args...), "--format=json")...)
			text, _, _ := runCoachCodesignalBaselineRaw(repo, append(append([]string{}, args...), "--format=text")...)
			report := decodeCoachReport(jsonOut)

			Expect(exitCode).To(Equal(0), "changed by the strict exclusion (unread route handlers do not fail the strict flag in this release): strict flag, stdout: %.600s", text)
			Expect(containsProjectModelDiagnosticCode(report.ProjectCoverage.Diagnostics, argShapeUnentered)).To(BeTrue(), "%+v", report.ProjectCoverage.Diagnostics)
			Expect(report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("incomplete"))
			Expect(string(text)).NotTo(ContainSubstring("no direct bypass found"), "%s", text)
			Expect(string(text)).NotTo(ContainSubstring("no direct layer bypass found"), "%s", text)
		},
		Entry("W1: a route's options with a handler member typed object",
			argShapeRoute("opts?: { handler?: object }", "const opts: { handler?: object } = { handler: bad };\napp.get(\"/x\", opts);\n")),
		Entry("W2: a route's options with a handler member typed {}",
			argShapeRoute("opts?: { handler?: {} }", "const opts: { handler?: {} } = { handler: bad };\napp.get(\"/x\", opts);\n")),
		Entry("W3: a route's options with a hooks member typed any[]",
			argShapeRoute("opts?: { preHandler?: any[] }", "const opts: { preHandler?: any[] } = { preHandler: [bad] };\napp.get(\"/x\", opts);\n")),
		Entry("W4: a route's options with a hooks member typed unknown[]",
			argShapeRoute("opts?: { preHandler?: unknown[] }", "const opts: { preHandler?: unknown[] } = { preHandler: [bad] };\napp.get(\"/x\", opts);\n")),
		Entry("W5: a route's options returned by a call, with a handler member typed object",
			argShapeRoute("opts?: { handler?: object }", "declare function make(): { handler: object };\napp.get(\"/x\", make());\n")),
		Entry("W6: a route's options with a handler member typed as a constructor",
			argShapeRoute("opts?: { handler?: new () => unknown }", "declare class Made {}\nconst opts: { handler?: new () => unknown } = { handler: Made };\napp.get(\"/x\", opts);\n")),
		Entry("W7: a client config with a member typed object",
			argShapeAxios("{ timeout?: number }", "declare const config: { cb: object };\naxios.post(\"/x\", { a: 1 }, config);\n")),
		Entry("W8: a client config with a member typed {}",
			argShapeAxios("{ timeout?: number }", "declare const config: { cb: {} };\naxios.post(\"/x\", { a: 1 }, config);\n")),
		Entry("W9: a client config with a member typed any[]",
			argShapeAxios("{ timeout?: number }", "declare const config: { cbs: any[] };\naxios.post(\"/x\", { a: 1 }, config);\n")),
		Entry("W10: a client config with a member typed unknown[]",
			argShapeAxios("{ timeout?: number }", "declare const config: { cbs: unknown[] };\naxios.post(\"/x\", { a: 1 }, config);\n")),
		Entry("W11: a client config with a member typed as a constructor",
			argShapeAxios("{ timeout?: number }", "declare const config: { cb: new () => unknown };\naxios.post(\"/x\", { a: 1 }, config);\n")),
		Entry("W12: a client config with a member typed as a class value",
			argShapeAxios("{ timeout?: number }", "declare class Klass {}\ndeclare const config: { cb: typeof Klass };\naxios.post(\"/x\", { a: 1 }, config);\n")),
		Entry("W13: a route's options constant that holds an inferred array of functions",
			argShapeRoute("opts?: { preHandler?: ("+argShapeHandlerFn+")[] }", "const opts = { preHandler: [bad] };\napp.get(\"/x\", opts);\n")),
		Entry("W14: a route's options with a hooks member annotated as an array of functions",
			argShapeRoute("opts?: { preHandler?: ("+argShapeHandlerFn+")[] }", "const opts: { preHandler: ("+argShapeHandlerFn+")[] } = { preHandler: [bad] };\napp.get(\"/x\", opts);\n")),
		Entry("W15: a route's options declared with a hooks member that is an array of functions",
			argShapeRoute("opts?: { preHandler?: ("+argShapeHandlerFn+")[] }", "declare const opts: { preHandler: ("+argShapeHandlerFn+")[] };\napp.get(\"/x\", opts);\n")),
		Entry("W16: a route's options constant whose hooks member is an array held in another constant",
			argShapeRoute("opts?: { preHandler?: ("+argShapeHandlerFn+")[] }", "const chain = [bad];\nconst opts = { preHandler: chain };\napp.get(\"/x\", opts);\n")),
		Entry("W17: an array of handlers held in a variable, into an optional array parameter",
			argShapeRoute("opts?: ("+argShapeHandlerFn+")[]", "declare const opts: ("+argShapeHandlerFn+")[];\napp.get(\"/x\", opts);\n")),
		Entry("W18: a client config with a member that is an array of functions",
			argShapeAxios("{ timeout?: number }", "declare const config: { cbs: (() => void)[] };\naxios.post(\"/x\", { a: 1 }, config);\n")),
		Entry("W19: a client config with a member that is a readonly array of functions",
			argShapeAxios("{ timeout?: number }", "declare const config: { cbs: readonly (() => void)[] };\naxios.post(\"/x\", { a: 1 }, config);\n")),
		Entry("W20: a client config with a member that is an array of arrays of functions",
			argShapeAxios("{ timeout?: number }", "declare const config: { cbs: (() => void)[][] };\naxios.post(\"/x\", { a: 1 }, config);\n")),
	)
})
