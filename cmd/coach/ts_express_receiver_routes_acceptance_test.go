package main

import (
	"fmt"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

const tsExpressReceiverPackageJSON = `{"name":"express","types":"index.d.ts","main":"index"}`

const tsExpressTypes = "export = express;\ndeclare function express(): express.Express;\ndeclare namespace express {\n  interface Handler {\n    (req: unknown, res: unknown, next: () => void): void | Promise<void>;\n  }\n  interface IRoute {\n    get(...handlers: Array<Handler | Handler[]>): IRoute;\n    post(...handlers: Array<Handler | Handler[]>): IRoute;\n  }\n  interface Router {\n    get(path: unknown, ...handlers: Array<Handler | Handler[]>): this;\n    use(...args: unknown[]): this;\n    route(path: unknown): IRoute;\n  }\n  interface Express extends Router {}\n  function json(): Handler;\n  function Router(): Router;\n}\n"

const tsExpressTSConfig = `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10","esModuleInterop":true}}`

// tsExpressRoutePrelude is an Express application whose types resolve through node_modules, a middleware that reaches
// the data layer, a Fastify-style receiver that does not, and a first-party call that returns a handler.
const tsExpressRoutePrelude = "import express from \"express\";\nimport { PrismaClient } from \"@prisma/client\";\n\nconst prisma = new PrismaClient();\nconst app = express();\nconst USERS = \"/users\";\nconst base = \"/v1\";\ndeclare const fastify: {\n  get(path: string, ...rest: unknown[]): void;\n  route(options: unknown): void;\n};\ndeclare function authenticate(): express.Handler;\n\nfunction requireUser(req: unknown, res: unknown, next: () => void): void {\n  void prisma.user.findMany();\n  console.log(req, res);\n  next();\n}\n\nasync function listUsers(req: unknown, res: unknown): Promise<void> {\n  const users = await prisma.user.findMany();\n  console.log(users, req, res);\n}\n\n"

// tsExpressDependencyPackageJSON declares express, as a project that imports it does: a call to a package is middleware the
// search has no business entering only where a package.json says the package is a dependency.
func tsExpressDependencyPackageJSON(version string) string {
	return fmt.Sprintf(`{"dependencies":{"express":"^5.1.0"},"devDependencies":{"typescript":%q}}`, version)
}

func tsExpressRoute(registration string) string { return tsExpressRoutePrelude + registration + "\n" }

var _ = Describe("coach codesignal --project-language typescript searches a route by its receiver and by the kind of each argument (issue #1162)", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	scan := func(source string) *codesignal.Report {
		repo := newTempGitRepo()
		commitFile(repo, "package.json", tsExpressDependencyPackageJSON(realTypescriptVersion()))
		commitFile(repo, "tsconfig.json", tsExpressTSConfig)
		commitFile(repo, "pkg/db/d.ts", tsRealDbFile)
		commitFile(repo, "pkg/service/svc.ts", tsServiceNoopFile)
		commitFile(repo, "vendor/prisma-client/package.json", tsPrismaClientPackageJSON)
		commitFile(repo, "vendor/prisma-client/index.ts", tsPrismaClientIndexTS)
		commitFile(repo, "vendor/express/package.json", tsExpressReceiverPackageJSON)
		commitFile(repo, "vendor/express/index.d.ts", tsExpressTypes)
		commitFile(repo, "pkg/handlers/routes.ts", source)
		commitFile(repo, "project.json", tsLayerBypassRequiredConfigJSON)
		installRealTypescriptCompiler(repo, true)

		stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, "--project-config", "project.json", "--project-language", "typescript", "--format=json")
		Expect(exitCode).To(Equal(0), "stderr: %s stdout: %s", stderr, stdout)
		return decodeCoachReport(stdout)
	}

	DescribeTable("the handler's direct data-layer call is reported",
		func(registration string) {
			report := scan(tsExpressRoute(registration))

			Expect(projectChangeRuleIDs(report.ProjectChanges)).To(HaveKey("architecture.layer_bypass"),
				"the route must be searched, got %+v", report.ProjectChanges)
		},
		Entry("a path held in a variable, on a receiver known to be Express", "app.get(USERS, listUsers);"),
		Entry("a Fastify-style options object with a schema and a handler", "fastify.get(\"/users\", { schema: { response: {} } }, async (req, reply) => {\n  await prisma.user.findMany();\n  console.log(req, reply);\n});"),
		Entry("a variable typed with an Express handler type that holds an arrow function, registered by name", "const h: express.Handler = async (req, res) => {\n  await prisma.user.findMany();\n  console.log(req, res);\n};\napp.get(\"/users\", h);"),
		Entry("a path held in a const, on a receiver that is not Express but declares the method", "fastify.get(USERS, async (req, reply) => {\n  await prisma.user.findMany();\n  console.log(req, reply);\n});"),
	)

	DescribeTable("a registration whose handlers the search does not enter is named as an unresolved handler, never read as clean",
		func(registration string) {
			report := scan(tsExpressRoute(registration))

			Expect(report.ProjectCoverage).NotTo(BeNil())
			Expect(containsProjectModelDiagnosticCode(report.ProjectCoverage.Diagnostics, "ts_reachability_unresolved_handler_gap")).To(BeTrue(),
				"a form the search cannot enter must be named, got %+v", report.ProjectCoverage.Diagnostics)
		},
		Entry("app.use(authenticate())", "app.use(authenticate());"),
		Entry("a variable typed with an Express handler type, passed to app.use", "const h: express.Handler = async (req, res) => {\n  await prisma.user.findMany();\n  console.log(req, res);\n};\napp.use(h);"),
		Entry("an inline function passed to app.use", "app.use(async (req, res, next) => {\n  await prisma.user.findMany();\n  console.log(req, res);\n  next();\n});"),
		Entry("a named function passed to app.use", "app.use(requireUser);"),
		Entry("a Fastify-style hook property that is a first-party call", "fastify.get(\"/users\", { preHandler: authenticate() }, async () => undefined);"),
		Entry("a function in a Fastify-style hook property", "fastify.get(\"/users\", { preHandler: async (req, reply) => {\n  await prisma.user.findMany();\n  console.log(req, reply);\n} }, async () => undefined);"),
		Entry("fastify.route({ method, url, handler })", "fastify.route({ method: \"GET\", url: \"/users\", handler: async (req, reply) => {\n  await prisma.user.findMany();\n  console.log(req, reply);\n} });"),
		Entry("a Fastify-style options object that holds only configuration, in the place of a handler", "fastify.get(\"/users\", { schema: { response: {} }, config: { rate: 1 } }, async () => undefined);"),
	)

	It("names a template-literal path that starts with a substitution as one the scan cannot read, never as a route it searched", func() {
		report := scan(tsExpressRoute("app.get(`${base}/users`, listUsers);"))

		Expect(report.ProjectCoverage).NotTo(BeNil())
		Expect(containsProjectModelDiagnosticCode(report.ProjectCoverage.Diagnostics, "ts_reachability_unread_route_path_gap")).To(BeTrue(),
			"the path starts with a substitution, so where it points cannot be read, got %+v", report.ProjectCoverage.Diagnostics)
	})

	DescribeTable("an argument that is not a handler, or a route that is not recognised, is skipped without a gap",
		func(registration string) {
			report := scan(tsExpressRoute(registration))

			Expect(report.ProjectCoverage).NotTo(BeNil())
			Expect(containsProjectModelDiagnosticCode(report.ProjectCoverage.Diagnostics, "ts_reachability_unresolved_handler_gap")).To(BeFalse(),
				"nothing here is a first-party handler, got %+v", report.ProjectCoverage.Diagnostics)
			Expect(projectChangeRuleIDs(report.ProjectChanges)).NotTo(HaveKey("architecture.layer_bypass"))
		},
		Entry("middleware imported from a package", "app.use(express.json());"),
		Entry("a router mounted on a path", "const api = express.Router();\napp.use(\"/api\", api);"),
	)
})
