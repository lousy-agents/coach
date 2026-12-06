package codesignalcli

import (
	"context"
	"encoding/json"
	"io/fs"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/internal/codesignalcli/gitrepo"
	"github.com/lousy-agents/coach/internal/codesignalcli/internal/gitfixture"
	"github.com/lousy-agents/coach/internal/codesignalcli/policyref"
	"github.com/lousy-agents/coach/internal/codesignalcli/projectconfig"
	"github.com/lousy-agents/coach/internal/codesignalcli/render"
	"github.com/lousy-agents/coach/pkg/codesignal"
	"github.com/lousy-agents/coach/pkg/projectmodel"
)

var goScopedLifecycleConfigJSON = json.RawMessage(`{"schema_version":"1","roots":["."],"layers":[{"name":"handlers","prefixes":["pkg/handlers"]},{"name":"service","prefixes":["pkg/service"]},{"name":"db","prefixes":["pkg/db"]}],"forbidden_imports":[{"from":"handlers","to":"db"}],"required_layer":"service"}`)

const (
	goScopedHandlersClean     = "package handlers\n\nimport (\n\t\"net/http\"\n\n\t\"example.com/app/pkg/service\"\n)\n\nfunc Handler(w http.ResponseWriter, r *http.Request) {\n\tservice.Load()\n\tformat()\n}\n\nfunc format() { pad() }\n\nfunc pad() {}\n"
	goScopedHandlersImportDB  = "package handlers\n\nimport (\n\t\"net/http\"\n\n\t\"example.com/app/pkg/db\"\n\t\"example.com/app/pkg/service\"\n)\n\nfunc Handler(w http.ResponseWriter, r *http.Request) {\n\tservice.Load()\n\tformat()\n\t_ = db.Name\n}\n\nfunc format() { pad() }\n\nfunc pad() {}\n"
	goScopedHandlersFuncValue = "package handlers\n\nimport (\n\t\"net/http\"\n\n\t\"example.com/app/pkg/db\"\n\t\"example.com/app/pkg/service\"\n)\n\nfunc Handler(w http.ResponseWriter, r *http.Request) {\n\trun(service.Load)\n\t_ = db.Name\n}\n\nfunc run(step func()) { step() }\n"
	goScopedHandlersNoSource  = "package handlers\n\nimport (\n\t\"example.com/app/pkg/db\"\n\t\"example.com/app/pkg/service\"\n)\n\n// Context stands in for a web framework's request context; a handler written for it has no net/http signature.\ntype Context struct{}\n\nfunc Handler(c *Context) {\n\tservice.Load()\n\t_ = db.Name\n}\n"
	goScopedServiceFile       = "package service\n\nfunc Load() { step() }\n\nfunc step() { last() }\n\nfunc last() {}\n"
	goScopedDBFile            = "package db\n\nvar Name = \"db\"\n"
	goScopedSyntaxErrorSource = "package broken\n\nfunc Broken( {\n"
)

// goScopedLifecycleRepo commits a base whose handler imports db when baseImportsDB, then a head whose handler imports db
// when headImportsDB, plus any extra head files, and returns the repository with the base and head revisions.
func goScopedLifecycleRepo(baseImportsDB, headImportsDB bool, extraHead map[string]string) (dir, base, head string) {
	handlers := func(importsDB bool) string {
		if importsDB {
			return goScopedHandlersImportDB
		}
		return goScopedHandlersClean
	}
	dir = gitfixture.Init(GinkgoT())
	gitfixture.CommitFile(GinkgoT(), dir, "go.mod", "module example.com/app\n\ngo 1.25\n")
	gitfixture.CommitFile(GinkgoT(), dir, "pkg/service/service.go", goScopedServiceFile)
	gitfixture.CommitFile(GinkgoT(), dir, "pkg/db/db.go", goScopedDBFile)
	base = gitfixture.CommitFile(GinkgoT(), dir, "pkg/handlers/handlers.go", handlers(baseImportsDB))
	head = gitfixture.CommitFile(GinkgoT(), dir, "pkg/handlers/handlers.go", handlers(headImportsDB))
	for path, contents := range extraHead {
		head = gitfixture.CommitFile(GinkgoT(), dir, path, contents)
	}
	return dir, base, head
}

