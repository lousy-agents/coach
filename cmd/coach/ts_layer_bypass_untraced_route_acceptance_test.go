package main

import (
	"strconv"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

const untracedRouteGapCode = "ts_reachability_untraced_route_receiver_gap"

// untracedRouteMessage names the file, the call and its line, and only the remedies a row shows to work. The gap is raised
// only where the file can see express's types; where it cannot, the framework-types cause speaks for the file instead.
func untracedRouteMessage(file, call string, line int) string {
	return file + ": " + call + " at line " + strconv.Itoa(line) + " registers handlers on a receiver that could not be traced to express, so they were not searched. " +
		"To clear this, run without --fail-on-incomplete-coverage, or remove required_layer, which turns the bypass search off."
}

func untracedSource(source ...string) string { return strings.Join(source, "\n") + "\n" }

func untracedRouteGaps(report *codesignal.Report) []string {
	var gaps []string
	for _, diagnostic := range report.ProjectCoverage.Diagnostics {
		if diagnostic.Code == untracedRouteGapCode {
			gaps = append(gaps, diagnostic.Path+": "+diagnostic.Message)
		}
	}
	return gaps
}

func commitUntracedRouteLab(repo, name, source string, vendorExpress bool) {
	GinkgoHelper()
	commitFile(repo, "package.json", tsRealCompilerPackageJSON(realTypescriptVersion()))
	commitFile(repo, "tsconfig.json", tsProjectTSConfigJSON)
	commitFile(repo, "pkg/db/d.ts", tsRealDbFile)
	commitFile(repo, "pkg/service/noop.ts", tsServiceNoopFile)
	commitFile(repo, "vendor/prisma-client/package.json", tsPrismaClientPackageJSON)
	commitFile(repo, "vendor/prisma-client/index.ts", tsPrismaClientIndexTS)
	if vendorExpress {
		commitFile(repo, "vendor/express/package.json", tsExpressPackageJSON)
		commitFile(repo, "vendor/express/index.ts", tsExpressWithRouterIndexTS)
	}
	commitFile(repo, name, source)
	commitFile(repo, "project.json", tsLayerBypassRequiredConfigJSON)
	installRealTypescriptCompiler(repo, true)
}

const tsExpressWithRouterIndexTS = "export interface Router {\n  get(path: string, ...handlers: Array<(req: unknown, res: unknown) => unknown>): void;\n  use(path: string, ...handlers: Array<(req: unknown, res: unknown, next: () => void) => unknown>): void;\n}\n\nexport interface Express extends Router {}\n\nexport default function express(): Express {\n  return { get(): void {}, use(): void {} };\n}\n"

var anyServerSource = untracedSource(
	`import express from "express";`,
	``,
	`export const app = express();`,
	`function createUser(req: unknown, res: unknown): void {`,
	`  console.log(req, res);`,
	`}`,
	`export function mount(server: any): void {`,
	`  server.post("/users", createUser);`,
	`}`,
)

var injectedRouterSource = untracedSource(
	`import type { Router } from "express";`,
	`import { PrismaClient } from "@prisma/client";`,
	``,
	`const prisma = new PrismaClient();`,
	``,
	`async function getUsers(req: unknown, res: unknown): Promise<void> {`,
	`  await prisma.user.findMany();`,
	`  console.log(req, res);`,
	`}`,
	``,
	`export function registerUsers(router: Router): void {`,
	`  router.get("/users", getUsers);`,
	`}`,
)

var _ = Describe("coach codesignal --project-language typescript names each route-shaped call on a receiver it could not trace to express (#1185)", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	scan := func(name, source string, vendorExpress bool, extra ...string) (*codesignal.Report, []byte, int) {
		GinkgoHelper()
		repo := newTempGitRepo()
		commitUntracedRouteLab(repo, name, source, vendorExpress)
		args := append([]string{"--project-config", "project.json", "--project-language", "typescript", "--no-interactive"}, extra...)
		stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, append(args, "--format=json")...)
		Expect(stdout).NotTo(BeEmpty(), "stderr: %s", stderr)
		text, _, _ := runCoachCodesignalBaselineRaw(repo, args...)
		return decodeCoachReport(stdout), text, exitCode
	}

	It("names a call on an any-typed receiver, leaves the bypass search incomplete, says so on the first screen and exits 3 under --fail-on-incomplete-coverage", func() {
		report, text, exitCode := scan("pkg/handlers/register.ts", anyServerSource, true, "--fail-on-incomplete-coverage")

		Expect(exitCode).To(Equal(3))
		Expect(untracedRouteGaps(report)).To(Equal([]string{"pkg/handlers/register.ts: " + untracedRouteMessage("pkg/handlers/register.ts", `server.post("/users")`, 8)}))
		Expect(report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("incomplete"))
		firstScreen := strings.SplitN(string(text), "\n\n", 2)[0]
		Expect(firstScreen).To(ContainSubstring("at least 1 route-shaped call on a receiver not traced to express was not searched"))
		Expect(firstScreen).To(ContainSubstring("pkg/handlers/register.ts: server.post(\"/users\") at line 8"), "the first screen names the file")
		Expect(firstScreen).NotTo(ContainSubstring("route handler was not searched"), "the untraced call is not counted with the handlers the search did not enter")
	})

	It("leaves a router injected through a type-only import, with express's types absent, to the framework-types cause alone", func() {
		report, _, exitCode := scan("pkg/handlers/register.ts", injectedRouterSource, false, "--fail-on-incomplete-coverage")

		Expect(exitCode).To(Equal(0), "express's missing types leave route handlers unread, which the strict flag does not fail on in this release")
		Expect(untracedRouteGaps(report)).To(BeEmpty(), "the file cannot see express's types, so the framework cause speaks for it")
		Expect(report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("incomplete"))
		Expect(frameworkTypesMessages(report)).To(Equal([]string{
			"types for express were not available to the scan (imported by pkg/handlers/register.ts); routes registered on it were not searched",
		}))
	})

	DescribeTable("counts a re-export or a require of express as an import of it, so missing types are not a complete scan",
		func(importer, barrel, barrelSource, routes string) {
			repo := newTempGitRepo()
			commitUntracedRouteLab(repo, "pkg/handlers/r.ts", routes, false)
			if barrel != "" {
				commitFile(repo, barrel, barrelSource)
			}
			stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, "--project-config", "project.json", "--project-language", "typescript", "--no-interactive", "--format=json", "--fail-on-incomplete-coverage")

			Expect(exitCode).To(Equal(0), "express's missing types leave route handlers unread, which the strict flag does not fail on in this release; stderr: %s stdout: %.1500s", stderr, stdout)
			report := decodeCoachReport(stdout)
			Expect(frameworkTypesMessages(report)).To(Equal([]string{
				"types for express were not available to the scan (imported by " + importer + "); routes registered on it were not searched",
			}))
			Expect(report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("incomplete"))
		},
		Entry("a barrel that re-exports express's default export by name", "pkg/lib/http.ts",
			"pkg/lib/http.ts", "export { default as express } from \"express\";\n",
			untracedSource(
				`import { express } from "../lib/http";`,
				`import { PrismaClient } from "@prisma/client";`,
				``,
				`const prisma = new PrismaClient();`,
				`const app = express();`,
				`export async function getUsers(req: unknown, res: unknown): Promise<void> {`,
				`  await prisma.user.findMany();`,
				`  console.log(req, res);`,
				`}`,
				`app.get("/users", getUsers);`,
			)),
		Entry("a barrel that re-exports everything from express", "pkg/lib/http.ts",
			"pkg/lib/http.ts", "export * from \"express\";\n",
			untracedSource(
				`import { Router } from "../lib/http";`,
				``,
				`export const router = Router();`,
			)),
		Entry("a CommonJS require of express in a TypeScript file", "pkg/handlers/r.ts", "", "",
			untracedSource(
				`declare function require(name: string): any;`,
				`const express = require("express");`,
				``,
				`export const app = express();`,
			)),
	)

	DescribeTable("a route-shaped call on an untraced receiver in a file that imports express is named",
		func(source, call string, line int) {
			report, _, _ := scan("pkg/handlers/register.ts", source, true)

			Expect(untracedRouteGaps(report)).To(Equal([]string{"pkg/handlers/register.ts: " + untracedRouteMessage("pkg/handlers/register.ts", call, line)}))
		},
		Entry("an app passed in as any, with a named handler", untracedSource(
			`import express from "express";`,
			``,
			`export const app = express;`,
			`function createUser(req: unknown, res: unknown): void {`,
			`  console.log(req, res);`,
			`}`,
			`export function mount(server: any): void {`,
			`  server.post("/users", createUser);`,
			`}`,
		), `server.post("/users")`, 8),
		Entry("a middleware mounted at a path with use", untracedSource(
			`import express from "express";`,
			``,
			`export const app = express;`,
			`function requireAuth(req: unknown, res: unknown, next: () => void): void {`,
			`  console.log(req, res);`,
			`  next();`,
			`}`,
			`export function mount(server: any): void {`,
			`  server.use("/api", requireAuth);`,
			`}`,
		), `server.use("/api")`, 9),
		Entry("a catch-all route", untracedSource(
			`import express from "express";`,
			``,
			`export const app = express;`,
			`function notFound(req: unknown, res: unknown): void {`,
			`  console.log(req, res);`,
			`}`,
			`export function mount(server: any): void {`,
			`  server.get("*", notFound);`,
			`}`,
		), `server.get("*")`, 8),
		Entry("a superagent delete with a slash path and a callback, a known residual false alarm", untracedSource(
			`import express from "express";`,
			``,
			`export const app = express;`,
			`declare const superagent: any;`,
			`export function remove(): void {`,
			`  superagent.delete("/x", (err: unknown) => console.log(err));`,
			`}`,
		), `superagent.delete("/x")`, 6),
		Entry("N1: an http.get with a URL in a string parameter and a callback, a known residual false alarm of a path the scan cannot read", untracedSource(
			`import express from "express";`,
			``,
			`export const app = express;`,
			`declare const http: any;`,
			`export function fetchUsers(url: string): void {`,
			`  http.get(url, (res: unknown) => console.log(res));`,
			`}`,
		), `http.get(url)`, 6),
		Entry("a cache key that starts with a slash, the known residual false alarm of a check that cannot see types", untracedSource(
			`import express from "express";`,
			``,
			`export const app = express;`,
			`declare const cache: any;`,
			`export function load(): unknown {`,
			`  return cache.get("/users", () => 1);`,
			`}`,
		), `cache.get("/users")`, 6),
	)

	DescribeTable("no untraced-route gap",
		func(name, source string, vendorExpress bool) {
			report, _, _ := scan(name, source, vendorExpress, "--scope", "all")

			Expect(untracedRouteGaps(report)).To(BeEmpty())
		},
		Entry("for a cache read with a loader in a file that imports express", "pkg/handlers/cache.ts", untracedSource(
			`import express from "express";`,
			``,
			`export const app = express;`,
			`declare const cache: any;`,
			`export function load(): unknown {`,
			`  return cache.get("key", () => 1);`,
			`}`,
		), false),
		Entry("for a node_redis get with a callback in a file that imports express", "pkg/handlers/redis.ts", untracedSource(
			`import express from "express";`,
			``,
			`export const app = express;`,
			`declare const client: any;`,
			`function onValue(err: unknown, value: unknown): void {`,
			`  console.log(err, value);`,
			`}`,
			`client.get("k", onValue);`,
		), false),
		Entry("for an ioredis get with a callback in a file that imports express", "pkg/handlers/ioredis.ts", untracedSource(
			`import express from "express";`,
			``,
			`export const app = express;`,
			`declare const redis: any;`,
			`redis.get("k", (err: unknown, value: unknown) => console.log(err, value));`,
		), false),
		Entry("for a use with a path on a receiver whose express types have use", "pkg/handlers/static.ts", untracedSource(
			`import express from "express";`,
			``,
			`const app = express();`,
			`function serveStatic(req: unknown, res: unknown, next: () => void): void {`,
			`  console.log(req, res);`,
			`  next();`,
			`}`,
			`app.use("/static", serveStatic);`,
		), true),
		Entry("for an http.get with a URL in a variable and a callback", "pkg/handlers/http.ts", untracedSource(
			`import express from "express";`,
			``,
			`export const app = express;`,
			`declare const http: any;`,
			`const url = "https://example.com/users";`,
			`http.get(url, (res: unknown) => console.log(res));`,
		), true),
		Entry("for a request.get with a full URL and a callback", "pkg/handlers/request.ts", untracedSource(
			`import express from "express";`,
			``,
			`export const app = express;`,
			`declare const request: any;`,
			`request.get("https://example.com/users", (err: unknown, res: unknown) => console.log(err, res));`,
		), true),
		Entry("for an HTTP client's get with a config object", "pkg/handlers/client.ts", untracedSource(
			`import express from "express";`,
			``,
			`export const app = express;`,
			`declare const axios: any;`,
			`export function fetchUsers(): unknown {`,
			`  return axios.get("/api/x", { params: { page: 1 } });`,
			`}`,
		), false),
		Entry("for a cache read with a loader in a file that imports no route package", "pkg/handlers/cache.ts", untracedSource(
			`declare const cache: any;`,
			`export function load(): unknown {`,
			`  return cache.get("key", () => 1);`,
			`}`,
		), false),
		Entry("for an event emitter's listener", "pkg/handlers/events.ts", untracedSource(
			`import express from "express";`,
			`import { EventEmitter } from "events";`,
			``,
			`export const app = express;`,
			`const bus = new EventEmitter();`,
			`bus.on("ready", () => console.log("ready"));`,
		), false),
		Entry("for a plugin registered with use and no path", "pkg/handlers/markdown.ts", untracedSource(
			`import express from "express";`,
			``,
			`export const app = express;`,
			`declare const md: any;`,
			`function plugin(): void {}`,
			`md.use(plugin);`,
		), false),
		Entry("for a map's set, a command's action and a test", "pkg/handlers/misc.ts", untracedSource(
			`import express from "express";`,
			``,
			`export const app = express;`,
			`declare const program: any;`,
			`declare function test(name: string, body: () => void): void;`,
			`const handlers = new Map<string, () => number>();`,
			`handlers.set("k", () => 1);`,
			`program.command("sync").action(() => 1);`,
			`test("it works", () => {});`,
		), false),
		Entry("for an MSW handler in a test file that imports no route package", "pkg/handlers/users.test.ts", untracedSource(
			`declare const http: any;`,
			`export const handlers = [http.get("/api", () => ({}))];`,
		), false),
	)

	It("exits 3 under --fail-on-incomplete-coverage for an untraced receiver alone, with express's types visible", func() {
		report, _, exitCode := scan("pkg/handlers/register.ts", untracedSource(
			`import express from "express";`,
			``,
			`export const app = express();`,
			`function createUser(req: unknown, res: unknown): void {`,
			`  console.log(req, res);`,
			`}`,
			`export function mount(server: any): void {`,
			`  server.post("/users", createUser);`,
			`}`,
		), true, "--fail-on-incomplete-coverage")

		Expect(frameworkTypesMessages(report)).To(BeEmpty(), "express's types are vendored, so only the untraced call is incomplete")
		Expect(untracedRouteGaps(report)).To(Equal([]string{"pkg/handlers/register.ts: " + untracedRouteMessage("pkg/handlers/register.ts", `server.post("/users")`, 8)}))
		Expect(exitCode).To(Equal(3))
	})

	It("traces and enters a router whose types are vendored, so the call is no gap and its bypass is found", func() {
		report, _, _ := scan("pkg/handlers/register.ts", injectedRouterSource, true)

		Expect(untracedRouteGaps(report)).To(BeEmpty())
		Expect(layerBypassChangeCount(report)).To(Equal(1))
	})
})
