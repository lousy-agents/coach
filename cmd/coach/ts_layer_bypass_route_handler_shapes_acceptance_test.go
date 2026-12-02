package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

// handlerShapeSource registers getUsers, whose body calls the data layer directly, with registration at line 11; header is
// the file's first line and receiver declares what registration registers on.
func handlerShapeSource(header, receiver, registration string) string {
	return untracedSource(
		header,
		`import { PrismaClient } from "@prisma/client";`,
		``,
		`const prisma = new PrismaClient();`,
		`export async function getUsers(req: unknown, res: unknown): Promise<void> {`,
		`  await prisma.user.findMany();`,
		`  console.log(req, res);`,
		`}`,
		`const chain = [getUsers];`,
		receiver,
		"  "+registration,
		`}`,
	)
}

var _ = Describe("coach codesignal --project-language typescript names a route-shaped call whose handler is passed in an array, a spread or options (#1192 Key A)", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	scan := func(register string, extra map[string]string) (*codesignal.Report, int) {
		GinkgoHelper()
		repo := newTempGitRepo()
		commitUntracedRouteLab(repo, "pkg/handlers/register.ts", register, true)
		for name, source := range extra {
			commitFile(repo, name, source)
		}
		stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, "--project-config", "project.json", "--project-language", "typescript", "--no-interactive", "--format=json", "--fail-on-incomplete-coverage")
		Expect(stdout).NotTo(BeEmpty(), "stderr: %s", stderr)
		return decodeCoachReport(stdout), exitCode
	}

	DescribeTable("a typed router whose path it cannot read raises the unread-path gap",
		func(header, receiver, registration, call string, extra map[string]string) {
			report, exitCode := scan(handlerShapeSource(header, receiver, registration), extra)

			Expect(projectDiagnosticMessages(report, unreadRoutePathGapCode)).To(Equal([]string{
				"pkg/handlers/register.ts: " + unreadRoutePathMessage("pkg/handlers/register.ts", call, 11),
			}))
			Expect(exitCode).To(Equal(3))
		},
		Entry("handlers in an array, in a file that imports express",
			`import type { Router } from "express";`, `export function reg(router: Router, p: string): void {`, `router.get(p, [getUsers]);`, "router.get(p)", nil),
		Entry("handlers in an array, on a router imported from another file",
			`import { router } from "./router";`, `export function reg(p: string): void {`, `router.get(p, [getUsers]);`, "router.get(p)",
			map[string]string{"pkg/handlers/router.ts": "import express from \"express\";\n\nexport const router = express();\n"}),
		Entry("handlers spread from an array",
			`import type { Router } from "express";`, `export function reg(router: Router, p: string): void {`, `router.get(p, ...chain);`, "router.get(p)", nil),
		Entry("a handler in route options, on a router whose method takes them",
			`import type { Router } from "express";`,
			`export interface OptionsRouter extends Router { get(path: string, options: { handler: (req: unknown, res: unknown) => unknown }): void } export function reg(router: OptionsRouter, p: string): void {`,
			`router.get(p, { handler: getUsers });`, "router.get(p)", nil),
		Entry("a route path array with an element it cannot read",
			`import type { Router } from "express";`, `export function reg(router: Router, p: string): void {`, `router.get(["/users", p], getUsers);`, `router.get(["/users", p])`, nil),
	)

	It("names handlers in an array on an any-typed receiver as untraced", func() {
		report, exitCode := scan(handlerShapeSource(`import express from "express";`, `export const app = express; export function mount(server: any, p: string): void {`, `server.get(p, [getUsers]);`), nil)

		Expect(untracedRouteGaps(report)).To(Equal([]string{"pkg/handlers/register.ts: " + untracedRouteMessage("pkg/handlers/register.ts", "server.get(p)", 11)}))
		Expect(exitCode).To(Equal(3))
	})

	It("raises no untraced gap for an HTTP client's config with a function in it on an any-typed client", func() {
		report, _ := scan(handlerShapeSource(`import express from "express";`, `export const app = express; export function fetch(client: any): void {`,
			`client.get("/api/x", { validateStatus: (status: number) => status < 500 });`), nil)

		Expect(untracedRouteGaps(report)).To(BeEmpty())
	})
})
