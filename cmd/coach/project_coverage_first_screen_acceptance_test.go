package main

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

const handlersRegisteringAFunction = "package handlers\n\nimport (\n\t\"net/http\"\n\n\t\"example.com/app/pkg/db\"\n)\n\nfunc Use(w http.ResponseWriter, r *http.Request) {\n\t_ = db.Name\n}\n\nfunc Register() {\n\thttp.HandleFunc(\"/\", Use)\n}\n"

const (
	firstScreenPolicy   = `{"schema_version":"1","roots":["."],"layers":[{"name":"handlers","prefixes":["pkg/handlers"]},{"name":"service","prefixes":["pkg/service"]},{"name":"db","prefixes":["pkg/db"]}],"forbidden_imports":[{"from":"handlers","to":"db"}],"required_layer":"service"}`
	firstScreenHandlers = "package handlers\n\nimport (\n\t\"net/http\"\n\n\t\"example.com/app/pkg/db\"\n)\n\nfunc Use() string {\n\treturn db.Name\n}\n\nfunc Handle(w http.ResponseWriter, r *http.Request) { _ = Use() }\n"
	firstScreenService  = "package service\n\nfunc S() {}\n"
)

var projectSummaryLine = regexp.MustCompile(`(?m)^Project summary \(project findings only\): .*$`)

// firstScreen is the report text before the first finding: the header block a reader sees without scrolling.
func firstScreen(text string) string {
	for i, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(line, "Project findings:") || strings.HasPrefix(line, "rule_id:") || strings.HasPrefix(line, "semantic_key:") {
			return strings.Join(strings.Split(text, "\n")[:i], "\n")
		}
	}
	return text
}

// coverageBlock is the first-screen coverage line and the indented lines under it, and nothing else.
func coverageBlock(text string) string {
	var block []string
	for _, line := range strings.Split(text, "\n") {
		switch {
		case strings.HasPrefix(line, "project coverage:"):
			block = append(block, line)
		case len(block) > 0 && strings.HasPrefix(line, "  "):
			block = append(block, line)
		case len(block) > 0:
			return strings.Join(block, "\n")
		}
	}
	return strings.Join(block, "\n")
}

type firstScreenLab struct {
	baseGoMod string
	goMod     string
	files     map[string]string
}

func healthyFirstScreenLab() firstScreenLab {
	return firstScreenLab{baseGoMod: goModuleFile, goMod: goModuleFile, files: map[string]string{
		".lousy-agents/coach.json": firstScreenPolicy,
		"pkg/handlers/h.go":        firstScreenHandlers,
		"pkg/db/d.go":              dbPackageFile,
		"pkg/service/s.go":         firstScreenService,
	}}
}

// firstScreenLabWithUnparsedSource is the healthy lab plus a Go file that does not parse, a cause that can hide an import,
// so it leaves the layer violation's lifecycle unknown.
func firstScreenLabWithUnparsedSource() firstScreenLab {
	lab := healthyFirstScreenLab()
	lab.files["pkg/broken/broken.go"] = "package broken\n\nfunc Broken( {\n"
	return lab
}

// scan commits the lab and returns coach's output for one mode: the baseline of the head, or the diff from a base
// commit to a head that changes only the service package.
func (l firstScreenLab) scan(diff bool, environment []string, extra ...string) (stdout []byte, exitCode int) {
	GinkgoHelper()
	scanned := l.scanIn(diff, environment, extra...)
	return scanned.stdout, scanned.exitCode
}

type scannedLab struct {
	stdout   []byte
	exitCode int
	repo     string
	base     string
}

