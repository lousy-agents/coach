package main

import (
	"fmt"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

const tsExpressPackageJSON = `{"name":"express","types":"index.d.ts","main":"index"}`

const tsExpressTypes = "export = express;\ndeclare function express(): express.Express;\ndeclare namespace express {\n  interface Handler {\n    (req: unknown, res: unknown, next: () => void): void | Promise<void>;\n  }\n  interface IRoute {\n    get(...handlers: Array<Handler | Handler[]>): IRoute;\n    post(...handlers: Array<Handler | Handler[]>): IRoute;\n  }\n  interface Router {\n    get(path: unknown, ...handlers: Array<Handler | Handler[]>): this;\n    use(...args: unknown[]): this;\n    route(path: unknown): IRoute;\n  }\n  interface Express extends Router {}\n  function json(): Handler;\n  function Router(): Router;\n}\n"

const tsExpressTSConfig = `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10","esModuleInterop":true}}`

// tsExpressRoutePrelude is an Express application whose types resolve through node_modules, a middleware that reaches
// the data layer, a Fastify-style receiver that does not, and a first-party call that returns a handler.
const tsExpressRoutePrelude = "import express from \"express\";\nimport { PrismaClient } from \"@prisma/client\";\n\nconst prisma = new PrismaClient();\nconst app = express();\nconst USERS = \"/users\";\nconst base = \"/v1\";\ndeclare const fastify: {\n  get(path: string, ...rest: unknown[]): void;\n  route(options: unknown): void;\n};\ndeclare function authenticate(): express.Handler;\n\nfunction requireUser(req: unknown, res: unknown, next: () => void): void {\n  void prisma.user.findMany();\n  console.log(req, res);\n  next();\n}\n\nasync function listUsers(req: unknown, res: unknown): Promise<void> {\n  const users = await prisma.user.findMany();\n  console.log(users, req, res);\n}\n\n"

// tsExpressProjectPackageJSON lists the packages the express fixtures import, as a project that uses them does: a call to a
// package is skipped as middleware only when the project depends on it.
func tsExpressProjectPackageJSON(version string) string {
	return fmt.Sprintf(`{"dependencies":{"express":"*","cors":"*"},"devDependencies":{"typescript":%q}}`, version)
}

func tsExpressRoute(registration string) string { return tsExpressRoutePrelude + registration + "\n" }

var _ = Describe("coach codesignal --project-language typescript searches a route by its receiver and by the kind of each argument (issue #1162)", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	scan := func(source string) *codesignal.Report {
		repo := newTempGitRepo()
		commitFile(repo, "package.json", tsExpressProjectPackageJSON(realTypescriptVersion()))
		commitFile(repo, "tsconfig.json", tsExpressTSConfig)
		commitFile(repo, "pkg/db/d.ts", tsRealDbFile)
		commitFile(repo, "pkg/service/svc.ts", tsServiceNoopFile)
		commitFile(repo, "vendor/prisma-client/package.json", tsPrismaClientPackageJSON)
		commitFile(repo, "vendor/prisma-client/index.ts", tsPrismaClientIndexTS)
		commitFile(repo, "vendor/express/package.json", tsExpressPackageJSON)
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
		Entry("a template-literal path with a substitution", "app.get(`${base}/users`, listUsers);"),
		Entry("app.route(variable).get(...)", "app.route(USERS).get(listUsers);"),
		Entry("an inline function passed to app.use", "app.use(async (req, res, next) => {\n  await prisma.user.findMany();\n  console.log(req, res);\n  next();\n});"),
		Entry("a named function passed to app.use", "app.use(requireUser);"),
		Entry("an array of functions passed to app.use with no path", "app.use([requireUser, authenticate()]);"),
		Entry("an array of paths before a function passed to app.use", "app.use([\"/a\", /^\\/b/], listUsers);"),
		Entry("a Fastify-style options object with a schema and a handler", "fastify.get(\"/users\", { schema: { response: {} } }, async (req, reply) => {\n  await prisma.user.findMany();\n  console.log(req, reply);\n});"),
		Entry("a function in a Fastify-style hook property", "fastify.get(\"/users\", { preHandler: async (req, reply) => {\n  await prisma.user.findMany();\n  console.log(req, reply);\n} }, async () => undefined);"),
		Entry("fastify.route({ method, url, handler })", "fastify.route({ method: \"GET\", url: \"/users\", handler: async (req, reply) => {\n  await prisma.user.findMany();\n  console.log(req, reply);\n} });"),
	)

	DescribeTable("an argument that is a call to first-party code is named as an unresolved handler",
		func(registration string) {
			report := scan(tsExpressRoute(registration))

			Expect(report.ProjectCoverage).NotTo(BeNil())
			Expect(containsProjectModelDiagnosticCode(report.ProjectCoverage.Diagnostics, "ts_reachability_unresolved_handler_gap")).To(BeTrue(),
				"a first-party call cannot be searched, got %+v", report.ProjectCoverage.Diagnostics)
		},
		Entry("app.use(authenticate())", "app.use(authenticate());"),
		Entry("an array of functions passed to app.use, one of them a first-party call", "app.use([requireUser, authenticate()]);"),
		Entry("an array that mixes a path and a function", "app.use([\"/a\", listUsers]);"),
		Entry("a variable typed with an Express handler type, registered by name", "const h: express.Handler = async (req, res) => {\n  await prisma.user.findMany();\n  console.log(req, res);\n};\napp.get(\"/users\", h);"),
		Entry("a variable typed with an Express handler type, passed to app.use", "const h: express.Handler = async (req, res) => {\n  await prisma.user.findMany();\n  console.log(req, res);\n};\napp.use(h);"),
		Entry("a Fastify-style hook property that is a first-party call", "fastify.get(\"/users\", { preHandler: authenticate() }, async () => undefined);"),
		Entry("a call to an import the project does not list as a dependency", "import { guard } from \"@app/auth\";\napp.use(guard());"),
		Entry("a call to a package that package.json does not list", "import helmet from \"helmet\";\napp.use(helmet());"),
	)

	DescribeTable("an argument that is not a handler, or a route that is not recognised, is skipped without a gap",
		func(registration string) {
			report := scan(tsExpressRoute(registration))

			Expect(report.ProjectCoverage).NotTo(BeNil())
			Expect(containsProjectModelDiagnosticCode(report.ProjectCoverage.Diagnostics, "ts_reachability_unresolved_handler_gap")).To(BeFalse(),
				"nothing here is a first-party handler, got %+v", report.ProjectCoverage.Diagnostics)
			Expect(projectChangeRuleIDs(report.ProjectChanges)).NotTo(HaveKey("architecture.layer_bypass"))
		},
		Entry("middleware imported from a package", "app.use(express.json());"),
		Entry("middleware imported from a package that package.json lists", "import cors from \"cors\";\napp.use(cors());"),
		Entry("a call to a Node built-in", "import { createHash } from \"node:crypto\";\napp.use(createHash(\"sha1\"));"),
		Entry("a router mounted on a path", "const api = express.Router();\napp.use(\"/api\", api);"),
		Entry("a path held in a variable on a receiver that is not known to be Express, where the literal heuristic still applies", "fastify.get(USERS, async (req, reply) => {\n  await prisma.user.findMany();\n  console.log(req, reply);\n});"),
		Entry("a Fastify-style options object that holds only configuration", "fastify.get(\"/users\", { schema: { response: {} }, config: { rate: 1 } }, async () => undefined);"),
	)
})
