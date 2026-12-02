package main

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	"github.com/onsi/ginkgo/v2/types"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/internal/codesignalcli/worktreeoverlay"
)

const rootsEmptyCausePolicy = `{"schema_version":"1","roots":["."],"layers":[{"name":"handlers","prefixes":["pkg/handlers"]}],"forbidden_imports":[]}` + "\n"

const (
	rootsEmptyCausePolicyUnderSvc = `{"schema_version":"1","roots":["svc"],"layers":[{"name":"svc","prefixes":["svc"]}],"forbidden_imports":[]}` + "\n"
	rootsEmptyCausePolicyTwoRoots = `{"schema_version":"1","roots":["a","b"],"layers":[{"name":"a","prefixes":["a"]},{"name":"b","prefixes":["b"]}],"forbidden_imports":[]}` + "\n"
)

// GitHub issue #1055: project_roots_empty chose its sentence from files_seen=0, so it said "hold no Go source" for roots that
// do hold Go source Coach did not read. The expectations come from the issue's criteria and docs/cli-codesignal.md's
// --fail-on-incomplete-coverage contract (a root whose files were not read is incomplete, and the report says why), not from
// Coach's output. Each row asserts the whole message.
var _ = Describe("project_roots_empty names what was observed, not only that files_seen is 0 (#1055)", func() {
	const (
		goClosing = "roots_seen=1, files_seen=0; the Go project analysis saw nothing"
		goRoots   = "the policy's roots [.] "
	)

	scanMessage := func(repo string, args ...string) string {
		GinkgoHelper()
		scan := append([]string{"--project-config", "project.json", "--project-language", "go", "--no-interactive", "--format=json", "--fail-on-incomplete-coverage"}, args...)
		stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, scan...)
		report := decodeCoachReport(stdout)
		Expect(report.ProjectCoverage).NotTo(BeNil(), "stdout: %.400s", stdout)
		Expect(report.ProjectCoverage.Complete).To(BeFalse(), "%+v", report.ProjectCoverage)
		Expect(exitCode).To(Equal(3), "stderr: %s", stderr)
		diagnostic, named := rootsEmptyDiagnostic(report.ProjectCoverage)
		Expect(named).To(BeTrue(), "coverage diagnostics: %+v", report.ProjectCoverage.Diagnostics)
		return diagnostic.Message
	}

	When("the module holds no Go file at all", func() {
		It("says the roots hold no Go source, which is true", func() {
			repo := newTempGitRepo()
			commitFiles(repo, map[string]string{"go.mod": goModuleFile, "README.md": "# readme\n", "project.json": rootsEmptyCausePolicy})

			Expect(scanMessage(repo)).To(Equal(goRoots + "hold no Go source: " + goClosing))
		})
	})

	DescribeTable("the module holds Go source only under a directory the Go tool does not read",
		func(path string) {
			repo := newTempGitRepo()
			commitFiles(repo, map[string]string{"go.mod": goModuleFile, path: "package x\n", "project.json": rootsEmptyCausePolicy})

			Expect(scanMessage(repo)).To(Equal(goRoots + "hold Go source only under directories the Go tool does not read (testdata, vendor, or a name that starts with a dot), so none of it was read: " + goClosing))
		},
		Entry("under testdata", "testdata/x/x.go"),
		Entry("under vendor", "vendor/x/x.go"),
		Entry("under a directory named with a leading dot", ".hidden/x/x.go"),
	)

	DescribeTable("the module holds no Go file and Go source lies outside every module",
		func(policy, path, root string, module string) {
			repo := newTempGitRepo()
			commitFiles(repo, map[string]string{module + "go.mod": goModuleFile, path: "package x\n", "project.json": policy})

			Expect(scanMessage(repo)).To(Equal("the policy's roots [" + root + "] hold Go source outside every module, so none of it was read: roots_seen=1, files_seen=0; the Go project analysis saw nothing"))
		},
		Entry("in a directory beside the module", rootsEmptyCausePolicy, "tools/gen.go", ".", "svc/"),
		Entry("directly in the root", rootsEmptyCausePolicy, "gen.go", ".", "svc/"),
	)

	It("names Go source under a directory the Go tool does not read in whichever root holds it", func() {
		repo := newTempGitRepo()
		commitFiles(repo, map[string]string{"a/go.mod": goModuleFile, "b/go.mod": goModuleFile, "b/testdata/x.go": "package x\n", "project.json": rootsEmptyCausePolicyTwoRoots})

		Expect(scanMessage(repo)).To(Equal("the policy's roots [a, b] hold Go source only under directories the Go tool does not read (testdata, vendor, or a name that starts with a dot), so none of it was read: roots_seen=2, files_seen=0; the Go project analysis saw nothing"))
	})

	DescribeTable("a file with its read permission removed is not named when it is not Go source under the roots",
		func(unreadable string) {
			repo := newTempGitRepo()
			commitFiles(repo, map[string]string{"svc/go.mod": goModuleFile, unreadable: "export const A = 1;\n", "project.json": rootsEmptyCausePolicyUnderSvc})
			removeReadAccess(filepath.Join(repo, filepath.FromSlash(unreadable)))

			Expect(scanMessage(repo, "--worktree")).To(Equal("the policy's roots [svc] hold no Go source: roots_seen=1, files_seen=0; the Go project analysis saw nothing"))
		},
		Entry("a TypeScript file under the root", "svc/web/app.ts"),
		Entry("a Go file outside the roots", "other/x.go"),
	)

	When("Go source lies both outside every module and under a directory the Go tool does not read", func() {
		It("names Go source outside every module before Go source under a directory the Go tool does not read", func() {
			repo := newTempGitRepo()
			commitFiles(repo, map[string]string{"svc/go.mod": goModuleFile, "tools/gen.go": "package x\n", "testdata/x.go": "package x\n", "project.json": rootsEmptyCausePolicy})

			Expect(scanMessage(repo)).To(Equal(goRoots + "hold Go source outside every module, so none of it was read: roots_seen=1, files_seen=0; the Go project analysis saw nothing"))
		})
	})

	DescribeTable("the file that cannot be read decides the cause when it is a file the Go tool would read, with its read permission removed",
		func(files map[string]string, unreadable, expected string) {
			files["project.json"] = rootsEmptyCausePolicy
			repo := newTempGitRepo()
			commitFiles(repo, files)
			removeReadAccess(filepath.Join(repo, filepath.FromSlash(unreadable)))

			Expect(scanMessage(repo, "--worktree")).To(Equal(goRoots + expected + ": " + goClosing))
		},
		Entry("source outside every module that cannot be read is named before the cause of being outside",
			map[string]string{"svc/go.mod": goModuleFile, "tools/gen.go": "package x\n"}, "tools/gen.go",
			"hold Go source that could not be read: tools/gen.go (permission denied)"),
		Entry("source that cannot be read is named before source readable outside every module",
			map[string]string{"svc/go.mod": goModuleFile, "tools/gen.go": "package x\n", "tools/hidden.go": "package x\n"}, "tools/hidden.go",
			"hold Go source that could not be read: tools/hidden.go (permission denied)"),
		Entry("source that cannot be read is named before source readable under a directory the Go tool does not read",
			map[string]string{"go.mod": goModuleFile, "pkg/handlers/handlers.go": handlersWithoutImport, "testdata/x.go": "package x\n"}, "pkg/handlers/handlers.go",
			"hold Go source that could not be read: pkg/handlers/handlers.go (permission denied)"),
		Entry("only the unreadable file the Go tool would read is named, not one under testdata",
			map[string]string{"go.mod": goModuleFile, "pkg/a/a.go": "package a\n", "testdata/x.go": "package x\n"}, "pkg/a/a.go",
			"hold Go source that could not be read: pkg/a/a.go (permission denied)"),
	)

	DescribeTable("the only Go file that cannot be read is under a directory the Go tool does not read, with its read permission removed",
		func(path string) {
			repo := newTempGitRepo()
			commitFiles(repo, map[string]string{"go.mod": goModuleFile, path: "package x\n", "project.json": rootsEmptyCausePolicy})
			removeReadAccess(filepath.Join(repo, filepath.FromSlash(path)))

			Expect(scanMessage(repo, "--worktree")).To(Equal(goRoots + "hold Go source only under directories the Go tool does not read (testdata, vendor, or a name that starts with a dot), so none of it was read: " + goClosing))
		},
		Entry("under testdata", "testdata/x/x.go"),
		Entry("under vendor", "vendor/x/x.go"),
		Entry("under a directory named with a leading dot", ".hidden/x/x.go"),
	)

	When("the only Go file is under testdata and the working tree holds it too large to read (#1080)", func() {
		It("still names the directories the Go tool does not read as the cause, which does not depend on the file being selected for analysis", func() {
			repo := newTempGitRepo()
			commitFiles(repo, map[string]string{"go.mod": goModuleFile, "testdata/x/x.go": "package x\n", "project.json": rootsEmptyCausePolicy})
			Expect(os.Truncate(filepath.Join(repo, "testdata", "x", "x.go"), worktreeoverlay.MaxFileBytes+1)).To(Succeed())

			Expect(scanMessage(repo, "--worktree")).To(Equal(goRoots + "hold Go source only under directories the Go tool does not read (testdata, vendor, or a name that starts with a dot), so none of it was read: " + goClosing))
		})
	})

	When("a Go file under testdata and one the Go tool would read both have their read permission removed", func() {
		It("names only the file the Go tool would read", func() {
			repo := newTempGitRepo()
			commitFiles(repo, map[string]string{"go.mod": goModuleFile, "pkg/a/a.go": "package a\n", "testdata/x.go": "package x\n", "project.json": rootsEmptyCausePolicy})
			removeReadAccess(filepath.Join(repo, "pkg", "a", "a.go"))
			removeReadAccess(filepath.Join(repo, "testdata", "x.go"))

			Expect(scanMessage(repo, "--worktree")).To(Equal(goRoots + "hold Go source that could not be read: pkg/a/a.go (permission denied): " + goClosing))
		})
	})

	DescribeTable("every Go file under the root has its read permission removed",
		func(unreadable map[string]string, listed string) {
			files := map[string]string{"go.mod": goModuleFile, "project.json": rootsEmptyCausePolicy}
			maps.Copy(files, unreadable)
			repo := newTempGitRepo()
			commitFiles(repo, files)
			for _, path := range slices.Sorted(maps.Keys(unreadable)) {
				removeReadAccess(filepath.Join(repo, filepath.FromSlash(path)))
			}

			Expect(scanMessage(repo, "--worktree")).To(Equal(goRoots + "hold Go source that could not be read: " + listed + ": " + goClosing))
		},
		Entry("one file", map[string]string{"pkg/handlers/handlers.go": handlersWithoutImport},
			"pkg/handlers/handlers.go (permission denied)"),
		Entry("two files, listed in path order", map[string]string{"pkg/handlers/handlers.go": handlersWithoutImport, "pkg/db/db.go": dbPackageFile},
			"pkg/db/db.go (permission denied), pkg/handlers/handlers.go (permission denied)"),
		Entry("six files, the first five in path order and the rest counted", map[string]string{
			"pkg/a/a.go": "package a\n", "pkg/b/b.go": "package b\n", "pkg/c/c.go": "package c\n",
			"pkg/d/d.go": "package d\n", "pkg/e/e.go": "package e\n", "pkg/f/f.go": "package f\n",
		}, "pkg/a/a.go (permission denied), pkg/b/b.go (permission denied), pkg/c/c.go (permission denied), pkg/d/d.go (permission denied), pkg/e/e.go (permission denied), and 1 more"),
	)

	When("a nested TypeScript tsconfig.json has its read permission removed beside a readable root one", Label("ts-project-backend"), func() {
		It("does not say the roots hold a tsconfig.json that could not be read, because a project was opened", func() {
			skipWithoutRealTypeScriptCompiler()
			repo := tsRepoWithPolicy(`{"schema_version":"1","roots":["."]}`+"\n", map[string]string{
				"tsconfig.json":       tsProjectTSConfigJSON,
				"src/a.ts":            "export const A = 1;\n",
				"tools/tsconfig.json": tsProjectTSConfigJSON,
			})
			commitFile(repo, ".gitignore", "node_modules/\n")
			removeReadAccess(filepath.Join(repo, "tools", "tsconfig.json"))

			stdout, _, _ := runCoachCodesignalBaselineRaw(repo, "--worktree", "--project-language", "typescript", "--no-interactive", "--format=json")

			report := decodeCoachReport(stdout)
			Expect(report.ProjectCoverage).NotTo(BeNil(), "stdout: %.400s", stdout)
			Expect(report.ProjectCoverage.Counts["tsconfig_count"]).To(BeNumerically(">", 0), "a project must have been opened, or the row proves nothing")
			for _, diagnostic := range report.ProjectCoverage.Diagnostics {
				Expect(diagnostic.Message).NotTo(ContainSubstring("hold a tsconfig.json that could not be read"), "%+v", diagnostic)
			}
		})
	})

	DescribeTable("the TypeScript project's only tsconfig.json has its read permission removed",
		func(filesSeen int, alsoUnreadable ...string) {
			skipWithoutRealTypeScriptCompiler()
			repo := tsRepoWithPolicy(`{"schema_version":"1","roots":["."]}`+"\n", map[string]string{
				"tsconfig.json": tsProjectTSConfigJSON,
				"src/a.ts":      "export const A = 1;\n",
			})
			commitFile(repo, ".gitignore", "node_modules/\n")
			removeReadAccess(filepath.Join(repo, "tsconfig.json"))
			for _, path := range alsoUnreadable {
				removeReadAccess(filepath.Join(repo, path))
			}

			stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, "--worktree", "--project-language", "typescript", "--no-interactive", "--format=json", "--fail-on-incomplete-coverage")

			report := decodeCoachReport(stdout)
			Expect(report.ProjectCoverage).NotTo(BeNil(), "stdout: %.400s", stdout)
			Expect(report.ProjectCoverage.Complete).To(BeFalse(), "%+v", report.ProjectCoverage)
			Expect(exitCode).To(Equal(3), "stderr: %s", stderr)
			Expect(report.ProjectCoverage.Counts["tsconfig_count"]).To(BeZero())
			diagnostic, named := rootsEmptyDiagnostic(report.ProjectCoverage)
			Expect(named).To(BeTrue(), "coverage diagnostics: %+v", report.ProjectCoverage.Diagnostics)
			Expect(diagnostic.Message).To(Equal("the policy's roots [.] hold a tsconfig.json that could not be read: tsconfig.json (permission denied): tsconfig_count=0, files_seen=" + strconv.Itoa(filesSeen) + "; the TypeScript project analysis saw nothing"))
			for _, other := range report.ProjectCoverage.Diagnostics {
				Expect(other.Code).NotTo(Equal("ts_no_project_config"), "a tsconfig.json exists, so it is false that none was discovered: %+v", other)
			}
			Expect(report.ProjectProvenance).NotTo(BeNil())
			Expect(report.ProjectProvenance.Head.Coverage.Model).To(Equal("incomplete"))
		},
		Label("ts-project-backend"),
		// files_seen counts the files the TypeScript analysis was handed: the source and package.json, or package.json alone.
		Entry("with the TypeScript source readable", 2),
		Entry("with the TypeScript source unreadable too", 1, "src/a.ts"),
	)
})

// A row that removes read access skips itself under root. As in #1032, the rows run under `mise run acceptance-ci-env` and in
// CI as a non-root user, and this fails the suite if one is skipped where it can run.
var _ = ReportAfterSuite("the #1055 rows that can run are not skipped", func(report Report) {
	for _, spec := range report.SpecReports {
		hierarchy := strings.Join(spec.ContainerHierarchyTexts, " ")
		if !strings.Contains(hierarchy, "(#1055)") || !strings.Contains(hierarchy, "read permission removed") {
			continue
		}
		if spec.State != types.SpecStateSkipped || spec.Failure.Message == "" {
			continue
		}
		if canRemoveReadAccessAndRun(spec) {
			Fail("a #1055 row skipped itself where it can run (uid " + strconv.Itoa(os.Geteuid()) + "): " + spec.Failure.Message)
		}
	}
})
