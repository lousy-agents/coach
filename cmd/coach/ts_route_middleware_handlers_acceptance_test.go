package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

// tsMiddlewareRoutePrelude registers routes the way Express does: a path, then any number of middleware and handler
// functions, or an array of them.
const tsMiddlewareRoutePrelude = "import { PrismaClient } from \"@prisma/client\";\n\nconst prisma = new PrismaClient();\n\ninterface Handler {\n  (req: unknown, res: unknown, next: () => void): void | Promise<void>;\n}\ninterface Route {\n  get(...handlers: Array<Handler | Handler[]>): Route;\n  post(...handlers: Array<Handler | Handler[]>): Route;\n}\ninterface App {\n  get(path: string, ...handlers: Array<Handler | Handler[]>): void;\n  route(path: string): Route;\n}\ndeclare const app: App;\ndeclare function authenticate(): Handler;\n\nfunction auth(req: unknown, res: unknown, next: () => void): void {\n  console.log(req, res);\n  next();\n}\n\nasync function listUsers(req: unknown, res: unknown): Promise<void> {\n  const users = await prisma.user.findMany();\n  console.log(users, req, res);\n}\n"

const tsCleanMiddlewareThenInlineBypass = tsMiddlewareRoutePrelude + "\napp.get(\"/users\", auth, async (req, res) => {\n  const users = await prisma.user.findMany();\n  console.log(users, req, res);\n});\n"

const tsCleanMiddlewareThenNamedBypass = tsMiddlewareRoutePrelude + "\napp.get(\"/users\", auth, listUsers);\n"

const tsCallResultMiddlewareThenInlineBypass = tsMiddlewareRoutePrelude + "\napp.get(\"/users\", authenticate(), async (req, res) => {\n  const users = await prisma.user.findMany();\n  console.log(users, req, res);\n});\n"

const tsArrayOfHandlersBypass = tsMiddlewareRoutePrelude + "\napp.get(\"/users\", [auth, listUsers]);\n"

const tsCallResultMiddlewareAfterResolved = tsMiddlewareRoutePrelude + "\napp.get(\"/users\", auth, authenticate(), listUsers);\n"

const tsSpreadAfterResolved = tsMiddlewareRoutePrelude + "\nconst handlers: Handler[] = [listUsers];\napp.get(\"/users\", auth, ...handlers);\n"

const tsRouteChainInlineBypass = tsMiddlewareRoutePrelude + "\napp.route(\"/users\").get(auth, async (req, res) => {\n  const users = await prisma.user.findMany();\n  console.log(users, req, res);\n});\n"

const tsRouteChainSecondVerbBypass = tsMiddlewareRoutePrelude + "\napp.route(\"/users\").get(auth).post(auth, listUsers);\n"

const tsSpreadHandlers = tsMiddlewareRoutePrelude + "\nconst handlers: Handler[] = [auth, listUsers];\napp.get(\"/users\", ...handlers);\n"

var _ = Describe("coach codesignal --project-language typescript searches every handler of a route, middleware included (issue #1162)", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	scan := func(handlerSource string) *codesignal.Report {
		repo := newTempGitRepo()
		commitFile(repo, "package.json", tsRealCompilerPackageJSON(realTypescriptVersion()))
		commitFile(repo, "tsconfig.json", tsProjectTSConfigJSON)
		commitFile(repo, "pkg/db/d.ts", tsRealDbFile)
		commitFile(repo, "pkg/service/svc.ts", tsServiceNoopFile)
		commitFile(repo, "vendor/prisma-client/package.json", tsPrismaClientPackageJSON)
		commitFile(repo, "vendor/prisma-client/index.ts", tsPrismaClientIndexTS)
		commitFile(repo, "pkg/handlers/routes.ts", handlerSource)
		commitFile(repo, "project.json", tsLayerBypassRequiredConfigJSON)
		installRealTypescriptCompiler(repo, true)

		stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, "--project-config", "project.json", "--project-language", "typescript", "--format=json")
		Expect(exitCode).To(Equal(0), "stderr: %s stdout: %s", stderr, stdout)
		return decodeCoachReport(stdout)
	}

	DescribeTable("a handler that follows middleware is searched, so its direct data-layer call is reported",
		func(handlerSource string) {
			report := scan(handlerSource)

			Expect(projectChangeRuleIDs(report.ProjectChanges)).To(HaveKey("architecture.layer_bypass"),
				"the handler after the middleware must be searched, got %+v", report.ProjectChanges)
		},
		Entry("an inline handler after a clean named middleware", tsCleanMiddlewareThenInlineBypass),
		Entry("a named handler after a clean named middleware", tsCleanMiddlewareThenNamedBypass),
		Entry("an inline handler after middleware that is a call result", tsCallResultMiddlewareThenInlineBypass),
		Entry("a named handler inside an array of handlers", tsArrayOfHandlersBypass),
	)

	DescribeTable("a form the search does not enter, or an argument that is not a function body, is an unresolved handler, never silence",
		func(handlerSource string) {
			report := scan(handlerSource)

			Expect(report.ProjectCoverage).NotTo(BeNil())
			Expect(containsProjectModelDiagnosticCode(report.ProjectCoverage.Diagnostics, "ts_reachability_unresolved_handler_gap")).To(BeTrue(),
				"an argument the search cannot enter is named as a gap, got %+v", report.ProjectCoverage.Diagnostics)
		},
		Entry("middleware that is a call result", tsCallResultMiddlewareThenInlineBypass),
		Entry("a spread of handlers", tsSpreadHandlers),
		Entry("a call result after a middleware that resolves", tsCallResultMiddlewareAfterResolved),
		Entry("a spread after a middleware that resolves", tsSpreadAfterResolved),
		Entry("an inline handler after middleware on app.route(path).get(...)", tsRouteChainInlineBypass),
		Entry("a named handler on the second verb of app.route(path).get(...).post(...)", tsRouteChainSecondVerbBypass),
	)
})