func (l firstScreenLab) scanIn(diff bool, environment []string, extra ...string) scannedLab {
	GinkgoHelper()
	repo := newTempGitRepo()
	files := l.files
	files["go.mod"] = l.baseGoMod
	commitFiles(repo, files)
	args := []string{"codesignal", "--baseline", "--project-language", "go"}
	base := ""
	if diff {
		base = runGitInRepo(repo, "rev-parse", "HEAD")
		if l.goMod != l.baseGoMod {
			commitFile(repo, "go.mod", l.goMod)
		}
		commitFile(repo, "pkg/service/s.go", firstScreenService+"\nfunc T() {}\n")
		args = []string{"codesignal", "--base", base, "--project-language", "go"}
	}
	stdout, stderr, exitCode := runCoachBinary(commandPath, repo, environment, append(args, extra...)...)
	Expect(exitCode).To(Equal(0), "stderr: %s stdout: %s", stderr, stdout)
	return scannedLab{stdout: stdout, exitCode: exitCode, repo: repo, base: base}
}

// baseOnlyHeadline and baseRemedy are the lines a diff whose base alone is incomplete prints, for the base sha.
func baseOnlyHeadline(base string) string {
	return "project coverage: head complete; base " + base[:12] + " INCOMPLETE, so lifecycle (new/existing/resolved) is unknown for project findings, exit status unaffected"
}

func baseRemedy(base string) string {
	return "  to see why, scan base " + base + " on its own: check it out (for example `git worktree add --detach <dir> " + base + "`), then run `coach codesignal --baseline` there"
}