func analyzeGoScopedDiff(dir, base, head string) *codesignal.Report {
	files := []gitrepo.SelectedFile{{Path: "pkg/handlers/handlers.go", Language: "go", Status: "modified"}}
	project := &ProjectAnalysis{
		Policy:       policyref.Discovered("project.json"),
		Language:     "go",
		Config:       goScopedLifecycleConfigJSON,
		ConfigDigest: projectconfig.Digest(goScopedLifecycleConfigJSON),
		Backend:      NewGoProjectBackend(),
	}
	report, err := AnalyzeChanges(context.Background(), dir, head, base, files, nil, nil, "all", nil, project)
	Expect(err).NotTo(HaveOccurred())
	return report
}

func layerViolationChanges(report *codesignal.Report) []codesignal.ProjectChange {
	var violations []codesignal.ProjectChange
	for _, change := range report.ProjectChanges {
		if change.RuleID == codesignal.LayerViolationRuleID {
			violations = append(violations, change)
		}
	}
	return violations
}

func hasProjectCoverageCode(report *codesignal.Report, code string) bool {
	for _, diagnostic := range report.ProjectCoverage.Diagnostics {
		if diagnostic.Code == code {
			return true
		}
	}
	return false
}

// firstScreenText is the text report before its first finding.
func firstScreenText(report *codesignal.Report) string {
	text := render.ReportText(report)
	if i := strings.Index(text, "Project findings:"); i >= 0 {
		return text[:i]
	}
	return text
}

var _ = Describe("A Go layer-bypass search cut short by its budget does not degrade the lifecycle of a finding from a phase that completed (#1211)", func() {
	var originalBuildGoLayerBypass func(ctx context.Context, snapshot fs.FS, opts projectmodel.LayerBypassOptions) (projectmodel.LayerBypassResult, error)

	BeforeEach(func() {
		originalBuildGoLayerBypass = buildGoLayerBypass
		DeferCleanup(func() { buildGoLayerBypass = originalBuildGoLayerBypass })
	})

	searchWithATinyBudget := func() {
		buildGoLayerBypass = func(ctx context.Context, snapshot fs.FS, opts projectmodel.LayerBypassOptions) (projectmodel.LayerBypassResult, error) {
			opts.MaxSearchNodes = 1
			return projectmodel.BuildGoLayerBypass(ctx, snapshot, opts)
		}
	}

	It("keeps a forbidden import added beside the cut-short search introduced, in a --base diff, and the first screen names only layer_bypass", func() {
		searchWithATinyBudget()
		report := analyzeGoScopedDiff(goScopedLifecycleRepo(false, true, nil))

		Expect(hasProjectCoverageCode(report, projectmodel.DiagLayerBypassBudgetExceeded)).To(BeTrue(), "the search must actually be cut short by its budget, got %+v", report.ProjectCoverage.Diagnostics)
		violations := layerViolationChanges(report)
		Expect(violations).To(HaveLen(1), "%+v", report.ProjectChanges)
		Expect(violations[0].Lifecycle).To(Equal(codesignal.Lifecycle("introduced")), "the import graph was read completely")
		Expect(report.ProjectSummary.IntroducedChanges).To(Equal(1), "%+v", report.ProjectSummary)
		screen := firstScreenText(report)
		Expect(screen).To(ContainSubstring("architecture.layer_bypass"), "the first screen says the bypass search did not finish: %s", screen)
		Expect(screen).NotTo(ContainSubstring("architecture.layer_violation"), "the layer-violation evaluation completed: %s", screen)
	})

	It("still fails the required-coverage gate, so --fail-on-incomplete-coverage exits 3, while the finding stays introduced", func() {
		searchWithATinyBudget()
		report := analyzeGoScopedDiff(goScopedLifecycleRepo(false, true, nil))

		Expect(codesignal.RequiredCoverageIncomplete(report)).To(BeTrue(), "the bypass search did not finish")
		Expect(report.ProjectCoverage.Complete).To(BeFalse())
		Expect(layerViolationChanges(report)).To(ConsistOf(HaveField("Lifecycle", codesignal.Lifecycle("introduced"))))
	})

	It("still tells a JSON consumer the judged side is incomplete, through project_coverage_incomplete and a project_lifecycle_indeterminate that names the head", func() {
		searchWithATinyBudget()
		report := analyzeGoScopedDiff(goScopedLifecycleRepo(false, true, nil))

		encoded, err := json.Marshal(report)
		Expect(err).NotTo(HaveOccurred())
		var decoded struct {
			Diagnostics []struct {
				Kind    string `json:"kind"`
				Message string `json:"message"`
			} `json:"diagnostics"`
		}
		Expect(json.Unmarshal(encoded, &decoded)).To(Succeed())
		Expect(decoded.Diagnostics).To(ContainElement(HaveField("Kind", "project_coverage_incomplete")), "%s", encoded)
		Expect(decoded.Diagnostics).To(ContainElement(And(
			HaveField("Kind", "project_lifecycle_indeterminate"),
			HaveField("Message", ContainSubstring("head coverage incomplete")),
		)), "%s", encoded)
	})

	It("keeps a layer violation resolved, when the base had the forbidden import and the head removes it beside the cut-short search", func() {
		searchWithATinyBudget()
		report := analyzeGoScopedDiff(goScopedLifecycleRepo(true, false, nil))

		Expect(hasProjectCoverageCode(report, projectmodel.DiagLayerBypassBudgetExceeded)).To(BeTrue(), "got %+v", report.ProjectCoverage.Diagnostics)
		Expect(report.ProjectSummary.ResolvedChanges).To(Equal(1), "%+v", report.ProjectSummary)
		Expect(report.ProjectSummary.UnknownChanges).To(Equal(0), "%+v", report.ProjectSummary)
	})

	It("still degrades a layer violation to unknown when a Go file under the roots does not parse, a cause that can hide an import", func() {
		report := analyzeGoScopedDiff(goScopedLifecycleRepo(false, true, map[string]string{"pkg/broken/broken.go": goScopedSyntaxErrorSource}))

		Expect(hasProjectCoverageCode(report, "project_file_syntax_error")).To(BeTrue(), "got %+v", report.ProjectCoverage.Diagnostics)
		violations := layerViolationChanges(report)
		Expect(violations).To(HaveLen(1), "%+v", report.ProjectChanges)
		Expect(violations[0].Lifecycle).To(Equal(codesignal.Lifecycle("unknown")), "an unparsed source can hide an import, so it degrades the layer rules as before")
	})
})

