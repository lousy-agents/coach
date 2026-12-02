package main

import (
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// tsc reads each files entry as a literal path, so a glob in files names no file. Here test/*.ts covers nothing, and the
// exclude does not leave out a file that tsc never lists: the remedy names no config for test/a.test.ts (#1150, Key B on #1160).
var _ = Describe("a glob in a tsconfig files entry covers nothing, so the remedy names no config for a file the glob would reach (#1150)", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	It("says the config is not named here for a file only a files glob would reach", func() {
		repo := newTempGitRepo()
		commitFiles(repo, map[string]string{
			coachConfigPath:  singleRootPolicyJSON,
			".gitignore":     "node_modules/\n",
			"package.json":   tsRealCompilerPackageJSON(realTypescriptVersion()),
			"tsconfig.json":  `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10"},"files":["src/a.ts","test/*.ts"],"exclude":["test"]}` + "\n",
			"src/a.ts":       "export const a = 1;\n",
			"test/a.test.ts": "export const t = 1;\n",
		})
		installRealTypescriptCompiler(repo, true)

		stdout, stderr, _ := tsBaselineWithFlag(repo, "--scope", "all")
		report := decodeCoachReport(stdout)
		var cause string
		for _, c := range report.IncompleteCauses {
			if strings.Contains(c, "project_root_sources_unlisted") {
				cause = c
			}
		}
		Expect(cause).NotTo(BeEmpty(), "no root cause; causes %v; stderr %s", report.IncompleteCauses, stderr)
		Expect(cause).To(ContainSubstring("Your build's config for the root is not named here"), "%s", cause)
		Expect(cause).NotTo(ContainSubstring("The config that covers"), "%s", cause)
		Expect(cause).NotTo(ContainSubstring("take it out of its exclude"), "%s", cause)
	})
})
