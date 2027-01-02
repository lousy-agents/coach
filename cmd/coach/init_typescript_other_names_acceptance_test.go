package main

import (
	"fmt"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const appImportsKernel = "import { price } from 'kernel'\n\nexport const page = () => price('page')\n"

// aliasWorkspace commits app, which reaches @x/core by the name "kernel" that declare gives it, and core, which imports
// app by a relative path.
func aliasWorkspace(appManifest, importing string, more map[string]string) string {
	GinkgoHelper()
	files := map[string]string{
		"packages/app/package.json":  appManifest + "\n",
		"packages/app/src/index.ts":  importing,
		"packages/core/package.json": workspacePackage("@x/core"),
		"packages/core/src/index.ts": "import { page } from '../../app/src/index'\n\nexport const price = (sku: string) => page() + sku\n",
	}
	for name, content := range more {
		files[name] = content
	}
	return newWorkspace(files)
}

var _ = Describe("coach codesignal --init where a package is named otherwise than by its own name", Label("ts-project-backend"), func() {
	type rule = struct{ From, To string }
	alreadyBroken := rule{"packages-app", "packages-core"}

	expectNoRuleAgainstCore := func(report initLanguagesReport) {
		GinkgoHelper()
		if report.Policy != nil {
			Expect(report.Policy.ForbiddenImports).NotTo(ContainElement(alreadyBroken))
		}
		Expect(report.UnfollowedPackages).To(Equal([]string{"@x/core"}))
	}

	DescribeTable("MONO-1: offers no rule against a package that a manifest depends on under another name",
		func(spec string) {
			manifest := fmt.Sprintf(`{"name":"@x/app","exports":"./src/index.ts","dependencies":{"kernel":%q}}`, spec)

			report, _ := runCoachInitLanguages(aliasWorkspace(manifest, appImportsKernel, nil), nil)

			expectNoRuleAgainstCore(report)
		},
		Entry("workspace:", "workspace:@x/core@*"),
		Entry("npm:", "npm:@x/core@1.0.0"),
		Entry("file:", "file:../core"),
		Entry("link:", "link:../core"),
	)

	It("MONO-1: offers no rule against a package that package.json imports name", func() {
		manifest := `{"name":"@x/app","exports":"./src/index.ts","imports":{"#kernel":"@x/core"}}`

		report, _ := runCoachInitLanguages(aliasWorkspace(manifest, "import '#kernel'\n", nil), nil)

		expectNoRuleAgainstCore(report)
	})

	It("MONO-1: offers no rule against a package that tsconfig paths name in build output", func() {
		paths := `{"compilerOptions":{"module":"esnext","moduleResolution":"bundler","noEmit":true,"paths":{"kernel":["./packages/core/dist/index"]}},"include":["apps","packages"]}` + "\n"
		manifest := `{"name":"@x/app","exports":"./src/index.ts"}`

		report, _ := runCoachInitLanguages(aliasWorkspace(manifest, "export const page = () => 'page'\n", map[string]string{"tsconfig.json": paths}), nil)

		expectNoRuleAgainstCore(report)
	})

	It("MONO-1: offers no rule to another package from one with an import that nothing accounts for", func() {
		manifest := `{"name":"@x/app","exports":"./src/index.ts"}`

		report, _ := runCoachInitLanguages(aliasWorkspace(manifest, appImportsKernel, nil), nil)

		if report.Policy != nil {
			Expect(report.Policy.ForbiddenImports).NotTo(ContainElement(alreadyBroken))
		}
		Expect(report.Unproposed.NotFollowed.Count).To(Equal(1))
	})

	It("MONO-1: does not report a pair with an import it did not follow as having no dependency", func() {
		repo := newWorkspace(map[string]string{
			"packages/web/package.json":  workspacePackage("@r/web"),
			"packages/web/src/index.ts":  "import '@r/core'\n",
			"packages/core/package.json": builtPackage("@r/core", "exports"),
			"packages/core/src/index.ts": "export const price = (sku: string) => sku\n",
		})

		report, _ := runCoachInitLanguages(repo, nil)
		text, stderr, exitCode := runCoachBinary(commandPath, repo, nil, "codesignal", "--init")

		pair := [2]string{"packages/core", "packages/web"}
		Expect(report.Unproposed.Unrelated.Sample).NotTo(ContainElement(pair))
		Expect(report.Unproposed.NotFollowed.Sample).To(Equal([][2]string{pair}))
		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		Expect(string(text)).NotTo(ContainSubstring("no direct dependency found"))
		Expect(string(text)).To(ContainSubstring("packages/core and packages/web"))
	})

	It("still proposes rules past imports of declared third-party packages and of Node's own modules", func() {
		manifest := `{"name":"@x/app","exports":"./src/index.ts","dependencies":{"zod":"^3.0.0"}}`
		repo := newWorkspace(map[string]string{
			"packages/app/package.json":  manifest + "\n",
			"packages/app/src/index.ts":  "import 'zod'\nimport 'node:fs'\nimport 'path'\nimport './style.css'\nimport { price } from '@x/core'\n\nexport const page = () => price('page')\n",
			"packages/core/package.json": workspacePackage("@x/core"),
			"packages/core/src/index.ts": "export const price = (sku: string) => sku\n",
		})

		report, _ := runCoachInitLanguages(repo, nil)

		Expect(report.Status).To(Equal("proposed"))
		Expect(report.Policy.ForbiddenImports).To(Equal([]rule{{"packages-core", "packages-app"}}))
		Expect(report.Unproposed.NotFollowed.Count).To(BeZero())
	})
})
