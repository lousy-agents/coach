package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
	"github.com/lousy-agents/coach/pkg/domain"
)

// wtBasePath is deliberately not named tsconfig*.json. The collector forwards it to the sidecar (#1095), but --worktree
// overlays only names that projectmodel.IsConfigInput admits, so an uncommitted edit to it is the case under test.
const (
	wtBasePath            = "configs/base.json"
	wtExtendingConfig     = `{"extends":"./configs/base.json"}` + "\n"
	wtBaseWithoutAlias    = `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10"},"include":["../pkg"]}` + "\n"
	wtBaseWithAlias       = `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10","paths":{"@db/*":["../pkg/db/*"]}},"include":["../pkg"]}` + "\n"
	wtHandlersPlaceholder = "export function use(): string {\n  return 'placeholder';\n}\n"
	wtHandlersAliasedDB   = "import { Name } from \"@db/d\";\n\nexport function use(): string {\n  return Name;\n}\n"
)

// wtFillRepo commits files and installs the real TypeScript compiler into repo. The standard project is a layer policy
// that forbids pkg/handlers importing pkg/db, plus one committed database file for the alias to reach.
func wtFillRepo(repo string, files map[string]string) string {
	standard := map[string]string{
		".gitignore":   "node_modules/\n",
		"package.json": tsRealCompilerPackageJSON(realTypescriptVersion()),
		"project.json": goLayerPolicyConfigJSON,
		"pkg/db/d.ts":  tsRealDbFile,
	}
	for name, contents := range files {
		standard[name] = contents
	}
	commitFiles(repo, standard)
	installRealTypescriptCompiler(repo, true)
	return repo
}

func wtBaseRepo(tsconfig, base, handlers string) string {
	files := map[string]string{
		"tsconfig.json":     tsconfig,
		"pkg/handlers/h.ts": handlers,
	}
	if base != "" {
		files[wtBasePath] = base
	}
	return wtFillRepo(newTempGitRepo(), files)
}

func wtWriteUntracked(repo, name, contents string) {
	path := filepath.Join(repo, name)
	ExpectWithOffset(1, os.MkdirAll(filepath.Dir(path), 0o755)).To(Succeed())
	ExpectWithOffset(1, os.WriteFile(path, []byte(contents), 0o644)).To(Succeed())
}

func wtScanWorktree(repo string) []byte {
	stdout, stderr, _ := runCoachCodesignalBaselineRaw(repo, "--project-config", "project.json", "--project-language", "typescript", "--format=json", "--worktree")
	ExpectWithOffset(1, stdout).NotTo(BeEmpty(), "stderr: %s", stderr)
	return stdout
}

func wtCoverageNames(report *codesignal.Report, file string) bool {
	if slices.ContainsFunc(report.IncompleteCauses, func(cause string) bool { return strings.Contains(cause, file) }) {
		return true
	}
	return slices.ContainsFunc(report.ProjectCoverage.Diagnostics, func(d domain.Diagnostic) bool {
		return strings.Contains(d.Message, file) || strings.Contains(d.Path, file)
	})
}

// wtExpectEditedBaseJudged accepts the two honest answers for an uncommitted edit to a forwarded base. Either the overlay
// lists the base in scope.worktree.config_files and the answer reflects the edit, or the scan reads incomplete with a
// cause that names the base. A complete answer that lists nothing is a wrong answer.
func wtExpectEditedBaseJudged(stdout []byte, judged func(*codesignal.Report) bool) {
	report := decodeCoachReport(stdout)
	files, _ := worktreeConfigFiles(stdout)
	if slices.Contains(files, wtBasePath) {
		Expect(judged(report)).To(BeTrue(), "the overlay lists %s, so the answer must reflect its uncommitted edit: %.600s", wtBasePath, stdout)
		return
	}
	Expect(report.ProjectCoverage).NotTo(BeNil(), "stdout: %.600s", stdout)
	Expect(report.ProjectCoverage.Complete).To(BeFalse(),
		"the uncommitted edit to %s is not in the answer, so the scan must not read complete: %.600s", wtBasePath, stdout)
	Expect(wtCoverageNames(report, wtBasePath)).To(BeTrue(), "the incomplete cause must name %s: %.600s", wtBasePath, stdout)
}

