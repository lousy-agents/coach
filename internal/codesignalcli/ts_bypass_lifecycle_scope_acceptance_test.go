package codesignalcli

import (
	"context"
	"encoding/json"
	"fmt"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/internal/codesignalcli/gitrepo"
	"github.com/lousy-agents/coach/internal/codesignalcli/internal/gitfixture"
	"github.com/lousy-agents/coach/internal/codesignalcli/policyref"
	"github.com/lousy-agents/coach/internal/codesignalcli/projectconfig"
	"github.com/lousy-agents/coach/pkg/codesignal"
	"github.com/lousy-agents/coach/pkg/projectmodel"
	"github.com/lousy-agents/coach/pkg/semantics"
)

var tsScopedLifecycleConfigJSON = json.RawMessage(`{"schema_version":"1","roots":["."],"layers":[{"name":"handlers","prefixes":["pkg/handlers"]},{"name":"service","prefixes":["pkg/service"]},{"name":"db","prefixes":["pkg/db"]}],"forbidden_imports":[{"from":"handlers","to":"db"}],"required_layer":"service"}`)

const (
	tsScopedHandlersClean    = "import { load } from \"../service/service\";\n\nexport function handler(): string {\n  return load();\n}\n"
	tsScopedHandlersImportDB = "import { load } from \"../service/service\";\nimport { name } from \"../db/db\";\n\nexport function handler(): string {\n  return load() + name;\n}\n"
	tsScopedServiceFile      = "export function load(): string {\n  return \"loaded\";\n}\n"
	tsScopedDBFile           = "export const name = \"db\";\n"
)

// tsScopedLifecycleRepo commits a base whose handler does not import db, then a head whose handler does.
func tsScopedLifecycleRepo() (dir, base, head string) {
	dir = gitfixture.Init(GinkgoT())
	gitfixture.CommitFile(GinkgoT(), dir, "package.json", fmt.Sprintf(`{"devDependencies":{"typescript":%q}}`, tsAcceptanceRealTypescriptVersion()))
	gitfixture.CommitFile(GinkgoT(), dir, "tsconfig.json", `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10","strict":true},"include":["pkg"]}`+"\n")
	gitfixture.CommitFile(GinkgoT(), dir, "pkg/service/service.ts", tsScopedServiceFile)
	gitfixture.CommitFile(GinkgoT(), dir, "pkg/db/db.ts", tsScopedDBFile)
	base = gitfixture.CommitFile(GinkgoT(), dir, "pkg/handlers/handlers.ts", tsScopedHandlersClean)
	head = gitfixture.CommitFile(GinkgoT(), dir, "pkg/handlers/handlers.ts", tsScopedHandlersImportDB)
	installRealTypescriptCompilerAt(dir)
	return dir, base, head
}

func analyzeTSScopedDiff(dir, base, head string) *codesignal.Report {
	files := []gitrepo.SelectedFile{{Path: "pkg/handlers/handlers.ts", Language: semantics.LanguageTypeScript, Status: "modified"}}
	project := &ProjectAnalysis{
		Policy:       policyref.Discovered("project.json"),
		Language:     "typescript",
		Config:       tsScopedLifecycleConfigJSON,
		ConfigDigest: projectconfig.Digest(tsScopedLifecycleConfigJSON),
		Backend:      NewTSProjectBackend(publishedSources()),
	}
	report, err := AnalyzeChanges(context.Background(), dir, head, base, files, nil, nil, "all", nil, project)
	Expect(err).NotTo(HaveOccurred())
	return report
}

var _ = Describe("A TypeScript layer-bypass search stopped by its deadline does not degrade the lifecycle of a layer violation (#1211)", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
		original := buildTypeScriptLayerBypass
		DeferCleanup(func() { buildTypeScriptLayerBypass = original })
		buildTypeScriptLayerBypass = func(ctx context.Context, model projectmodel.Model, requiredLayer projectmodel.BypassLayer) projectmodel.LayerBypassResult {
			expired, cancel := context.WithCancel(ctx)
			cancel()
			return projectmodel.BuildTypeScriptLayerBypassFromModel(expired, model, requiredLayer)
		}
	})

	It("keeps a forbidden import added in the head introduced, while --fail-on-incomplete-coverage still exits 3", func() {
		report := analyzeTSScopedDiff(tsScopedLifecycleRepo())

		Expect(hasProjectCoverageCode(report, projectmodel.DiagLayerBypassBudgetExceeded)).To(BeTrue(), "the search must actually stop on its deadline, got %+v", report.ProjectCoverage.Diagnostics)
		Expect(layerViolationChanges(report)).To(ConsistOf(HaveField("Lifecycle", codesignal.Lifecycle("introduced"))), "the import graph was read completely: %+v", report.ProjectChanges)
		Expect(codesignal.RequiredCoverageIncomplete(report)).To(BeTrue(), "the bypass search did not finish, so the strict gate still fails")
	})
})
