package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

// genericRouterSource registers getUsers, whose body calls the data layer directly, inside signature, at line 10.
func genericRouterSource(signature string) string {
	return untracedSource(
		`import type { Router } from "express";`,
		`import { PrismaClient } from "@prisma/client";`,
		``,
		`const prisma = new PrismaClient();`,
		`async function getUsers(req: unknown, res: unknown): Promise<void> {`,
		`  await prisma.user.findMany();`,
		`  console.log(req, res);`,
		`}`,
		signature,
		`  router.get(p, getUsers);`,
		`}`,
	)
}

// registerFromTypesFile registers getUsers on a receiver typed by pkg/handlers/types.ts, in a file that imports no express,
// at line 10.
func registerFromTypesFile(declaration, registration string) string {
	return untracedSource(
		`import { PrismaClient } from "@prisma/client";`,
		`import type { AppRouter } from "./types";`,
		``,
		`const prisma = new PrismaClient();`,
		`async function getUsers(req: unknown, res: unknown): Promise<void> {`,
		`  await prisma.user.findMany();`,
		`  console.log(req, res);`,
		`}`,
		declaration,
		"  "+registration,
		`}`,
	)
}

var _ = Describe("coach codesignal --project-language typescript names a route whose path or receiver type it reads only through a type (#1192 Key B)", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	scan := func(files map[string]string, vendorExpress bool) (*codesignal.Report, int) {
		GinkgoHelper()
		repo := newTempGitRepo()
		commitUntracedRouteLab(repo, "pkg/handlers/register.ts", files["pkg/handlers/register.ts"], vendorExpress)
		for name, source := range files {
			if name != "pkg/handlers/register.ts" {
				commitFile(repo, name, source)
			}
		}
		stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, "--project-config", "project.json", "--project-language", "typescript", "--no-interactive", "--format=json", "--fail-on-incomplete-coverage")
		Expect(stdout).NotTo(BeEmpty(), "stderr: %s", stderr)
		return decodeCoachReport(stdout), exitCode
	}

	DescribeTable("B1: a path typed by a type parameter or an indexed type is unread, not other",
		func(signature string) {
			report, exitCode := scan(map[string]string{"pkg/handlers/register.ts": genericRouterSource(signature)}, true)

			Expect(projectDiagnosticMessages(report, unreadRoutePathGapCode)).To(Equal([]string{
				"pkg/handlers/register.ts: " + unreadRoutePathMessage("pkg/handlers/register.ts", "router.get(p)", 10),
			}))
			Expect(exitCode).To(Equal(3))
		},
		Entry("a type parameter constrained to string", `export function reg<T extends string>(router: Router, p: T): void {`),
		Entry("a type parameter constrained to a route literal", `export function reg<T extends "/users">(router: Router, p: T): void {`),
		Entry("a key of a config type", `interface Cfg { users: number } export function reg<K extends keyof Cfg>(router: Router, p: K): void {`),
		Entry("an indexed access type", `interface Cfg { path: string } export function reg<C extends Cfg>(router: Router, p: C["path"]): void {`),
	)

	DescribeTable("B2: a receiver whose method express's declarations give, through a type of the user's, is traced",
		func(types, declaration, registration, call string) {
			report, exitCode := scan(map[string]string{
				"pkg/handlers/types.ts":    types,
				"pkg/handlers/register.ts": registerFromTypesFile(declaration, registration),
			}, true)

			Expect(projectDiagnosticMessages(report, unreadRoutePathGapCode)).To(Equal([]string{
				"pkg/handlers/register.ts: " + unreadRoutePathMessage("pkg/handlers/register.ts", call, 10),
			}))
			Expect(exitCode).To(Equal(3))
		},
		Entry("an interface that extends Router",
			"import type { Router } from \"express\";\n\nexport interface AppRouter extends Router {\n  name: string;\n}\n",
			`export function reg(r: AppRouter, p: string): void {`, `r.get(p, getUsers);`, "r.get(p)"),
		Entry("an intersection with Router, reached through a class field",
			"import type { Router } from \"express\";\n\nexport type AppRouter = Router & { name: string };\n",
			`export class Api { constructor(private r: AppRouter) {} mount(p: string): void {`, `this.r.get(p, getUsers);`, "this.r.get(p)"),
		Entry("a template literal type path on an interface that extends Router",
			"import type { Router } from \"express\";\n\nexport interface AppRouter extends Router {\n  name: string;\n}\n",
			`export function reg(r: AppRouter, p: string): void {`, "r.get(p as `/${string}`, getUsers);", "r.get(p as `/${string}`)"),
	)

	It("N1: traces a router whose types come from committed @types/express and @types/express-serve-static-core stubs", func() {
		report, exitCode := scan(map[string]string{
			"vendor/types-express/package.json": `{"name":"@types/express","types":"index.d.ts"}`,
			"vendor/types-express/index.d.ts": "import type { Router as CoreRouter } from \"express-serve-static-core\";\n\n" +
				"export interface Router extends CoreRouter {}\n\ndeclare function express(): Router;\nexport default express;\n",
			"vendor/types-express-serve-static-core/package.json": `{"name":"@types/express-serve-static-core","types":"index.d.ts"}`,
			"vendor/types-express-serve-static-core/index.d.ts":   "export interface Router {\n  get(path: string, ...handlers: Array<(req: unknown, res: unknown) => unknown>): void;\n}\n",
			"pkg/handlers/router.ts":                              "import express from \"express\";\n\nexport const router = express();\n",
			"pkg/handlers/register.ts": untracedSource(
				`import { PrismaClient } from "@prisma/client";`,
				`import { router } from "./router";`,
				``,
				`const prisma = new PrismaClient();`,
				`async function getUsers(req: unknown, res: unknown): Promise<void> {`,
				`  await prisma.user.findMany();`,
				`  console.log(req, res);`,
				`}`,
				`export function registerUsers(routePath: string): void {`,
				`  router.get(routePath, getUsers);`,
				`}`,
			),
		}, false)

		Expect(frameworkTypesMessages(report)).To(BeEmpty(), "the committed @types stubs resolve express's types")
		Expect(projectDiagnosticMessages(report, unreadRoutePathGapCode)).To(Equal([]string{
			"pkg/handlers/register.ts: " + unreadRoutePathMessage("pkg/handlers/register.ts", "router.get(routePath)", 10),
		}))
		Expect(exitCode).To(Equal(3))
	})
})
