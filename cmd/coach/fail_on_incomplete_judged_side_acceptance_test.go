package main

import (
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

// GitHub issue #1092: --fail-on-incomplete-coverage judges the side being scanned: the head of a --base diff, the
// working tree under --worktree, the revision under --baseline. An incomplete base is reported, makes every project
// finding it could affect read lifecycle unknown, and does not change the exit status. The expectations are the
// issue's acceptance criteria 1 to 5, written before the change.
var _ = Describe("--fail-on-incomplete-coverage judges the scanned side only (GitHub issue #1092)", func() {
	const (
		brokenHandlers = "package handlers\n\nimport \"example.com/app/pkg/db\"\n\nfunc Use() string {\n\treturn db.Name\n" // never closed
		okHandlers     = handlersImportingDB
		gateFlags      = "--fail-on-incomplete-coverage"
	)

	type scanned struct {
		report   *codesignal.Report
		text     string
		exitCode int
		stderr   string
	}

	goDiff := func(baseHandlers, headHandlers string, format string) scanned {
		repo := goLayeredRepo()
		commitFile(repo, "pkg/handlers/handlers.go", baseHandlers)
		baseSHA := runGitInRepo(repo, "rev-parse", "HEAD")
		commitFile(repo, "pkg/handlers/handlers.go", headHandlers)
		stdout, stderr, exitCode := runCoachCodesignalRaw(repo, baseSHA, "--project-config", "project.json", "--format="+format, gateFlags)
		result := scanned{text: string(stdout), exitCode: exitCode, stderr: string(stderr)}
		if format == "json" {
			result.report = decodeCoachReport(stdout)
		}
		return result
	}

	Describe("criterion 1: the base is incomplete and the head is complete (--base)", func() {
		It("does not exit 3, and reports the base's coverage and cause in the JSON", func() {
			outcome := goDiff(brokenHandlers, okHandlers, "json")

			Expect(outcome.report.ProjectCoverage).NotTo(BeNil(), "%.400s", outcome.text)
			Expect(outcome.report.ProjectCoverage.Complete).To(BeTrue(), "the head is complete: %+v", outcome.report.ProjectCoverage)
			Expect(outcome.report.BaseProjectCoverage).NotTo(BeNil(), "the base's coverage is reported: %.400s", outcome.text)
			Expect(outcome.report.BaseProjectCoverage.Complete).To(BeFalse())
			Expect(outcome.report.BaseProjectCoverage.Diagnostics).NotTo(BeEmpty(), "with its cause")
			Expect(outcome.exitCode).To(Equal(0), "an incomplete base does not change the exit status; stderr: %s", outcome.stderr)
		})

		It("says so on the first screen, and says the exit status is unaffected", func() {
			outcome := goDiff(brokenHandlers, okHandlers, "text")

			firstScreen := strings.SplitN(outcome.text, "\n\n", 2)[0]
			Expect(firstScreen).To(ContainSubstring("INCOMPLETE, so lifecycle (new/existing/resolved) is unknown for project findings, exit status unaffected"), "%.600s", outcome.text)
			Expect(outcome.exitCode).To(Equal(0))
		})
	})

	Describe("criterion 2: every project finding the base's gap could affect reads unknown", func() {
		It("never reads introduced, existing or resolved", func() {
			outcome := goDiff(brokenHandlers, okHandlers, "json")

			var lifecycles []string
			for _, change := range outcome.report.ProjectChanges {
				lifecycles = append(lifecycles, string(change.Lifecycle))
			}
			Expect(lifecycles).NotTo(BeEmpty(), "the head holds a layer violation: %.400s", outcome.text)
			Expect(lifecycles).To(HaveEach("unknown"))
			Expect(outcome.report.Summary.IntroducedSignals).To(BeZero())
		})
	})

	Describe("criterion 3: the head is incomplete", func() {
		It("exits 3 when the base is complete", func() {
			outcome := goDiff(okHandlers, brokenHandlers, "json")

			Expect(outcome.report.ProjectCoverage.Complete).To(BeFalse())
			Expect(outcome.exitCode).To(Equal(3), "stderr: %s", outcome.stderr)
		})

		It("exits 3 when the base is incomplete too", func() {
			outcome := goDiff(brokenHandlers, brokenHandlers+"\n// edited\n", "json")

			Expect(outcome.report.ProjectCoverage.Complete).To(BeFalse())
			Expect(outcome.exitCode).To(Equal(3), "stderr: %s", outcome.stderr)
		})
	})

	Describe("criterion 4: the working tree is the judged side under --worktree", func() {
		worktree := func(committed, edited string) scanned {
			repo := goLayeredRepo()
			commitFile(repo, "pkg/handlers/handlers.go", committed)
			writeWorktreeFile(repo, "pkg/handlers/handlers.go", edited)
			stdout, stderr, exitCode := runCoachBinary(commandPath, repo, nil, "codesignal", "--worktree", "--project-config", "project.json", "--format=json", gateFlags)
			return scanned{report: decodeCoachReport(stdout), text: string(stdout), exitCode: exitCode, stderr: string(stderr)}
		}

		It("does not exit 3 when only the committed revision is incomplete and the edit repairs it", func() {
			outcome := worktree(brokenHandlers, okHandlers)

			Expect(outcome.report.ProjectCoverage).NotTo(BeNil(), "%.400s", outcome.text)
			Expect(outcome.report.ProjectCoverage.Complete).To(BeTrue(), "%+v", outcome.report.ProjectCoverage)
			Expect(outcome.exitCode).To(Equal(0), "stderr: %s", outcome.stderr)
		})

		It("exits 3 when the working tree is incomplete", func() {
			outcome := worktree(okHandlers, brokenHandlers)

			Expect(outcome.report.ProjectCoverage.Complete).To(BeFalse())
			Expect(outcome.exitCode).To(Equal(3), "stderr: %s", outcome.stderr)
		})
	})

	Describe("criterion 4: the revision is the judged side under --baseline", func() {
		baseline := func(handlers string) scanned {
			repo := goLayeredRepo()
			commitFile(repo, "pkg/handlers/handlers.go", handlers)
			stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, "--project-config", "project.json", "--format=json", gateFlags)
			return scanned{report: decodeCoachReport(stdout), text: string(stdout), exitCode: exitCode, stderr: string(stderr)}
		}

		It("exits 3 when the revision is incomplete", func() {
			Expect(baseline(brokenHandlers).exitCode).To(Equal(3))
		})

		It("exits 0 when the revision is complete", func() {
			Expect(baseline(okHandlers).exitCode).To(Equal(0))
		})
	})
})

