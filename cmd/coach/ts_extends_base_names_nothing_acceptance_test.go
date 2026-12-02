package main

import (
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// A root tsconfig.json that extends a base inherits the base's include and exclude, and the text does not show them. The
// remedy names no config for the unlisted files, and never says that this tsconfig.json covers them (#1150; Key A and Key B
// on #1152).
var _ = Describe("a root tsconfig.json that extends a base names no config that covers the unlisted files (#1150)", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	It("says the config is not named here, and never that tsconfig.json covers the files its base excludes", func() {
		repo := newTempGitRepo()
		commitFiles(repo, map[string]string{
			coachConfigPath:      singleRootPolicyJSON,
			".gitignore":         "node_modules/\n",
			"package.json":       tsRealCompilerPackageJSON(realTypescriptVersion()),
			"tsconfig.base.json": `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10"},"include":["src"],"exclude":["src/**/*.test.ts"]}` + "\n",
			"tsconfig.json":      `{"extends":"./tsconfig.base.json"}` + "\n",
			"src/foo.ts":         "export const foo = 1;\n",
			"src/foo.test.ts":    "export const test = 1;\n",
			"scripts/x.ts":       "export const x = 1;\n",
		})
		installRealTypescriptCompiler(repo, true)

		stdout, stderr, _ := tsBaselineWithFlag(repo)
		report := decodeCoachReport(stdout)
		Expect(report.ProjectCoverage.Complete).To(BeFalse(), "the inherited exclude leaves the test file out: %+v", report.ProjectCoverage)

		var cause string
		for _, c := range report.IncompleteCauses {
			if strings.Contains(c, "project_root_sources_unlisted") {
				cause = c
			}
		}
		Expect(cause).NotTo(BeEmpty(), "no root cause; causes %v; stderr %s", report.IncompleteCauses, stderr)
		Expect(cause).To(ContainSubstring("is not named here"), "%s", cause)
		Expect(cause).NotTo(ContainSubstring("The config that covers"), "%s", cause)
	})
})
