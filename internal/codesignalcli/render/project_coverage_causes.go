package render

import (
	"fmt"
	"slices"
	"strings"

	"github.com/lousy-agents/coach/pkg/codesignal"
	"github.com/lousy-agents/coach/pkg/domain"
)

const analysisLimitDiagnosticPrefix = "project_call_unresolved_"

// routineDiagnosticCodes are the diagnostics a complete run carries too, so none is a cause of incompleteness (the call a bounded
// bypass search left unfollowed is one: it bounds the search and does not cut it short): a call the
// analysis cannot follow (through an interface, a function value, reflection, or a registered handler) does not make the
// coverage incomplete (a synthetic wrapper does, and stays one), nor does the layer-bypass bound that names such a call
// a handler reaches, and the two notes about test files the production scope leaves out say that the result is
// unaffected.
var routineDiagnosticCodes = []string{
	"project_call_unresolved_interface",
	"project_call_unresolved_function_value",
	"project_call_unresolved_reflection",
	"project_call_unresolved_framework_registration",
	domain.DiagLayerBypassFunctionValueNotFollowed,
	domain.DiagLayerBypassFunctionValuePassedNotFollowed,
	domain.DiagTestSourcesUnlisted,
	domain.DiagTestSourcesListedNotAnalysed,
	"ts_reachability_local_call_not_followed_gap",
}

// incompleteCauseDiagnostics are the coverage's diagnostics that can have made it incomplete: none when it is complete
// (a diff's other side is then the cause), and otherwise all but the routine ones. The head's and the base's coverage
// are read by this one rule.
func incompleteCauseDiagnostics(coverage *domain.Coverage) []domain.Diagnostic {
	if coverage == nil || coverage.Complete {
		return nil
	}
	return slices.DeleteFunc(slices.Clone(coverage.Diagnostics), func(diagnostic domain.Diagnostic) bool {
		return slices.Contains(routineDiagnosticCodes, diagnostic.Code)
	})
}

// projectCoverageCauses names the head's causes, a cause the user can act on before one that is a limit of the analysis,
// and falls back to the report's own project-coverage diagnostics when the head names none, as when only the base side
// is incomplete.
func projectCoverageCauses(report *codesignal.Report) []string {
	causes := causeLines(incompleteCauseDiagnostics(report.ProjectCoverage))
	if len(causes) > 0 {
		return causes
	}
	for _, diagnostic := range report.Diagnostics {
		if diagnostic.Kind == codesignal.DiagKindProjectCoverageIncomplete {
			causes = append(causes, fmt.Sprintf("%s: %s", diagnostic.Kind, diagnostic.Message))
		}
	}
	return causes
}

// baseCoverageCauses names the base's causes by the same rule as the head's, from the coverage the report carries for
// the base, and none when it carries none.
func baseCoverageCauses(report *codesignal.Report) []string {
	return causeLines(incompleteCauseDiagnostics(report.BaseProjectCoverage))
}

// causeLines merges diagnostics that carry one message and puts a cause the user can act on before a limit of the
// analysis.
func causeLines(diagnostics []domain.Diagnostic) []string {
	groups := groupCauses(diagnostics)
	slices.SortStableFunc(groups, compareByActionability)
	causes := make([]string, 0, len(groups))
	for _, group := range groups {
		causes = append(causes, fmt.Sprintf("%s: %s%s", strings.Join(group.codes, ", "), group.message, occurrenceSuffix(group.repeats())))
	}
	return causes
}

// compareByActionability puts a limit of the analysis after every cause the user can act on.
func compareByActionability(a, b causeGroup) int {
	return groupRank(a) - groupRank(b)
}

// groupRank is a limit's rank only when every code of the group is a limit: a group that one actionable code reports is
// actionable.
func groupRank(group causeGroup) int {
	if slices.ContainsFunc(group.codes, func(code string) bool { return limitRank(code) == 0 }) {
		return 0
	}
	return 1
}

func limitRank(code string) int {
	if strings.HasPrefix(code, analysisLimitDiagnosticPrefix) {
		return 1
	}
	return 0
}
