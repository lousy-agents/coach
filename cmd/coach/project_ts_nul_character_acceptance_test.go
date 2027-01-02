package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/internal/tstestutil"
)

var _ = Describe("coach scans a TypeScript project holding NUL characters in strings (NUL-1, coach#1640)", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	DescribeTable("NUL-1: analyses the .ts and .tsx files and reports the forbidden import after each NUL",
		func(version string) {
			repo := newTempGitRepo()
			commitRealTSLayerFixture(repo, version)
			commitFile(repo, ".gitignore", "node_modules\n")
			commitFile(repo, "pkg/handlers/n.ts", "export const sep = \"\x00\";\nimport { d } from \"../db/d\";\nexport const n = d;\n")
			commitFile(repo, "pkg/handlers/x.tsx", "export const sep = `a\x00b`;\nimport { d } from \"../db/d\";\nexport const x = d;\n")
			tstestutil.InstallTypeScriptCompilerVersion(repo, version)

			stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, "--project-config", "project.json", "--project-language", "typescript", "--format=text", "--no-interactive", "--fail-on-incomplete-coverage")
			output := string(stdout) + string(stderr)

			Expect(exitCode).To(Equal(0), output)
			Expect(output).To(ContainSubstring("compiler: " + version + " (project)"))
			Expect(output).To(ContainSubstring("pkg/handlers/n.ts"))
			Expect(output).To(ContainSubstring("pkg/handlers/x.tsx"))
			Expect(output).NotTo(ContainSubstring("could not be analysed"))
			Expect(output).NotTo(ContainSubstring("binary"))
		},
		Entry("7.0.2", "7.0.2"),
		Entry("7.1.2", "7.1.2"),
	)
})
