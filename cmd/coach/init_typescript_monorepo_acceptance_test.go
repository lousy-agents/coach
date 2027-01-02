package main

import (
	"fmt"
	"maps"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const monorepoTSConfig = `{"compilerOptions":{"module":"esnext","moduleResolution":"bundler","noEmit":true},"include":["apps","packages","scripts","examples"]}` + "\n"

func workspacePackage(name string) string {
	return fmt.Sprintf(`{"name":%q,"exports":"./src/index.ts"}`+"\n", name)
}

// newMonorepo commits a workspace whose app imports two packages by name, one of which imports the other, beside a
// script and an example that import them. workspace is the files that declare it to one package manager.
func newMonorepo(workspace func(compiler string) map[string]string) string {
	GinkgoHelper()
	skipWithoutRealTypeScriptCompiler()
	files := map[string]string{
		".gitignore":                  "node_modules/\n",
		"tsconfig.json":               monorepoTSConfig,
		"apps/web/package.json":       workspacePackage("@shop/web"),
		"apps/web/src/index.ts":       "import { price } from '@shop/core'\nimport { query } from '@shop/db'\n\nexport const page = () => price(query('page'))\n",
		"packages/core/package.json":  workspacePackage("@shop/core"),
		"packages/core/src/index.ts":  "import { query } from '@shop/db'\n\nexport const price = (sku: string) => query(sku)\n",
		"packages/db/package.json":    workspacePackage("@shop/db"),
		"packages/db/src/index.ts":    "export const query = (sql: string) => sql\n",
		"scripts/seed.ts":             "import { query } from '@shop/db'\n\nexport const seed = () => query('seed')\n",
		"examples/basic/package.json": workspacePackage("example-basic"),
		"examples/basic/src/index.ts": "import { price } from '@shop/core'\n\nexport const demo = () => price('demo')\n",
	}
	maps.Copy(files, workspace(realTypescriptVersion()))
	repo := newTempGitRepo()
	commitFiles(repo, files)
	installRealTypescriptCompiler(repo, true)
	return repo
}

func rootPackage(compiler, more string) map[string]string {
	return map[string]string{"package.json": fmt.Sprintf(`{"name":"shop","private":true,%s"devDependencies":{"typescript":%q}}`+"\n", more, compiler)}
}

var _ = Describe("coach codesignal --init on a TypeScript monorepo", Label("ts-project-backend"), func() {
	type rule = struct{ From, To string }
	between := []rule{{"packages-core", "apps-web"}, {"packages-db", "apps-web"}, {"packages-db", "packages-core"}}

	npm := func(compiler string) map[string]string {
		return rootPackage(compiler, `"workspaces":["apps/*","packages/*","examples/*"],`)
	}

	DescribeTable("MONO-1, MONO-2: proposes rules between the workspace packages and none for scripts or examples",
		func(workspace func(string) map[string]string) {
			report, _ := runCoachInitLanguages(newMonorepo(workspace), nil)

			Expect(report.Status).To(Equal("proposed"))
			Expect(report.Policy.ForbiddenImports).To(Equal(between))
		},
		Entry("declared for npm", npm),
		Entry("declared for yarn", func(compiler string) map[string]string {
			files := rootPackage(compiler, `"packageManager":"yarn@4.6.0","workspaces":{"packages":["apps/*","packages/*","examples/*"]},`)
			files["yarn.lock"] = ""
			return files
		}),
		Entry("declared for pnpm", func(compiler string) map[string]string {
			files := rootPackage(compiler, `"packageManager":"pnpm@10.0.0",`)
			files["pnpm-workspace.yaml"] = "packages:\n  - apps/*\n  - packages/*\n  - examples/*\n"
			return files
		}),
	)

	It("MONO-1: writes a policy under which a scan reports an import against a proposed rule", func() {
		repo := newMonorepo(npm)
		runCoachInitLanguages(repo, nil, "--output", initPolicyPath)
		commitFile(repo, "packages/db/src/index.ts", "import '@shop/core'\n\nexport const query = (sql: string) => sql\n")

		stdout, stderr, exitCode := runCoachBinary(commandPath, repo, nil, "codesignal", "--baseline", "--format", "json")

		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		Expect(string(stdout)).To(And(ContainSubstring("architecture.layer_violation"), ContainSubstring("packages/db/src/index.ts")))
	})
})
