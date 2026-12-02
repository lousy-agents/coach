package codesignalcli

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/lousy-agents/coach/internal/codesignalcli/internal/gitfixture"
	"github.com/lousy-agents/coach/internal/codesignalcli/projectconfig"
	"github.com/lousy-agents/coach/pkg/projectmodel"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// Row (d) of the JavaScript-listed rule (#1065). tsProjectBudgets is a package variable the CLI cannot set, so this row
// runs in-process, as the #958 AC-2 row does. JavaScript paths are forwarded without bytes, so the listed .js files do
// not count against MaxInputBytes: the JavaScript cause is reported and no budget cause appears.
var _ = Describe("A TypeScript project with many listed JavaScript files under a tight input-byte budget", Label("ts-project-backend"), func() {
	BeforeEach(skipWithoutRealTypeScriptCompiler)

	It("reports the JavaScript cause, completes the TypeScript analysis, and names no budget", func() {
		original := tsProjectBudgets
		DeferCleanup(func() { tsProjectBudgets = original })
		tsProjectBudgets.MaxInputBytes = 500

		repo := gitfixture.Init(GinkgoT())
		version := tsAcceptanceRealTypescriptVersion()
		gitfixture.CommitFile(GinkgoT(), repo, "package.json", fmt.Sprintf(`{"devDependencies":{"typescript":%q}}`, version))
		gitfixture.CommitFile(GinkgoT(), repo, "tsconfig.json", `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10","allowJs":true},"include":["src"]}`+"\n")
		for i := 0; i < 3; i++ {
			gitfixture.CommitFile(GinkgoT(), repo, fmt.Sprintf("src/t%d.ts", i), "export const T = 1;\n")
		}
		jsBody := "export const J = 1;\n" + strings.Repeat("// padding padding padding padding padding padding\n", 12)
		var sha string
		for i := 0; i < 40; i++ {
			sha = gitfixture.CommitFile(GinkgoT(), repo, fmt.Sprintf("src/j%02d.js", i), jsBody)
		}
		installRealTypescriptCompilerAt(repo)

		cfg := json.RawMessage(`{"schema_version":"1","roots":["."]}`)
		result, err := NewTSProjectBackend(publishedSources()).Analyze(context.Background(), ProjectBackendRequest{
			Dir:          repo,
			HeadRevision: sha,
			Baseline:     true,
			Config:       cfg,
			ConfigDigest: projectconfig.Digest(cfg),
			Language:     "typescript",
		})

		Expect(err).NotTo(HaveOccurred())
		Expect(result.HeadCoverage).NotTo(BeNil())
		Expect(listedJavaScriptMessages(result.HeadCoverage.Diagnostics)).To(ConsistOf("40 JavaScript files are part of this project and Coach analyses TypeScript only, so rules did not read them"), "%+v", result.HeadCoverage.Diagnostics)
		Expect(budgetCauseCodes(result.HeadCoverage.Diagnostics)).To(BeEmpty(), "the listed JavaScript bytes are not counted against the budget: %+v", result.HeadCoverage.Diagnostics)
		Expect(result.HeadCoverage.Complete).To(BeFalse(), "the listed JavaScript files were not analysed: %+v", result.HeadCoverage)
	})
})

func listedJavaScriptMessages(diagnostics []projectmodel.Diagnostic) []string {
	var messages []string
	for _, diagnostic := range diagnostics {
		if string(diagnostic.Code) == "project_sources_listed_not_analysed" {
			messages = append(messages, strings.SplitN(diagnostic.Message, ". ", 2)[0])
		}
	}
	return messages
}

func budgetCauseCodes(diagnostics []projectmodel.Diagnostic) []string {
	var codes []string
	for _, diagnostic := range diagnostics {
		if strings.Contains(string(diagnostic.Code), "budget") {
			codes = append(codes, string(diagnostic.Code))
		}
	}
	return codes
}
