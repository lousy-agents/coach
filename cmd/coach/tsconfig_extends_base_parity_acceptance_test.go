package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// project_scope's root counts come from the sidecar's root_scopes (ts_sidecar_root_scopes.go), so this spec compares two
// sidecar counts. sourcescope's own resolution of the base is covered by its unit rows, not here.
var _ = Describe("the sidecar's files_analyzed matches the project_scope root count for a tsconfig extends target that is not named tsconfig*.json (#1095)", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	It("reports the same analyzed file count from project_coverage and from project_scope at roots [.]", func() {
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

		var scopeRootFiles float64 = -1
		for _, root := range report.ProjectScope.Head.Roots {
			if root.Root == "." {
				scopeRootFiles = float64(root.AnalyzedFiles)
			}
		}
		Expect(scopeRootFiles).To(Equal(float64(2)), "the base includes src/a.ts and src/b.ts at roots [.]: %.600s", stdout)
		Expect(projectAnalyzedFiles(stdout)).To(Equal(scopeRootFiles), "project_coverage and project_scope count the same files: %.600s", stdout)
	})
})
