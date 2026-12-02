package main

import (
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// tsc reads a files entry as a literal path, so a glob belongs in include. The remedy for an unlisted file tells the reader
// so, because a reader who writes a glob into files gets a config that lists nothing for it (#1150).
var _ = Describe("the remedy for an unlisted file says a files entry is a literal path, so a glob belongs in include (#1150)", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	It("tells the reader that a files entry is literal and that globs belong in include", func() {
		repo := newTempGitRepo()
		commitFiles(repo, map[string]string{
			coachConfigPath: singleRootPolicyJSON,
			".gitignore":    "node_modules/\n",
			"package.json":  tsRealCompilerPackageJSON(realTypescriptVersion()),
			"tsconfig.json": `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10"},"include":["src"]}` + "\n",
			"src/a.ts":      "export const a = 1;\n",
			"scripts/x.ts":  "export const x = 1;\n",
		})
		installRealTypescriptCompiler(repo, true)

		stdout, stderr, _ := tsBaselineWithFlag(repo)
		report := decodeCoachReport(stdout)
		var cause string
		for _, c := range report.IncompleteCauses {
			if strings.Contains(c, "project_root_sources_unlisted") {
				cause = c
			}
		}
		Expect(cause).NotTo(BeEmpty(), "no root cause; causes %v; stderr %s", report.IncompleteCauses, stderr)
		Expect(cause).To(ContainSubstring("A files entry is a literal path, so a glob belongs in include."), "%s", cause)
	})
})
