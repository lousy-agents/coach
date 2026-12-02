package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

// A file that a tsconfig exclude removes from a dot directory is still listed in the sidecar's input, so files_seen counts
// it. The program, the analysed count, source scope and the exit code all leave it out. That is a known difference, not a
// gate: these rows pin it by comparing each scan with the same repository minus the excluded file (#1116).
var _ = Describe("a file under a dot directory that a tsconfig exclude removes is listed by the sidecar but not analysed (#1116, known difference)", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	scan := func(tsconfig string, extra map[string]string) *codesignal.Report {
		repo := newTempGitRepo()
		files := map[string]string{
			".gitignore":    "node_modules/\n",
			"package.json":  tsRealCompilerPackageJSON(realTypescriptVersion()),
			"tsconfig.json": tsconfig,
			"project.json":  singleRootPolicyJSON,
			"src/a.ts":      "export const a = 1;\n",
		}
		for name, contents := range extra {
			files[name] = contents
		}
		commitFiles(repo, files)
		installRealTypescriptCompiler(repo, true)

		stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, "--project-config", "project.json", "--project-language", "typescript", "--fail-on-incomplete-coverage", "--format=json")
		ExpectWithOffset(1, exitCode).To(Equal(0), "stderr: %s stdout: %.600s", stderr, stdout)
		return decodeCoachReport(stdout)
	}

	scopeRootAnalysed := func(report *codesignal.Report) int {
		for _, root := range report.ProjectScope.Head.Roots {
			if root.Root == "." {
				return root.AnalyzedFiles
			}
		}
		return -1
	}

	DescribeTable("the excluded file adds one to files_seen and changes nothing the answer reads",
		func(tsconfig string, withFile, withoutFile map[string]string) {
			with := scan(tsconfig, withFile)
			control := scan(tsconfig, withoutFile)

			Expect(with.ProjectCoverage.Complete).To(Equal(control.ProjectCoverage.Complete), "the excluded file does not change completeness")
			Expect(with.ProjectCoverage.Counts["files_analyzed"]).To(Equal(control.ProjectCoverage.Counts["files_analyzed"]), "the program analyses the same files")
			Expect(scopeRootAnalysed(with)).To(Equal(with.ProjectCoverage.Counts["files_analyzed"]), "source scope and the program agree on the analysed count")
			Expect(with.ProjectCoverage.Counts["files_seen"]-control.ProjectCoverage.Counts["files_seen"]).To(Equal(1), "the known difference: the sidecar's input lists the excluded file")
		},
		Entry("exclude spelled \".config/.\"", `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10"},"include":["**/*.ts"],"exclude":[".config/."]}`+"\n",
			map[string]string{".config/c.ts": "export const c = 1;\n"},
			map[string]string{}),
		Entry("exclude spelled \".config\"", `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10"},"include":["**/*.ts"],"exclude":[".config"]}`+"\n",
			map[string]string{".config/c.ts": "export const c = 1;\n"},
			map[string]string{}),
		Entry("a .d.ts sibling that a nested files list does not name", `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10"},"include":["src/**/*.ts"]}`+"\n",
			map[string]string{
				".config/tsconfig.json": `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10"},"files":["./c.ts"]}` + "\n",
				".config/c.ts":          "export const c = 1;\n",
				".config/d.d.ts":        "export declare const d: number;\n",
			},
			map[string]string{
				".config/tsconfig.json": `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10"},"files":["./c.ts"]}` + "\n",
				".config/c.ts":          "export const c = 1;\n",
			}),
	)
})
