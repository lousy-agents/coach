package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

// What a binding is recognised by is where it comes from, never what it is called (#1185). With no types for express or
// @prisma/client, an import of express makes what it names an Express application whatever the import is called and
// however many first-party modules it passes through, and a function that only happens to be called express is not.
var _ = Describe("Express recognised by the origin of a binding, not by its name, when its types are not visible (#1185)", Label("real-mise"), Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	scan := func(files map[string]string) []codesignal.Lifecycle {
		GinkgoHelper()
		repo := newTempGitRepo()
		all := map[string]string{
			"package.json":             `{"name":"lab","private":true,"dependencies":{"express":"^5.1.0","@prisma/client":"^6.19.0"}}`,
			"tsconfig.json":            `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10","esModuleInterop":true,"strict":true},"include":["pkg"]}`,
			".lousy-agents/coach.json": specifierLabPolicy,
			"pkg/db/prisma.ts":         specifierLabPrisma,
			"pkg/service/noop.ts":      tsServiceNoopFile,
		}
		for name, contents := range files {
			all[name] = contents
		}
		commitFiles(repo, all)
		stdout, stderr, exitCode := newTSToolchain(true).run(repo, "--baseline", "--project-language", "typescript", "--no-interactive", "--format=json")
		Expect(exitCode).To(Equal(0), "stderr: %s stdout: %.1500s", stderr, stdout)
		return specifierBypassLifecycles(decodeCoachReport(stdout))
	}

	const route = "app.get(\"/users\", async (req: unknown, res: { json(v: unknown): void }) => {\n  res.json(await prisma.user.findMany());\n});\n"
	const prismaImport = "import { prisma } from \"../db/prisma\";\n"

	DescribeTable("a binding that comes from an import of express is an Express application",
		func(files map[string]string) {
			Expect(scan(files)).To(HaveLen(1))
		},
		Entry("an import under another name", map[string]string{
			"pkg/handlers/users.ts": "import web from \"express\";\n" + prismaImport + "\nconst app = web();\n" + route,
		}),
		Entry("a first-party module that re-exports express under another name", map[string]string{
			"pkg/app/lib.ts":        "export { default as web } from \"express\";\n",
			"pkg/handlers/users.ts": "import { web } from \"../app/lib\";\n" + prismaImport + "\nconst app = web();\n" + route,
		}),
	)

	DescribeTable("a binding that only looks like express is not an Express application",
		func(files map[string]string) {
			Expect(scan(files)).To(BeEmpty())
		},
		Entry("a function declared in the project that is called express", map[string]string{
			"pkg/handlers/users.ts": "declare const library: any;\n" + prismaImport + "\nfunction express() {\n  return library.make();\n}\nconst app = express();\n" + route,
		}),
		Entry("a Router from a package that is not express", map[string]string{
			"pkg/handlers/users.ts": "import { Router } from \"some-router\";\n" + prismaImport + "\nconst app = Router();\n" + route,
		}),
		Entry("a require whose argument is not a literal", map[string]string{
			"pkg/handlers/users.ts": "declare function require(name: string): any;\n" + prismaImport + "\nconst name = [\"ex\", \"press\"].join(\"\");\nconst express = require(name);\nconst app = express();\n" + route,
		}),
	)
})
