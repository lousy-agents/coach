package main

import (
	"fmt"
	"maps"
	"strconv"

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

// newWorkspace commits an npm workspace of the given files under packages and apps.
func newWorkspace(files map[string]string) string {
	GinkgoHelper()
	skipWithoutRealTypeScriptCompiler()
	all := map[string]string{".gitignore": "node_modules/\ndist/\n", "tsconfig.json": monorepoTSConfig}
	maps.Copy(all, rootPackage(realTypescriptVersion(), `"workspaces":["apps/*","packages/*"],`))
	maps.Copy(all, files)
	repo := newTempGitRepo()
	commitFiles(repo, all)
	installRealTypescriptCompiler(repo, true)
	return repo
}

// builtPackage is a manifest whose entry point is the output of a build, which is not committed.
func builtPackage(name, entry string) string {
	return fmt.Sprintf(`{"name":%q,%s:"./dist/index.js"}`+"\n", name, strconv.Quote(entry))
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

var _ = Describe("coach codesignal --init where a package imported by name has its entry point in build output", Label("ts-project-backend"), func() {
	const importsCore = "import { price } from '@shop/core'\n\nexport const query = (sql: string) => price(sql)\n"

	It("MONO-1: offers no rule that an import of it already breaks, and names the package", func() {
		repo := newWorkspace(map[string]string{
			"packages/core/package.json": workspacePackage("@shop/core"),
			"packages/core/src/index.ts": "import '@shop/db'\n\nexport const price = (sku: string) => sku\n",
			"packages/db/package.json":   builtPackage("@shop/db", "main"),
			"packages/db/src/index.ts":   importsCore,
		})

		report, _ := runCoachInitLanguages(repo, nil, "--output", initPolicyPath)

		Expect(report.Status).To(Equal("no_rules"))
		Expect(report.Written).To(BeNil())
		Expect(report.UnfollowedPackages).To(Equal([]string{"@shop/db"}))
		Expect(report.Rules[0].Reason).To(ContainSubstring("@shop/db"))
	})

	It("MONO-1: offers no rule against importing it, since a scan would not see the import", func() {
		repo := newWorkspace(map[string]string{
			"packages/core/package.json": workspacePackage("@shop/core"),
			"packages/core/src/index.ts": "export const price = (sku: string) => sku\n",
			"packages/db/package.json":   builtPackage("@shop/db", "exports"),
			"packages/db/src/index.ts":   importsCore,
		})

		report, _ := runCoachInitLanguages(repo, nil)

		Expect(report.Status).To(Equal("no_rules"))
		Expect(report.Rules[0].Reason).To(ContainSubstring("@shop/db"))
	})

	It("MONO-1: proposes the other rules and does not call their breaks zero without naming it", func() {
		repo := newWorkspace(map[string]string{
			"apps/web/package.json":      workspacePackage("@shop/web"),
			"apps/web/src/index.ts":      "import { price } from '@shop/core'\n\nexport const page = () => price('page')\n",
			"packages/core/package.json": workspacePackage("@shop/core"),
			"packages/core/src/index.ts": "export const price = (sku: string) => sku\n",
			"packages/db/package.json":   builtPackage("@shop/db", "exports"),
			"packages/db/src/index.ts":   importsCore,
		})

		report, _ := runCoachInitLanguages(repo, nil)
		text, stderr, exitCode := runCoachBinary(commandPath, repo, nil, "codesignal", "--init")

		Expect(report.Status).To(Equal("proposed"))
		Expect(report.Policy.ForbiddenImports).To(Equal([]struct{ From, To string }{{"packages-core", "apps-web"}}))
		Expect(report.UnfollowedPackages).To(Equal([]string{"@shop/db"}))
		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		Expect(string(text)).To(ContainSubstring("@shop/db"))
		Expect(string(text)).NotTo(ContainSubstring("Rule breaks at this commit: 0"))
	})

	It("MONO-1: offers no rule against a package with a subpath in build output that no import has reached", func() {
		repo := newWorkspace(map[string]string{
			"apps/web/package.json":      workspacePackage("@shop/web"),
			"apps/web/src/index.ts":      "import { query } from '@shop/db'\n\nexport const page = () => query('page')\n",
			"packages/core/package.json": workspacePackage("@shop/core"),
			"packages/core/src/index.ts": "export const price = (sku: string) => sku\n",
			"packages/db/package.json":   `{"name":"@shop/db","exports":{".":"./src/index.ts","./server":"./dist/server.js"}}` + "\n",
			"packages/db/src/index.ts":   importsCore,
		})

		report, _ := runCoachInitLanguages(repo, nil)

		Expect(report.UnfollowedPackages).To(Equal([]string{"@shop/db"}))
		Expect(report.Policy.ForbiddenImports).NotTo(ContainElement(struct{ From, To string }{"packages-core", "packages-db"}))
	})

	It("proposes rules against it where its imports by name are followed to source", func() {
		paths := `{"compilerOptions":{"module":"esnext","moduleResolution":"bundler","noEmit":true,"paths":{"@shop/db":["./packages/db/src/index.ts"]}},"include":["apps","packages"]}` + "\n"
		repo := newWorkspace(map[string]string{
			"tsconfig.json":              paths,
			"packages/core/package.json": workspacePackage("@shop/core"),
			"packages/core/src/index.ts": "import { query } from '@shop/db'\n\nexport const price = (sku: string) => query(sku)\n",
			"packages/db/package.json":   builtPackage("@shop/db", "main"),
			"packages/db/src/index.ts":   "export const query = (sql: string) => sql\n",
		})

		report, _ := runCoachInitLanguages(repo, nil)

		Expect(report.Status).To(Equal("proposed"))
		Expect(report.Policy.ForbiddenImports).To(Equal([]struct{ From, To string }{{"packages-db", "packages-core"}}))
		Expect(report.UnfollowedPackages).To(BeEmpty())
	})
})
