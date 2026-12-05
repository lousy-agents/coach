package main

import (
	"os"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

const (
	causeScopeHandlerWithWitness = "package handlers\n\nimport (\n\t\"database/sql\"\n\t\"net/http\"\n\n\t\"example.com/app/pkg/db\"\n)\n\nfunc Use(w http.ResponseWriter, r *http.Request) {\n\t_ = db.Name\n\tvar conn *sql.DB\n\tconn.Query(\"SELECT 1\")\n}\n"
	causeScopeHandlerClean       = "package handlers\n\nimport \"net/http\"\n\nfunc Use(w http.ResponseWriter, r *http.Request) {}\n"
	causeScopeUnparsedSource     = "package broken\n\nfunc Broken( {\n"
	causeScopeParsedSource       = "package broken\n\nfunc Broken() {}\n"
	causeScopeTypesOnlyService   = "package service\n\ntype Request struct{}\n"
	causeScopeUnmatchedPolicy    = `{"schema_version":"1","roots":["."],"layers":[{"name":"handlers","prefixes":["pkg/handlers"]},{"name":"service","prefixes":["pkg/nothing"]},{"name":"db","prefixes":["pkg/db"]}],"forbidden_imports":[{"from":"handlers","to":"db"}],"required_layer":"service"}`
)

// scopedBaseHeadline is the first-screen line of a diff whose base side is incomplete only through causes that can change
// layer-bypass findings and no others.
func scopedBaseHeadline(base string) string {
	return "project coverage: head complete; base " + base[:12] + " INCOMPLETE for architecture.layer_bypass, so the lifecycle (new/existing/resolved) of its findings is unknown and other findings keep theirs, exit status unaffected"
}

type baseThenHeadScan struct {
	stdout   []byte
	exitCode int
	base     string
}

// scanBaseThenHead commits base, then the head's changes over it, and scans the diff between them with the Go backend.
func scanBaseThenHead(base, headChanges map[string]string, extra ...string) baseThenHeadScan {
	GinkgoHelper()
	repo := newTempGitRepo()
	commitFiles(repo, base)
	baseSHA := runGitInRepo(repo, "rev-parse", "HEAD")
	commitFiles(repo, headChanges)
	args := append([]string{"codesignal", "--base", baseSHA, "--project-language", "go"}, extra...)
	stdout, _, exitCode := runCoachBinary(commandPath, repo, os.Environ(), args...)
	return baseThenHeadScan{stdout: stdout, exitCode: exitCode, base: baseSHA}
}

func causeScopeBase(goMod string, extra map[string]string) map[string]string {
	files := map[string]string{
		"go.mod":                   goMod,
		".lousy-agents/coach.json": firstScreenPolicy,
		"pkg/handlers/h.go":        causeScopeHandlerWithWitness,
		"pkg/db/d.go":              dbPackageFile,
		"pkg/service/s.go":         firstScreenService,
	}
	for path, contents := range extra {
		files[path] = contents
	}
	return files
}

func notEvaluatedLine(screen string) string {
	for _, line := range strings.Split(screen, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "not evaluated:") {
			return line
		}
	}
	return ""
}