var _ = Describe("coach codesignal --worktree with an uncommitted edit to a tsconfig extends base not named tsconfig*.json", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	When("the uncommitted base adds a paths alias that a source file imports through", func() {
		addAlias := func() string {
			repo := wtBaseRepo(wtExtendingConfig, wtBaseWithoutAlias, wtHandlersPlaceholder)
			overwriteOnDisk(repo, wtBasePath, wtBaseWithAlias)
			overwriteOnDisk(repo, "pkg/handlers/h.ts", wtHandlersAliasedDB)
			return repo
		}

		It("does not see the alias without the flag, because the committed base has none (control)", func() {
			stdout, stderr, _ := runCoachCodesignalBaselineRaw(addAlias(), "--project-config", "project.json", "--project-language", "typescript", "--format=json")
			ExpectWithOffset(1, stdout).NotTo(BeEmpty(), "stderr: %s", stderr)
			Expect(layerViolationCount(decodeCoachReport(stdout))).To(Equal(0))
		})

		It("reports the forbidden import the alias makes, or reads incomplete naming the base", func() {
			wtExpectEditedBaseJudged(wtScanWorktree(addAlias()), func(report *codesignal.Report) bool {
				return layerViolationCount(report) == 1
			})
		})
	})

	When("the uncommitted base removes the paths alias that a committed source file imports through", func() {
		removeAlias := func() string {
			repo := wtBaseRepo(wtExtendingConfig, wtBaseWithAlias, wtHandlersAliasedDB)
			overwriteOnDisk(repo, wtBasePath, wtBaseWithoutAlias)
			return repo
		}

		It("reports the committed alias's violation without the flag (control)", func() {
			stdout, stderr, _ := runCoachCodesignalBaselineRaw(removeAlias(), "--project-config", "project.json", "--project-language", "typescript", "--format=json")
			ExpectWithOffset(1, stdout).NotTo(BeEmpty(), "stderr: %s", stderr)
			Expect(layerViolationCount(decodeCoachReport(stdout))).To(Equal(1))
		})

		It("does not report the removed alias's violation, or reads incomplete naming the base", func() {
			wtExpectEditedBaseJudged(wtScanWorktree(removeAlias()), func(report *codesignal.Report) bool {
				return layerViolationCount(report) == 0
			})
		})
	})

	When("the base is untracked and a committed tsconfig.json extends it", func() {
		It("judges the untracked base's alias, or reads incomplete naming the base", func() {
			repo := wtBaseRepo(wtExtendingConfig, "", wtHandlersPlaceholder)
			wtWriteUntracked(repo, wtBasePath, wtBaseWithAlias)
			overwriteOnDisk(repo, "pkg/handlers/h.ts", wtHandlersAliasedDB)

			wtExpectEditedBaseJudged(wtScanWorktree(repo), func(report *codesignal.Report) bool {
				return layerViolationCount(report) == 1
			})
		})
	})

	When("the base is untracked and an uncommitted tsconfig.json extends it", func() {
		It("judges the untracked base's alias, or reads incomplete naming the base", func() {
			repo := wtBaseRepo("{}\n", "", wtHandlersPlaceholder)
			overwriteOnDisk(repo, "tsconfig.json", wtExtendingConfig)
			wtWriteUntracked(repo, wtBasePath, wtBaseWithAlias)
			overwriteOnDisk(repo, "pkg/handlers/h.ts", wtHandlersAliasedDB)

			wtExpectEditedBaseJudged(wtScanWorktree(repo), func(report *codesignal.Report) bool {
				return layerViolationCount(report) == 1
			})
		})
	})

	When("the uncommitted base adds an exclude that drops a file the committed base includes", func() {
		It("counts the files tsc lists, one, or reads incomplete naming the base", func() {
			repo := newTempGitRepo()
			commitFiles(repo, map[string]string{
				".gitignore":    "node_modules/\n",
				"package.json":  tsRealCompilerPackageJSON(realTypescriptVersion()),
				"project.json":  singleRootPolicyJSON,
				"tsconfig.json": wtExtendingConfig,
				wtBasePath:      `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10"},"include":["../src"]}` + "\n",
				"src/a.ts":      "export const a = 1;\n",
				"src/b.ts":      "import { a } from \"./a\";\nconsole.log(a);\n",
			})
			installRealTypescriptCompiler(repo, true)
			overwriteOnDisk(repo, wtBasePath, `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10"},"include":["../src"],"exclude":["../src/b.ts"]}`+"\n")

			wtExpectEditedBaseJudged(wtScanWorktree(repo), func(report *codesignal.Report) bool {
				return report.ProjectCoverage.Counts["files_analyzed"] == 1
			})
		})
	})
})