var _ = Describe("A Go call through a function value that the layer-bypass search does not follow leaves the lifecycle of a layer violation alone (#1211)", func() {
	It("keeps a forbidden import added beside the unfollowed call introduced, in a --base diff, and the first screen does not name layer_violation", func() {
		report := analyzeGoScopedDiff(goScopedLifecycleRepo(false, true, map[string]string{"pkg/handlers/handlers.go": goScopedHandlersFuncValue}))

		Expect(hasProjectCoverageCode(report, projectmodel.DiagLayerBypassFunctionValueNotFollowed)).To(BeTrue(), "the handler must reach a call through a function value, got %+v", report.ProjectCoverage.Diagnostics)
		violations := layerViolationChanges(report)
		Expect(violations).To(HaveLen(1), "%+v", report.ProjectChanges)
		Expect(violations[0].Lifecycle).To(Equal(codesignal.Lifecycle("introduced")))
		Expect(report.ProjectSummary.UnknownChanges).To(Equal(0), "%+v", report.ProjectSummary)
		Expect(firstScreenText(report)).NotTo(ContainSubstring("architecture.layer_violation"))
	})
})

var _ = Describe("A Go layer-bypass search that finds no route handler leaves the lifecycle of a layer violation alone (#1211)", func() {
	It("keeps a forbidden import added beside it introduced, in a --base diff, and the first screen names only layer_bypass", func() {
		report := analyzeGoScopedDiff(goScopedLifecycleRepo(false, true, map[string]string{"pkg/handlers/handlers.go": goScopedHandlersNoSource}))

		Expect(hasProjectCoverageCode(report, projectmodel.DiagLayerBypassNoSources)).To(BeTrue(), "the search must find no route handler, got %+v", report.ProjectCoverage.Diagnostics)
		violations := layerViolationChanges(report)
		Expect(violations).To(HaveLen(1), "%+v", report.ProjectChanges)
		Expect(violations[0].Lifecycle).To(Equal(codesignal.Lifecycle("introduced")), "the import graph was read completely")
		screen := firstScreenText(report)
		Expect(screen).To(ContainSubstring("architecture.layer_bypass"), "%s", screen)
		Expect(screen).NotTo(ContainSubstring("architecture.layer_violation"), "the layer-violation evaluation completed: %s", screen)
	})
})