// The TypeScript twin: the base's tsconfig leaves a first-party source unlisted, so the base is incomplete; the head's
// lists it. A project finding at the head cannot be placed in time, so it reads unknown, and the exit status follows the
// head alone.
var _ = Describe("--fail-on-incomplete-coverage judges the scanned side only, for a TypeScript project (GitHub issue #1092)", Label("ts-project-backend"), func() {
	const layerPolicy = `{"schema_version":"1","roots":["."],"layers":[{"name":"ui","prefixes":["src/ui"]},{"name":"data","prefixes":["src/data"]}],"forbidden_imports":[{"from":"data","to":"ui"}]}` + "\n"
	const listsEverything = `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10"},"include":["src"]}` + "\n"
	const leavesStoreOut = `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10"},"include":["src/ok.ts","src/ui/button.ts"]}` + "\n"

	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	diff := func(baseTSConfig, headTSConfig string) (report *codesignal.Report, exitCode int, stderr []byte) {
		repo := tsRepoWithPolicy(layerPolicy, map[string]string{
			"tsconfig.json":     baseTSConfig,
			"src/ok.ts":         "export const ok = 1;\n",
			"src/ui/button.ts":  "export const label = \"ok\";\n",
			"src/data/store.ts": "import { label } from \"../ui/button\";\nexport const items = [label];\n",
		})
		baseSHA := runGitInRepo(repo, "rev-parse", "HEAD")
		commitFile(repo, "tsconfig.json", headTSConfig)
		stdout, stderr, exitCode := runCoachCodesignalRaw(repo, baseSHA, "--project-language", "typescript", "--no-interactive", "--format=json", "--fail-on-incomplete-coverage")
		return decodeCoachReport(stdout), exitCode, stderr
	}

	It("does not exit 3 when only the base is incomplete, reports its coverage, and reads the finding as unknown", func() {
		report, exitCode, stderr := diff(leavesStoreOut, listsEverything)

		Expect(report.ProjectCoverage).NotTo(BeNil())
		Expect(report.ProjectCoverage.Complete).To(BeTrue(), "%+v", report.ProjectCoverage)
		Expect(report.BaseProjectCoverage).NotTo(BeNil(), "the base's coverage is reported")
		Expect(report.BaseProjectCoverage.Complete).To(BeFalse())
		var lifecycles []string
		for _, change := range report.ProjectChanges {
			lifecycles = append(lifecycles, string(change.Lifecycle))
		}
		Expect(lifecycles).NotTo(BeEmpty(), "the head holds a layer violation")
		Expect(lifecycles).To(HaveEach("unknown"))
		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
	})

	It("exits 3 when the head is incomplete, whatever the base", func() {
		report, exitCode, stderr := diff(listsEverything, leavesStoreOut)

		Expect(report.ProjectCoverage.Complete).To(BeFalse())
		Expect(exitCode).To(Equal(3), "stderr: %s", stderr)
	})
})
