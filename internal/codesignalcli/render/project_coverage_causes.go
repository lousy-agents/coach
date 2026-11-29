package render

import (
	"fmt"
	"slices"
	"strings"

	"github.com/lousy-agents/coach/pkg/codesignal"
	"github.com/lousy-agents/coach/pkg/domain"
)

// layerBypassDiagnosticPrefixes are the codes of the phases that only the layer-bypass rule depends on: the call graph
// and the search over it. Any other project diagnostic (roots, files, backend) leaves every project rule unevaluated.
var layerBypassDiagnosticPrefixes = []string{"project_layer_bypass_", "project_callgraph_", "project_call_unresolved_"}

const analysisLimitDiagnosticPrefix = "project_call_unresolved_"

func unevaluatedProjectRules(diagnostics []domain.Diagnostic) []string {
	var rules []string
	for _, diagnostic := range diagnostics {
		if dependsOnlyOnLayerBypass(diagnostic.Code) {
			rules = append(rules, codesignal.LayerBypassRuleID)
			continue
		}
		return []string{codesignal.LayerBypassRuleID, codesignal.LayerViolationRuleID}
	}
	return slices.Compact(rules)
}

func dependsOnlyOnLayerBypass(code string) bool {
	return slices.ContainsFunc(layerBypassDiagnosticPrefixes, func(prefix string) bool { return strings.HasPrefix(code, prefix) })
}

// projectCoverageCauses names the head's coverage diagnostics, a cause the user can act on before one that is a limit of
// the analysis, and falls back to the report's own project-coverage diagnostics when only the base side is incomplete.
func projectCoverageCauses(report *codesignal.Report) []string {
	groups := groupProjectDiagnostics(report.ProjectCoverage.Diagnostics)
	slices.SortStableFunc(groups, compareByActionability)
	causes := make([]string, 0, len(groups))
	for _, group := range groups {
		causes = append(causes, fmt.Sprintf("%s: %s%s", group.code, group.message, occurrenceSuffix(group.count)))
	}
	if len(causes) > 0 {
		return causes
	}
	for _, diagnostic := range report.Diagnostics {
		if diagnostic.Kind == codesignal.DiagKindProjectCoverageIncomplete || diagnostic.Kind == codesignal.DiagKindProjectLifecycleIndeterminate {
			causes = append(causes, fmt.Sprintf("%s: %s", diagnostic.Kind, diagnostic.Message))
		}
	}
	return causes
}

// compareByActionability puts a limit of the analysis after every cause the user can act on.
func compareByActionability(a, b projectDiagnosticGroup) int {
	return limitRank(a.code) - limitRank(b.code)
}

func limitRank(code string) int {
	if strings.HasPrefix(code, analysisLimitDiagnosticPrefix) {
		return 1
	}
	return 0
}
