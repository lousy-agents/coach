package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

const (
	tsFastifyPackageJSON = `{"name":"fastify","main":"index"}`
	tsFastifyIndexTS     = "export interface FastifyInstance {\n  get(path: string, handler: (req: unknown, reply: unknown) => unknown): void;\n}\n\nexport default function fastify(): FastifyInstance {\n  return { get(): void {} };\n}\n"
)

var fastifyAnyServerSource = untracedSource(
	`import fastify from "fastify";`,
	``,
	`export const app = fastify();`,
	`function createUser(req: unknown, reply: unknown): void {`,
	`  console.log(req, reply);`,
	`}`,
	`export function mount(server: any): void {`,
	`  server.post("/users", createUser);`,
	`}`,
)

// fastify is read as a route framework the way express is: a file that imports it and sees its types has its untraced
// route-shaped calls named, and a file that imports it without its types is named by the framework-types cause (#1192).
var _ = Describe("coach codesignal --project-language typescript reads fastify as a route framework (#1192)", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	scan := func(source string, vendorFastify bool, extra ...string) (*codesignal.Report, int) {
		GinkgoHelper()
		repo := newTempGitRepo()
		commitUntracedRouteLab(repo, "pkg/handlers/register.ts", source, false)
		if vendorFastify {
			commitFile(repo, "vendor/fastify/package.json", tsFastifyPackageJSON)
			commitFile(repo, "vendor/fastify/index.ts", tsFastifyIndexTS)
			installRealTypescriptCompiler(repo, true)
		}
		args := append([]string{"--project-config", "project.json", "--project-language", "typescript", "--no-interactive"}, extra...)
		stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, append(args, "--format=json")...)
		Expect(stdout).NotTo(BeEmpty(), "stderr: %s", stderr)
		return decodeCoachReport(stdout), exitCode
	}

	It("names a call on an any-typed receiver in a file that imports fastify with its types, naming fastify and not express", func() {
		report, _ := scan(fastifyAnyServerSource, true, "--fail-on-incomplete-coverage")

		Expect(untracedRouteGaps(report)).To(HaveLen(1), "%+v", report.ProjectCoverage.Diagnostics)
		Expect(untracedRouteGaps(report)[0]).To(ContainSubstring("could not be traced to fastify"))
		Expect(untracedRouteGaps(report)[0]).NotTo(ContainSubstring("express"))
		Expect(report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("incomplete"))
	})

	It("names the framework-types cause for fastify when the file imports it and its types are absent", func() {
		report, _ := scan(fastifyAnyServerSource, false)

		Expect(frameworkTypesMessages(report)).To(Equal([]string{
			"types for fastify were not available to the scan (imported by pkg/handlers/register.ts); routes registered on it were not searched",
		}))
		Expect(untracedRouteGaps(report)).To(BeEmpty(), "the file cannot see fastify's types, so the framework cause speaks for it")
		Expect(report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("incomplete"))
	})

	DescribeTable("a route framework whose types are not installed leaves the bypass incomplete and does not fail the strict flag",
		func(source string) {
			read := unenteredGapScan(unenteredGapHead+source, nil)

			Expect(read.report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("incomplete"))
			Expect(read.allClear).To(BeFalse())
			Expect(read.strictExit).To(Equal(0), "unread route handlers do not fail the strict flag in this release, whether the types are missing or the handlers are not entered")
			Expect(read.strictExempt).To(BeTrue())
			Expect(read.strictText).To(ContainSubstring(unenteredGapStrictLine))
		},
		Entry("fastify", "import fastify from \"fastify\";\nconst app = fastify();\napp.get(\"/health\", async () => ({ ok: true }));\n"),
		Entry("express", "import express from \"express\";\nfunction register(app: ReturnType<typeof express>): void {\n  app.get(\"/health\", (req: unknown, res: unknown) => console.log(req, res));\n}\nregister(express());\n"),
	)

	It("still fails the strict flag when a data-layer package's types are missing beside a route framework's", func() {
		repo := newTempGitRepo()
		commitFrameworkTypesLab(repo, frameworkTypesLab{config: tsLayerBypassRequiredConfigJSON})
		stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, "--project-config", "project.json", "--project-language", "typescript", "--no-interactive", "--format=json", "--fail-on-incomplete-coverage")

		Expect(exitCode).To(Equal(3), "stderr: %s stdout: %s", stderr, stdout)
		Expect(frameworkTypesMessages(decodeCoachReport(stdout))).To(ConsistOf(expressTypesUnavailableMessage, prismaTypesUnavailableMessage))
	})
})
