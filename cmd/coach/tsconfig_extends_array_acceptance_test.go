package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// The counts are tsc --listFilesOnly's for the same layouts: one base lists src/a.ts and src/b.ts, and a second base that
// excludes b.ts leaves src/a.ts alone.
var _ = Describe("coach codesignal --project-language typescript: a tsconfig extends array whose bases are not named tsconfig*.json (#1095)", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	extendsArrayRepo := func(tsconfig string, files map[string]string) string {
		repo := newTempGitRepo()
		all := map[string]string{
			".gitignore":    "node_modules/\n",
			"package.json":  tsRealCompilerPackageJSON(realTypescriptVersion()),
			"project.json":  singleRootPolicyJSON,
			"tsconfig.json": tsconfig,
		}
		for name, contents := range files {
			all[name] = contents
		}
		commitFiles(repo, all)
		installRealTypescriptCompiler(repo, true)
		return repo
	}

	It("reads the one base the array names, so the listed files equal tsc's", func() {
		repo := extendsArrayRepo(`{"extends":["./configs/base.json"]}`+"\n", map[string]string{
			"configs/base.json": `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10"},"include":["../src"]}` + "\n",
			"src/a.ts":          "export const a = 1;\n",
			"src/b.ts":          "import { a } from \"./a\";\nconsole.log(a);\n",
			"scripts/s.ts":      "import { a } from \"../src/a\";\nconsole.log(a);\n",
		})

		stdout := scanTypeScriptBaseline(repo)
		Expect(decodeCoachReport(stdout).ProjectCoverage.Complete).To(BeTrue(), "stdout: %.600s", stdout)
		Expect(projectAnalyzedFiles(stdout)).To(Equal(float64(2)), "tsc lists src/a.ts and src/b.ts: %.600s", stdout)
	})

	It("combines the fields each base of the array declares, so the listed files equal tsc's", func() {
		repo := extendsArrayRepo(`{"extends":["./configs/a.json","./configs/b.json"]}`+"\n", map[string]string{
			"configs/a.json": `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10"},"include":["../src"]}` + "\n",
			"configs/b.json": `{"exclude":["../src/b.ts"]}` + "\n",
			"src/a.ts":       "export const a = 1;\n",
			"src/b.ts":       "import { a } from \"./a\";\nconsole.log(a);\n",
		})

		stdout := scanTypeScriptBaseline(repo)
		Expect(decodeCoachReport(stdout).ProjectCoverage.Complete).To(BeTrue(), "stdout: %.600s", stdout)
		Expect(projectAnalyzedFiles(stdout)).To(Equal(float64(1)), "tsc lists src/a.ts only: %.600s", stdout)
	})
})
