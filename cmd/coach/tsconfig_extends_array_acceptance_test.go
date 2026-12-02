package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// expectCountWithOnlyUnlistedCause pins the listed-file count to tsc's. A read that is incomplete may say only that a
// TypeScript file under the root is listed by no config, which is true of the file each case leaves out.
func expectCountWithOnlyUnlistedCause(stdout []byte, count float64, file string) {
	Expect(projectAnalyzedFiles(stdout)).To(Equal(count), "tsc's listed count: %.600s", stdout)
	causes := decodeCoachReport(stdout).IncompleteCauses
	if len(causes) == 0 {
		Expect(decodeCoachReport(stdout).ProjectCoverage.Complete).To(BeTrue(), "an incomplete read names its cause: %.600s", stdout)
		return
	}
	Expect(causes).To(HaveLen(1), "stdout: %.600s", stdout)
	Expect(causes[0]).To(ContainSubstring("project_root_sources_unlisted"))
	Expect(causes[0]).To(ContainSubstring(file))
}

// The counts are tsc --listFilesOnly's for the same layouts: one base lists src/a.ts and src/b.ts, and a second base that
// excludes b.ts leaves src/a.ts alone. Each read may also be incomplete for the file the layout leaves out (scripts/s.ts,
// src/b.ts), because a TypeScript file under the root that no config includes is reported as such.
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

		expectCountWithOnlyUnlistedCause(scanTypeScriptBaseline(repo), 2, "scripts/s.ts")
	})

	It("combines the fields each base of the array declares, so the listed files equal tsc's", func() {
		repo := extendsArrayRepo(`{"extends":["./configs/a.json","./configs/b.json"]}`+"\n", map[string]string{
			"configs/a.json": `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10"},"include":["../src"]}` + "\n",
			"configs/b.json": `{"exclude":["../src/b.ts"]}` + "\n",
			"src/a.ts":       "export const a = 1;\n",
			"src/b.ts":       "import { a } from \"./a\";\nconsole.log(a);\n",
		})

		expectCountWithOnlyUnlistedCause(scanTypeScriptBaseline(repo), 1, "src/b.ts")
	})
})
