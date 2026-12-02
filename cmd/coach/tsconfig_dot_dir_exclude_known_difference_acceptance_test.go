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

	scanWithPolicy := func(tsconfig, policy string, extra map[string]string) *codesignal.Report {
		repo := newTempGitRepo()
		files := map[string]string{
			".gitignore":    "node_modules/\n",
			"package.json":  tsRealCompilerPackageJSON(realTypescriptVersion()),
			"tsconfig.json": tsconfig,
			"project.json":  policy,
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

	scan := func(tsconfig string, extra map[string]string) *codesignal.Report {
		return scanWithPolicy(tsconfig, singleRootPolicyJSON, extra)
	}

	scopeRootAnalysed := func(report *codesignal.Report) int {
		for _, root := range report.ProjectScope.Head.Roots {
			if root.Root == "." {
				return root.AnalyzedFiles
			}
		}
		return -1
	}

	const (
		dotExcludeTSConfig   = `{"compilerOptions":{"module":"esnext","moduleResolution":"bundler"},"include":["**/*",".config/**/*"],"exclude":[".config/."]}` + "\n"
		noExcludeTSConfig    = `{"compilerOptions":{"module":"esnext","moduleResolution":"bundler"},"include":["**/*",".config/**/*"]}` + "\n"
		dotDirLayerPolicy    = `{"schema_version":"1","roots":["."],"layers":[{"name":"cfg","prefixes":[".config"]},{"name":"ui","prefixes":["ui"]}],"forbidden_imports":[{"from":"cfg","to":"ui"}]}`
		dotDirForbiddenFile  = "import { button } from \"../ui/button\";\n\nexport const c = button;\n"
		dotDirUIButtonFile   = "export const button = 1;\n"
		dotDirCleanExcluded  = "export const c = 1;\n"
		dotDirSyntaxErrorCfg = "export const c = ;\n"
	)

	DescribeTable("the excluded file adds one to files_seen and changes nothing the answer reads",
		func(tsconfig string, withFile, withoutFile map[string]string) {
			with := scan(tsconfig, withFile)
			control := scan(tsconfig, withoutFile)

			Expect(with.ProjectCoverage.Complete).To(Equal(control.ProjectCoverage.Complete), "the excluded file does not change completeness")
			Expect(with.ProjectCoverage.Counts["files_analyzed"]).To(Equal(control.ProjectCoverage.Counts["files_analyzed"]), "the program analyses the same files")
			Expect(scopeRootAnalysed(with)).To(Equal(with.ProjectCoverage.Counts["files_analyzed"]), "source scope and the program agree on the analysed count")
			Expect(with.ProjectCoverage.Counts["files_seen"]-control.ProjectCoverage.Counts["files_seen"]).To(Equal(1), "the known difference: the sidecar's input lists the excluded file")
		},
		Entry("exclude spelled \".config/.\"", `{"compilerOptions":{"module":"esnext","moduleResolution":"bundler"},"include":["**/*",".config/**/*"],"exclude":[".config/."]}`+"\n",
			map[string]string{".config/c.ts": dotDirCleanExcluded},
			map[string]string{}),
		Entry("exclude spelled \".config\"", `{"compilerOptions":{"module":"esnext","moduleResolution":"bundler"},"include":["**/*",".config/**/*"],"exclude":[".config"]}`+"\n",
			map[string]string{".config/c.ts": dotDirCleanExcluded},
			map[string]string{}),
		Entry("a d.ts sibling that a nested files list does not name", `{"compilerOptions":{"module":"esnext","moduleResolution":"bundler"},"include":["src/**/*.ts"]}`+"\n",
			map[string]string{
				".config/tsconfig.json": `{"compilerOptions":{"module":"esnext","moduleResolution":"bundler"},"files":["./c.ts"]}` + "\n",
				".config/c.ts":          dotDirCleanExcluded,
				".config/d.ts":          dotDirCleanExcluded,
			},
			map[string]string{
				".config/tsconfig.json": `{"compilerOptions":{"module":"esnext","moduleResolution":"bundler"},"files":["./c.ts"]}` + "\n",
				".config/c.ts":          dotDirCleanExcluded,
			}),
	)

	It("a syntax error in a dot-directory file does not make the read incomplete, with the file excluded", func() {
		report := scan(dotExcludeTSConfig, map[string]string{".config/c.ts": dotDirSyntaxErrorCfg})

		Expect(report.ProjectCoverage.Complete).To(BeTrue(), "a dot-directory file is never first-party for the parse rule, so its syntax error does not make the read incomplete")
	})

	It("a syntax error in a dot-directory file does not make the read incomplete, with the file included (control)", func() {
		report := scan(noExcludeTSConfig, map[string]string{".config/c.ts": dotDirSyntaxErrorCfg})

		Expect(report.ProjectCoverage.Complete).To(BeTrue(), "the same syntax error reads complete whether or not an exclude removes the file, so the row does not depend on the exclude")
	})

	When("a forbidden import sits in a dot-directory file that the exclude removes", func() {
		withForbiddenImport := map[string]string{".config/c.ts": dotDirForbiddenFile, "ui/button.ts": dotDirUIButtonFile}

		It("reports no layer violation and reads complete, because source scope and the program leave the file out", func() {
			report := scanWithPolicy(dotExcludeTSConfig, dotDirLayerPolicy, withForbiddenImport)

			Expect(report.ProjectCoverage.Complete).To(BeTrue())
			Expect(layerViolationCount(report)).To(Equal(0), "an excluded file is not analysed, so its import is not an edge: %+v", report.ProjectChanges)
		})

		It("reports the same import as architecture.layer_violation when nothing excludes it (control: the rule runs on this layout)", func() {
			report := scanWithPolicy(noExcludeTSConfig, dotDirLayerPolicy, withForbiddenImport)

			Expect(layerViolationCount(report)).To(Equal(1), "without the exclude the import is an edge: %+v", report.ProjectChanges)
		})
	})
})
