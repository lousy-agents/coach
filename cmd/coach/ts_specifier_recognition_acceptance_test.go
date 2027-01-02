package main

import (
	"fmt"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

// specifierLabPolicy puts pkg/handlers in an http layer and requires pkg/service, so a handler that calls prisma directly is a
// bypass. Nothing is installed or vendored in these repositories: express and @prisma/client resolve to no types.
const specifierLabPolicy = `{"schema_version":"1","language":"typescript","roots":["."],"layers":[{"name":"http","prefixes":["pkg/handlers","pkg/app"]},{"name":"service","prefixes":["pkg/service"]},{"name":"data","prefixes":["pkg/db"]}],"required_layer":"service"}`

const specifierLabPrisma = "import { PrismaClient } from \"@prisma/client\";\n\nexport const prisma = new PrismaClient();\n"

// specifierReexportChain makes pkg/app/app0.ts create the app and each later file re-export the one before it, so
// pkg/app/app<hops>.ts is <hops> first-party re-exports away from express().
func specifierReexportChain(hops int) map[string]string {
	files := map[string]string{"pkg/app/app0.ts": "import express from \"express\";\n\nexport const app = express();\n"}
	for i := 1; i <= hops; i++ {
		files[fmt.Sprintf("pkg/app/app%d.ts", i)] = fmt.Sprintf("export { app } from \"./app%d\";\n", i-1)
	}
	return files
}

func specifierRoutesOn(appModule string) string {
	return "import { app } from \"" + appModule + "\";\nimport { prisma } from \"../db/prisma\";\n\napp.get(\"/users\", async (req, res) => {\n  res.json(await prisma.user.findMany());\n});\n"
}

func specifierBypassLifecycles(report *codesignal.Report) []codesignal.Lifecycle {
	var lifecycles []codesignal.Lifecycle
	for _, change := range report.ProjectChanges {
		if change.RuleID == "architecture.layer_bypass" {
			lifecycles = append(lifecycles, change.Lifecycle)
		}
	}
	return lifecycles
}

var _ = Describe("Express and Prisma recognised by import specifier when their types are not visible (#1185)", Label("real-mise"), Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	specifierRepo := func(files map[string]string) string {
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
		return repo
	}

	scanBaseline := func(repo string) *codesignal.Report {
		GinkgoHelper()
		stdout, stderr, exitCode := newTSToolchain(true).run(repo, "--baseline", "--project-language", "typescript", "--no-interactive", "--format=json")
		Expect(exitCode).To(Equal(0), "stderr: %s stdout: %.1500s", stderr, stdout)
		return decodeCoachReport(stdout)
	}

	It("follows the app through two first-party re-exports to the route registered on it", func() {
		files := specifierReexportChain(2)
		files["pkg/handlers/users.ts"] = specifierRoutesOn("../app/app2")
		report := scanBaseline(specifierRepo(files))

		Expect(specifierBypassLifecycles(report)).To(HaveLen(1), "%+v", report.ProjectChanges)
	})

	It("reports a gap, not a route and not a complete search, when the re-export chain is longer than the search follows", func() {
		files := specifierReexportChain(32)
		files["pkg/handlers/users.ts"] = specifierRoutesOn("../app/app32")
		report := scanBaseline(specifierRepo(files))

		Expect(specifierBypassLifecycles(report)).To(BeEmpty())
		Expect(report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("incomplete"))
	})

	It("reads a bypass recognised by specifier as existing when the base had it too", func() {
		repo := specifierRepo(map[string]string{
			"pkg/app/app0.ts":       "import express from \"express\";\n\nexport const app = express();\n",
			"pkg/handlers/users.ts": specifierRoutesOn("../app/app0"),
		})
		base := runGitInRepo(repo, "rev-parse", "HEAD")
		commitFile(repo, "pkg/service/other.ts", "export const other = 2;\n")

		stdout, stderr, _ := newTSToolchain(true).run(repo, "--base", base, "--project-language", "typescript", "--no-interactive", "--format=json")

		report := decodeCoachReport(stdout)
		Expect(specifierBypassLifecycles(report)).To(Equal([]codesignal.Lifecycle{"existing"}), "stderr: %s", stderr)
	})

	DescribeTable("a call that is not route-shaped, in a file that imports express, is neither a route nor a gap",
		func(file string) {
			report := scanBaseline(specifierRepo(map[string]string{"pkg/handlers/lookalike.ts": file}))

			Expect(specifierBypassLifecycles(report)).To(BeEmpty())
			for _, diagnostic := range report.ProjectCoverage.Diagnostics {
				Expect(diagnostic.Code).NotTo(Equal("ts_reachability_unresolved_handler_gap"), "%s: %s", diagnostic.Path, diagnostic.Message)
			}
		},
		Entry("an HTTP client's get with a config object", strings.Join([]string{
			"import express from \"express\";",
			"import axios from \"axios\";",
			"",
			"export const app = express();",
			"export async function fetchUsers(): Promise<unknown> {",
			"  return (await axios.get(\"/users\", { params: { page: 1 } })).data;",
			"}",
			"",
		}, "\n")),
		Entry("an event emitter's on with a listener", strings.Join([]string{
			"import express from \"express\";",
			"import { EventEmitter } from \"events\";",
			"import { prisma } from \"../db/prisma\";",
			"",
			"export const app = express();",
			"const bus = new EventEmitter();",
			"bus.on(\"ready\", async () => {",
			"  await prisma.user.findMany();",
			"});",
			"",
		}, "\n")),
		Entry("a command-line program's action", strings.Join([]string{
			"import express from \"express\";",
			"import { Command } from \"commander\";",
			"import { prisma } from \"../db/prisma\";",
			"",
			"export const app = express();",
			"const program = new Command();",
			"program.command(\"sync\").action(async () => {",
			"  await prisma.user.findMany();",
			"});",
			"",
		}, "\n")),
	)
})
