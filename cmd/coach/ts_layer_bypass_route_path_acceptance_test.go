package main

import (
	"strconv"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

const unreadRoutePathGapCode = "ts_reachability_unread_route_path_gap"

func unreadRoutePathMessage(file, call string, line int) string {
	return file + ": " + call + " at line " + strconv.Itoa(line) + " registers handlers at a path the scan could not read, so they were not searched. " +
		"To clear this, write the path as a string literal or a const, or run without --fail-on-incomplete-coverage, or remove required_layer, which turns the bypass search off."
}

func projectDiagnosticMessages(report *codesignal.Report, code string) []string {
	var found []string
	for _, diagnostic := range report.ProjectCoverage.Diagnostics {
		if diagnostic.Code == code {
			found = append(found, diagnostic.Path+": "+diagnostic.Message)
		}
	}
	return found
}

// typedRouterSource registers getUsers, whose body calls the data layer directly, on a router typed by express's vendored
// declarations, at the path expression registration writes.
func typedRouterSource(declarations, registration string) string {
	return untracedSource(
		`import type { Router } from "express";`,
		`import { PrismaClient } from "@prisma/client";`,
		``,
		`const prisma = new PrismaClient();`,
		declarations,
		`async function getUsers(req: unknown, res: unknown): Promise<void> {`,
		`  await prisma.user.findMany();`,
		`  console.log(req, res);`,
		`}`,
		`export function registerUsers(router: Router, routePath: string, id: string): void {`,
		`  console.log(routePath, id);`,
		"  "+registration,
		`}`,
	)
}

var _ = Describe("coach codesignal --project-language typescript reads a route path that is not a string literal (#1192 Key B)", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	scan := func(source string, extra ...string) (*codesignal.Report, []byte, int) {
		GinkgoHelper()
		repo := newTempGitRepo()
		commitUntracedRouteLab(repo, "pkg/handlers/register.ts", source, true)
		args := append([]string{"--project-config", "project.json", "--project-language", "typescript", "--no-interactive", "--fail-on-incomplete-coverage"}, extra...)
		stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, append(args, "--format=json")...)
		Expect(stdout).NotTo(BeEmpty(), "stderr: %s", stderr)
		text, _, _ := runCoachCodesignalBaselineRaw(repo, args...)
		return decodeCoachReport(stdout), text, exitCode
	}

	DescribeTable("searches a typed route whose path the types or the template's head show to be a route path, and finds its bypass",
		func(declarations, registration string) {
			report, _, exitCode := scan(typedRouterSource(declarations, registration))

			Expect(layerBypassChangeCount(report)).To(Equal(1))
			Expect(projectDiagnosticMessages(report, unreadRoutePathGapCode)).To(BeEmpty())
			Expect(report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("complete"))
			Expect(exitCode).To(Equal(0))
		},
		Entry("g1: a const path", `const USERS = "/users";`, `router.get(USERS, getUsers);`),
		Entry("g2: a template literal whose text starts with a slash", ``, "router.get(`/users/${id}`, getUsers);"),
	)

	DescribeTable("names a typed route whose path it cannot read, leaves the bypass search incomplete and exits 3",
		func(declarations, registration, call string) {
			report, text, exitCode := scan(typedRouterSource(declarations, registration))

			Expect(projectDiagnosticMessages(report, unreadRoutePathGapCode)).To(Equal([]string{
				"pkg/handlers/register.ts: " + unreadRoutePathMessage("pkg/handlers/register.ts", call, 12),
			}))
			Expect(report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("incomplete"))
			Expect(exitCode).To(Equal(3))
			firstScreen := strings.SplitN(string(text), "\n\n", 2)[0]
			Expect(firstScreen).To(ContainSubstring("at least 1 route-shaped call whose path could not be read was not searched"))
			Expect(firstScreen).NotTo(ContainSubstring("no direct bypass found"))
		},
		Entry("g3: a path passed in as a string", ``, `router.get(routePath, getUsers);`, "router.get(routePath)"),
		Entry("g4: a template literal that starts with a substitution", `const BASE = "/api";`, "router.get(`${BASE}/users`, getUsers);", "router.get(`${BASE}/users`)"),
		Entry("N4: a path cast to any", ``, `router.get(routePath as any, getUsers);`, "router.get(routePath as any)"),
		Entry("N4: a path typed as a union of strings", `declare const either: "/users" | "/people";`, `router.get(either, getUsers);`, "router.get(either)"),
		Entry("K3: an array of paths held in a variable", `declare const paths: string[];`, `router.get(paths, getUsers);`, "router.get(paths)"),
	)

	DescribeTable("K3: searches a typed route whose path is an array of route paths or a regular expression, and finds its bypass",
		func(registration string) {
			report, _, exitCode := scan(typedRouterSource(``, registration))

			Expect(layerBypassChangeCount(report)).To(Equal(1))
			Expect(projectDiagnosticMessages(report, unreadRoutePathGapCode)).To(BeEmpty())
			Expect(exitCode).To(Equal(0))
		},
		Entry("an array literal of paths", `router.get(["/users", "/people"], getUsers);`),
		Entry("a regular expression literal", `router.get(/^\/users$/, getUsers);`),
	)

	It("K2: names a typed router imported from another file, whose path it cannot read, though the registering file imports no express", func() {
		repo := newTempGitRepo()
		commitUntracedRouteLab(repo, "pkg/handlers/register.ts", untracedSource(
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
		), true)
		commitFile(repo, "pkg/handlers/router.ts", "import express from \"express\";\n\nexport const router = express();\n")
		stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, "--project-config", "project.json", "--project-language", "typescript", "--no-interactive", "--format=json", "--fail-on-incomplete-coverage")
		Expect(stdout).NotTo(BeEmpty(), "stderr: %s", stderr)
		report := decodeCoachReport(stdout)

		Expect(projectDiagnosticMessages(report, unreadRoutePathGapCode)).To(Equal([]string{
			"pkg/handlers/register.ts: " + unreadRoutePathMessage("pkg/handlers/register.ts", "router.get(routePath)", 10),
		}))
		Expect(exitCode).To(Equal(3))
	})

	It("N4: raises no unread-path gap for a typed use whose path it cannot read, since use is not a route the search enters", func() {
		report, _, _ := scan(typedRouterSource(
			`function mw(req: unknown, res: unknown, next: () => void): void {`+"\n"+`  next();`+"\n"+`}`,
			`router.use(routePath, mw);`,
		))

		Expect(projectDiagnosticMessages(report, unreadRoutePathGapCode)).To(BeEmpty())
	})

	DescribeTable("names a route-shaped call with a non-literal path on an untraced receiver",
		func(registration, call string) {
			report, _, exitCode := scan(untracedSource(
				`import express from "express";`,
				``,
				`export const app = express;`,
				`const USERS = "/users";`,
				`function list(req: unknown, res: unknown): void {`,
				`  console.log(req, res);`,
				`}`,
				`export function mount(server: any, id: string): void {`,
				"  "+registration,
				`}`,
			))

			Expect(untracedRouteGaps(report)).To(Equal([]string{"pkg/handlers/register.ts: " + untracedRouteMessage("pkg/handlers/register.ts", call, 9)}))
			Expect(exitCode).To(Equal(3))
		},
		Entry("g5: a const path on an any-typed receiver", `server.get(USERS, list);`, "server.get(USERS)"),
		Entry("g6: a template path on an any-typed receiver", "server.get(`/users/${id}`, list);", "server.get(`/users/${id}`)"),
	)

	It("e1: counts a typed cache read with a string key as a route registration, as #1230 defines one, so its callback the search cannot enter is named and the strict run still exits 0", func() {
		report, _, exitCode := scan(typedRouterSource(
			untracedSource(
				`interface Cache {`,
				`  get(key: string, load: () => unknown): unknown;`,
				`}`,
				`declare const cache: Cache;`,
				`declare const callbacks: { load: () => unknown };`,
				`export function load(): unknown {`,
				`  return cache.get("k", callbacks.load);`,
				`}`,
			),
			`router.get("/users", getUsers);`,
		))

		Expect(projectDiagnosticMessages(report, "ts_reachability_unresolved_handler_gap")).To(HaveLen(1))
		Expect(layerBypassChangeCount(report)).To(Equal(1))
		Expect(report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("incomplete"))
		Expect(exitCode).To(Equal(0), "the unread-handler cause is exempt from the strict flag in this release")
	})

	It("e2: names a typed cache read whose key is a string variable in a file that imports express, a known residual false alarm", func() {
		report, _, exitCode := scan(typedRouterSource(
			untracedSource(
				`interface Cache {`,
				`  get(key: string, load: () => unknown): unknown;`,
				`}`,
				`declare const cache: Cache;`,
				`export function load(key: string): unknown {`,
				`  return cache.get(key, () => 1);`,
				`}`,
			),
			`router.get("/users", getUsers);`,
		))

		Expect(projectDiagnosticMessages(report, unreadRoutePathGapCode)).To(Equal([]string{
			"pkg/handlers/register.ts: " + unreadRoutePathMessage("pkg/handlers/register.ts", "cache.get(key)", 10),
		}))
		Expect(layerBypassChangeCount(report)).To(Equal(1))
		Expect(exitCode).To(Equal(3))
	})
})