var _ = Describe("coach codesignal says on its first screen whether project coverage is complete (#934)", func() {
	DescribeTable("a project scan with the Go toolchain missing names the unevaluated rule, the cause and the remedy before the first finding",
		func(diff bool) {
			lab := healthyFirstScreenLab()
			stdout, _ := lab.scan(diff, onlyGitOnPath())
			header := firstScreen(string(stdout))

			Expect(header).To(ContainSubstring("project coverage: INCOMPLETE"))
			Expect(header).To(ContainSubstring("not evaluated: architecture.layer_bypass"))
			Expect(header).NotTo(ContainSubstring("not evaluated: architecture.layer_bypass, architecture.layer_violation"), "the import rule does not need go")
			Expect(header).To(And(ContainSubstring("project_callgraph_build_failed"), ContainSubstring("Go toolchain was not found on PATH"), ContainSubstring("install Go")))
			Expect(string(stdout)).To(ContainSubstring("Project findings:"), "the finding itself is still reported")
		},
		Entry("--baseline", false),
		Entry("--base", true),
	)

	DescribeTable("a project scan whose toolchain is healthy says so on the first screen, and counts no unknown finding",
		func(diff bool) {
			stdout, _ := healthyFirstScreenLab().scan(diff, os.Environ())

			Expect(firstScreen(string(stdout))).To(ContainSubstring("project coverage: complete"))
			Expect(firstScreen(string(stdout))).NotTo(ContainSubstring("INCOMPLETE"))
			Expect(projectSummaryLine.FindString(string(stdout))).To(ContainSubstring("unknown=0"))
		},
		Entry("--baseline", false),
		Entry("--base", true),
	)

	DescribeTable("the project summary accounts for the findings whose lifecycle coverage made unknown",
		func(diff bool) {
			stdout, _ := firstScreenLabWithUnparsedSource().scan(diff, os.Environ())

			Expect(projectSummaryLine.FindString(string(stdout))).To(And(ContainSubstring("active=1"), ContainSubstring("unknown=1")))
		},
		Entry("--baseline", false),
		Entry("--base", true),
	)

	DescribeTable("a layer violation keeps its lifecycle when only the layer-bypass search could not run, because the Go toolchain is missing (#1211)",
		func(diff bool) {
			stdout, _ := healthyFirstScreenLab().scan(diff, onlyGitOnPath())
			header := firstScreen(string(stdout))

			Expect(projectSummaryLine.FindString(string(stdout))).To(And(ContainSubstring("active=1"), ContainSubstring("unknown=0")))
			Expect(header).To(ContainSubstring("not evaluated: architecture.layer_bypass"), "the first screen still discloses the search that did not run")
			Expect(header).NotTo(ContainSubstring(codesignal.LayerViolationRuleID), "the import rule ran")
		},
		Entry("--baseline", false),
		Entry("--base", true),
	)

	DescribeTable("the JSON project_summary carries unknown_changes beside the other counters",
		func(diff bool, lab func() firstScreenLab, environment func() []string, want float64) {
			stdout, _ := lab().scan(diff, environment(), "--format=json")

			summary := decodedProjectSummary(stdout)
			Expect(summary).To(HaveKeyWithValue("unknown_changes", want))
			Expect(summary).To(And(HaveKey("active_changes"), HaveKey("baseline_changes")), "the existing counters stay")
		},
		Entry("--baseline, a Go file that does not parse", false, firstScreenLabWithUnparsedSource, os.Environ, float64(1)),
		Entry("--base, a Go file that does not parse", true, firstScreenLabWithUnparsedSource, os.Environ, float64(1)),
		Entry("--baseline, go missing", false, healthyFirstScreenLab, onlyGitOnPath, float64(0)),
		Entry("--base, go missing", true, healthyFirstScreenLab, onlyGitOnPath, float64(0)),
		Entry("--baseline, healthy", false, healthyFirstScreenLab, os.Environ, float64(0)),
		Entry("--base, healthy", true, healthyFirstScreenLab, os.Environ, float64(0)),
	)

	It("names the base, says why lifecycle is unknown and names the base's own cause, when only the base's coverage is incomplete (#962)", func() {
		lab := healthyFirstScreenLab()
		lab.baseGoMod = goModNewerThanInstalled
		scanned := lab.scanIn(true, os.Environ())
		block := coverageBlock(string(scanned.stdout))

		Expect(block).To(HavePrefix(scopedBaseHeadline(scanned.base)+"\n  cause: project_callgraph_build_failed, project_layer_bypass_source_load_failed: go.mod requires Go 1.99 or later"), "the base cannot build its call graph, which changes only layer-bypass findings (#1211)")
		Expect(block).NotTo(ContainSubstring("to see why"), "the report carries the base's cause, so the first screen names it instead of pointing at a scan of the base")
		Expect(block).NotTo(ContainSubstring("(err:"), "the raw error of the failed tool is left to the JSON report, nested parentheses and all")
	})

	It("gives a remedy for the base that works: scanning the base on its own names the go.mod it needs", func() {
		lab := healthyFirstScreenLab()
		lab.baseGoMod = goModNewerThanInstalled
		scanned := lab.scanIn(true, os.Environ())
		directory := GinkgoT().TempDir()
		runGitInRepo(scanned.repo, "worktree", "add", "--detach", directory, scanned.base)

		stdout, stderr, exitCode := runCoachBinary(commandPath, directory, os.Environ(), "codesignal", "--baseline")

		Expect(exitCode).To(Equal(0), "stderr: %s stdout: %s", stderr, stdout)
		Expect(coverageBlock(string(stdout))).To(ContainSubstring("go.mod requires Go 1.99 or later"))
	})

	It("names only the head's causes when the head is incomplete and the base is healthy", func() {
		lab := healthyFirstScreenLab()
		lab.goMod = goModNewerThanInstalled
		scanned := lab.scanIn(true, os.Environ())
		block := coverageBlock(string(scanned.stdout))

		Expect(block).To(ContainSubstring("project coverage: INCOMPLETE"))
		Expect(block).To(ContainSubstring("cause: project_callgraph_build_failed, project_layer_bypass_source_load_failed: go.mod requires Go 1.99 or later"))
		Expect(block).NotTo(ContainSubstring("base "), "the base is healthy, so the block says nothing about it")
	})

	// Q7 (#282), R1: this lab reproduces #934's wrong answer for 9676ee6e. Red at its parent 71c96812:
	// the base's cause is folded into the head's line instead of naming each side apart.
	It("names both sides, not merged, when the head and the base are both incomplete", func() {
		repo := newTempGitRepo()
		commitFiles(repo, map[string]string{
			"a/go.mod":                 goModNewerThanInstalled,
			"a/pkg/handlers/h.go":      handlersRegisteringAFunction,
			"a/pkg/db/d.go":            dbPackageFile,
			"b/go.mod":                 goModNewerThanInstalled,
			"b/pkg/service/s.go":       firstScreenService,
			".lousy-agents/coach.json": fmt.Sprintf(serviceLayerPolicyAtRoot, "b"),
		})
		base := runGitInRepo(repo, "rev-parse", "HEAD")
		commitFile(repo, "a/go.mod", goModuleFile)

		stdout, stderr, exitCode := runCoachBinary(commandPath, repo, os.Environ(), "codesignal", "--base", base, "--project-language", "go")

		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		block := coverageBlock(string(stdout))
		Expect(block).To(ContainSubstring("project coverage: INCOMPLETE; the project results below may be partial"))
		Expect(block).To(ContainSubstring("not evaluated: architecture.layer_bypass"))
		Expect(block).To(ContainSubstring("cause: project_callgraph_build_failed, project_layer_bypass_source_load_failed: go.mod requires Go 1.99 or later"))
		Expect(block).To(ContainSubstring("  base " + base[:12] + " is INCOMPLETE too, so lifecycle (new/existing/resolved) is unknown for project findings"))
		Expect(block).To(ContainSubstring("is INCOMPLETE too, so lifecycle (new/existing/resolved) is unknown for project findings\n    cause: project_callgraph_build_failed, project_layer_bypass_source_load_failed: go.mod requires Go 1.99 or later"))
		Expect(block).NotTo(ContainSubstring("to see why"))
	})

	It("names every project rule as unevaluated when the policy's roots hold no source file", func() {
		repo := newTempGitRepo()
		commitFiles(repo, map[string]string{
			"go.mod":                   goModuleFile,
			"pkg/handlers/h.go":        "package handlers\n\nfunc H() {}\n",
			"nothing/x.txt":            "no source here\n",
			".lousy-agents/coach.json": `{"schema_version":"1","roots":["nothing"],"layers":[{"name":"handlers","prefixes":["pkg/handlers"]}]}`,
		})

		stdout, stderr, exitCode := runCoachBinary(commandPath, repo, os.Environ(), "codesignal", "--baseline", "--project-language", "go")

		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		header := firstScreen(string(stdout))
		Expect(header).To(ContainSubstring("project coverage: INCOMPLETE"))
		Expect(header).To(ContainSubstring("not evaluated: architecture.layer_bypass, architecture.layer_violation"))
		Expect(header).To(ContainSubstring("project_roots_empty"))
	})

	// Q7 (#282), R1: this lab reproduces #934's wrong answer for 24df9214. Red at its parent eaffc94e:
	// with the head complete, a routine head diagnostic is named as the cause.
	It("names the base side, and no unevaluated head rule, when the head is complete but carries a routine diagnostic (Key B)", func() {
		lab := healthyFirstScreenLab()
		lab.files["pkg/handlers/h.go"] = handlersRegisteringAFunction
		lab.baseGoMod = goModNewerThanInstalled
		scanned := lab.scanIn(true, os.Environ())
		block := coverageBlock(string(scanned.stdout))

		Expect(block).To(HavePrefix(scopedBaseHeadline(scanned.base)+"\n  cause: project_callgraph_build_failed, project_layer_bypass_source_load_failed: go.mod requires Go 1.99 or later"), "the base cannot build its call graph, which changes only layer-bypass findings (#1211)")
		Expect(block).NotTo(ContainSubstring("not evaluated:"), "the head evaluated every rule")
		Expect(block).NotTo(ContainSubstring("project_call_unresolved"), "a routine call diagnostic of the base is no cause")
		Expect(block).NotTo(ContainSubstring("to see why"), "the report carries the base's cause, so the first screen names it")
		Expect(block).NotTo(ContainSubstring("(err:"), "the raw error of the failed tool is left to the JSON report")
	})

	It("names only the failure, not a routine diagnostic of the root that loaded, when one root fails (Key B)", func() {
		repo := newTempGitRepo()
		commitFiles(repo, map[string]string{
			"a/go.mod":                 goModuleFile,
			"a/pkg/handlers/h.go":      handlersRegisteringAFunction,
			"a/pkg/db/d.go":            dbPackageFile,
			"b/go.mod":                 goModNewerThanInstalled,
			"b/pkg/service/s.go":       firstScreenService,
			".lousy-agents/coach.json": fmt.Sprintf(serviceLayerPolicyAtRoot, "b"),
		})

		stdout, stderr, exitCode := runCoachBinary(commandPath, repo, os.Environ(), "codesignal", "--baseline", "--project-language", "go")

		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		header := coverageBlock(string(stdout))
		Expect(header).To(ContainSubstring("not evaluated: architecture.layer_bypass"))
		Expect(header).To(ContainSubstring("cause: project_callgraph_build_failed, project_layer_bypass_source_load_failed: go.mod requires Go 1.99 or later"))
		Expect(header).NotTo(ContainSubstring("project_call_unresolved_framework_registration"), "a routine diagnostic is no cause")
	})

	It("names a layer package that does not build once, and no ambiguous layer (#958)", func() {
		lab := healthyFirstScreenLab()
		lab.files["pkg/service/s.go"] = "package service\n\nfunc S() {\n\tundefinedThing()\n}\n"
		stdout, _ := lab.scan(false, os.Environ())
		block := coverageBlock(string(stdout))

		Expect(block).To(ContainSubstring("project coverage: INCOMPLETE"))
		Expect(strings.Count(block, "cause: project_callgraph_build_failed")).To(Equal(1), "the build failure is named once: %s", block)
		Expect(block).NotTo(ContainSubstring("ambiguous_layer"), "the layer is not ambiguous, its package does not build")
	})

	It("keeps the cause block free of blank lines and gives a go.mod newer than go the remedy (#934)", func() {
		lab := healthyFirstScreenLab()
		lab.baseGoMod, lab.goMod = goModNewerThanInstalled, goModNewerThanInstalled
		stdout, _ := lab.scan(false, os.Environ())
		header := firstScreen(string(stdout))

		Expect(header).To(ContainSubstring("cause: project_callgraph_build_failed, project_layer_bypass_source_load_failed: go.mod requires Go 1.99 or later"))
		Expect(header).To(ContainSubstring("install Go 1.99 or later or put it first on PATH, then re-run"))
		Expect(header).NotTo(MatchRegexp(`(?m)^  cause: .*\n\n`), "a blank line inside the block ends it early")
	})

	It("states coverage when a severity floor withholds every finding", func() {
		stdout, _ := healthyFirstScreenLab().scan(false, onlyGitOnPath(), "--min-severity", "high")

		Expect(firstScreen(string(stdout))).To(ContainSubstring("project coverage: INCOMPLETE"))
	})

	It("prints no coverage line when the repository has no project policy", func() {
		repo := newTempGitRepo()
		commitFile(repo, "go.mod", goModuleFile)
		commitFile(repo, "pkg/handlers/h.go", firstScreenHandlers)
		commitFile(repo, "pkg/db/d.go", dbPackageFile)

		stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo)

		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		Expect(string(stdout)).NotTo(ContainSubstring("project coverage:"))
		Expect(string(stdout)).NotTo(ContainSubstring("Project summary (project findings only):"))
	})

	It("keeps exit 0 and, under --fail-on-incomplete-coverage, exit 3", func() {
		lab := healthyFirstScreenLab()
		repo := newTempGitRepo()
		files := lab.files
		files["go.mod"] = lab.goMod
		commitFiles(repo, files)

		_, _, plain := runCoachBinary(commandPath, repo, onlyGitOnPath(), "codesignal", "--baseline", "--project-language", "go")
		_, _, strict := runCoachBinary(commandPath, repo, onlyGitOnPath(), "codesignal", "--baseline", "--project-language", "go", "--fail-on-incomplete-coverage")

		Expect(plain).To(Equal(0))
		Expect(strict).To(Equal(3))
	})
})

func decodedProjectSummary(stdout []byte) map[string]any {
	GinkgoHelper()
	var report struct {
		ProjectSummary map[string]any `json:"project_summary"`
	}
	Expect(json.Unmarshal(stdout, &report)).To(Succeed(), "stdout: %s", stdout)
	Expect(report.ProjectSummary).NotTo(BeNil())
	return report.ProjectSummary
}
