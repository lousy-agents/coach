package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("sourcescope and the TypeScript sidecar agree on a tsconfig extends target that is not named tsconfig*.json (#1095)", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	It("reports the same analyzed file count from the sidecar and from sourcescope at roots [.]", func() {
		repo := newTempGitRepo()
		commitFile(repo, ".gitignore", "node_modules/\n")
		commitFile(repo, "package.json", tsRealCompilerPackageJSON(realTypescriptVersion()))
		commitFile(repo, "project.json", singleRootPolicyJSON)
		commitFile(repo, "tsconfig.json", `{"extends":"./configs/base.json"}`+"\n")
		commitFile(repo, "configs/base.json", `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10"},"include":["../src"]}`+"\n")
		commitFile(repo, "src/a.ts", "export const a = 1;\n")
		commitFile(repo, "src/b.ts", "import { a } from \"./a\";\nconsole.log(a);\n")
		commitFile(repo, "scripts/s.ts", "import { a } from \"../src/a\";\nconsole.log(a);\n")
		installRealTypescriptCompiler(repo, true)

		stdout := scanTypeScriptBaseline(repo)
		report := decodeCoachReport(stdout)
		Expect(report.ProjectScope).NotTo(BeNil(), "stdout: %.600s", stdout)

		var sourceScopeFiles float64 = -1
		for _, root := range report.ProjectScope.Head.Roots {
			if root.Root == "." {
				sourceScopeFiles = float64(root.AnalyzedFiles)
			}
		}
		Expect(sourceScopeFiles).To(Equal(float64(2)), "sourcescope analyses src/a.ts and src/b.ts at roots [.]: %.600s", stdout)
		Expect(projectAnalyzedFiles(stdout)).To(Equal(sourceScopeFiles), "the sidecar and sourcescope count the same files: %.600s", stdout)
	})
})