var _ = Describe("Each coverage cause degrades only the rules whose findings it could change (#1211)", func() {
	When("the head's required layer matches no package, or only a package with no function, a cause the layer rules share", func() {
		DescribeTable("a forbidden import added in the head reads unknown, and the first screen names both rules as not evaluated",
			func(policy, service string) {
				base := map[string]string{
					"go.mod":                   goModuleFile,
					".lousy-agents/coach.json": policy,
					"pkg/handlers/h.go":        causeScopeHandlerClean,
					"pkg/db/d.go":              dbPackageFile,
					"pkg/service/s.go":         service,
				}
				scan := scanBaseThenHead(base, map[string]string{"pkg/handlers/h.go": firstScreenHandlers}, "--format=json")
				text := scanBaseThenHead(base, map[string]string{"pkg/handlers/h.go": firstScreenHandlers})

				violations := projectLayerViolations(decodeCoachReport(scan.stdout))
				Expect(violations).To(HaveLen(1), "%s", scan.stdout)
				Expect(violations[0].Lifecycle).To(Equal(codesignal.Lifecycle("unknown")))
				line := notEvaluatedLine(firstScreen(string(text.stdout)))
				Expect(line).To(And(ContainSubstring(codesignal.LayerBypassRuleID), ContainSubstring(codesignal.LayerViolationRuleID)), "got %s", text.stdout)
			},
			Entry("a required layer that matches no package", causeScopeUnmatchedPolicy, firstScreenService),
			Entry("a required layer whose package declares no function", firstScreenPolicy, causeScopeTypesOnlyService),
		)
	})

	When("only the base side is incomplete, and only through causes that can change layer-bypass findings", func() {
		It("names layer_bypass in the base headline, carries the base coverage as incomplete, and reads the witness unknown and the violation existing", func() {
			text := scanBaseThenHead(causeScopeBase(goModNewerThanInstalled, nil), map[string]string{"go.mod": goModuleFile})
			report := decodeCoachReport(scanBaseThenHead(causeScopeBase(goModNewerThanInstalled, nil), map[string]string{"go.mod": goModuleFile}, "--format=json").stdout)

			Expect(coverageBlock(string(text.stdout))).To(HavePrefix(scopedBaseHeadline(text.base)), "got %s", text.stdout)
			Expect(report.BaseProjectCoverage).NotTo(BeNil())
			Expect(report.BaseProjectCoverage.Complete).To(BeFalse())
			Expect(bypassChanges(report)).To(ConsistOf(HaveField("Lifecycle", codesignal.Lifecycle("unknown"))))
			Expect(projectLayerViolations(report)).To(ConsistOf(HaveField("Lifecycle", codesignal.Lifecycle("existing"))))
		})

		It("still tells a JSON consumer the base is incomplete, through a project_lifecycle_indeterminate that names only the base", func() {
			report := decodeCoachReport(scanBaseThenHead(causeScopeBase(goModNewerThanInstalled, nil), map[string]string{"go.mod": goModuleFile}, "--format=json").stdout)

			Expect(report.Diagnostics).To(ContainElement(And(
				HaveField("Kind", codesignal.DiagKindProjectLifecycleIndeterminate),
				HaveField("Message", And(ContainSubstring("base coverage incomplete"), Not(ContainSubstring("head coverage")))),
			)), "%+v", report.Diagnostics)
		})

		It("keeps the exit status at 0 under --fail-on-incomplete-coverage, as the headline says", func() {
			scan := scanBaseThenHead(causeScopeBase(goModNewerThanInstalled, nil), map[string]string{"go.mod": goModuleFile}, "--fail-on-incomplete-coverage")

			Expect(scan.exitCode).To(Equal(0), "got %s", scan.stdout)
			Expect(coverageBlock(string(scan.stdout))).To(HavePrefix(scopedBaseHeadline(scan.base)))
		})

		It("keeps today's headline when the base side is incomplete through a cause the layer rules share (the control)", func() {
			base := causeScopeBase(goModuleFile, map[string]string{"pkg/broken/broken.go": causeScopeUnparsedSource})
			scan := scanBaseThenHead(base, map[string]string{"pkg/broken/broken.go": causeScopeParsedSource})

			Expect(coverageBlock(string(scan.stdout))).To(HavePrefix(baseOnlyHeadline(scan.base)), "got %s", scan.stdout)
		})
	})

	When("only the TypeScript base's search left a route handler unentered", Label("ts-project-backend"), func() {
		BeforeEach(func() {
			skipWithoutRealTypeScriptCompiler()
		})

		It("names layer_bypass in the base headline, carries the base coverage as incomplete, and reads the witness unknown", func() {
			repo := boundedBypassRepo(map[string]string{"pkg/handlers/users.ts": tsInlineArrowHandlerFile})
			base := runGitInRepo(repo, "rev-parse", "HEAD")
			commitFile(repo, "pkg/handlers/users.ts", tsHandlersBypassFile)

			jsonOut, stderr, _ := runCoachCodesignalRaw(repo, base, "--project-config", "project.json", "--project-language", "typescript", "--format=json")
			text, _, _ := runCoachCodesignalRaw(repo, base, "--project-config", "project.json", "--project-language", "typescript", "--format=text")

			report := decodeCoachReport(jsonOut)
			Expect(firstScreenOf(string(text))).To(ContainSubstring(scopedBaseHeadline(base)), "stderr: %s", stderr)
			Expect(report.BaseProjectCoverage).NotTo(BeNil())
			Expect(report.BaseProjectCoverage.Complete).To(BeFalse())
			Expect(bypassChanges(report)).NotTo(BeEmpty())
			for _, change := range bypassChanges(report) {
				Expect(change.Lifecycle).To(Equal(codesignal.Lifecycle("unknown")))
			}

			_, _, strictExit := runCoachCodesignalRaw(repo, base, "--project-config", "project.json", "--project-language", "typescript", "--fail-on-incomplete-coverage")
			Expect(strictExit).To(Equal(0), "the headline says the exit status is unaffected")
		})
	})

	It("lists every coverage cause in the CLI docs with the kind that decides which rules it degrades", func() {
		doc := documentText("docs/cli-codesignal.md")
		for _, code := range codesignal.ProjectCauseCodes() {
			kind, _ := codesignal.ProjectCauseKindOf(code)
			Expect(doc).To(ContainSubstring("| `"+code+"` | "+string(kind)+" |"), "the docs table does not classify %s as %s", code, kind)
		}
	})

	It("says in the docs table that the Go function-value bound never makes coverage incomplete, so search does not read as a strict failure", func() {
		Expect(documentText("docs/cli-codesignal.md")).To(ContainSubstring("| `project_layer_bypass_function_value_not_followed` | search | `architecture.layer_bypass`; a stated bound that never makes coverage incomplete, so it never fails `--fail-on-incomplete-coverage` |"))
	})
})
