package codesignal

import "github.com/lousy-agents/coach/pkg/domain"

// reportedProjectCoverage is one side's coverage as the report states it. It is incomplete when that side's bypass search
// was, even where the lifecycle of a finding from a phase that completed is not: a handler the search never entered leaves
// the bypass phase incomplete and says nothing about whether the model or the layer-violation evaluation finished. On the
// base side this means a witness that reads unknown always has a base side that says why (#1211).
func reportedProjectCoverage(coverage, bypass *domain.Coverage) *domain.Coverage {
	if coverage == nil || !coverage.Complete || bypass == nil || bypass.Complete {
		return coverage
	}
	incomplete := *coverage
	incomplete.Complete = false
	return &incomplete
}

// reportedCoverageDiagnostics are the report-wide coverage diagnostics, read from each side's coverage as the report
// states it. A search-only gap leaves the layer-violation lifecycle alone but still reads as incomplete to a JSON consumer,
// as project_coverage.complete and base_project_coverage do (#1211).
func reportedCoverageDiagnostics(input Input, state projectLifecycleIndeterminacy) []Diagnostic {
	reported := input
	reported.ProjectCoverage = reportedProjectCoverage(input.ProjectCoverage, input.HeadBypassCoverage)
	reported.BaseProjectCoverage = reportedProjectCoverage(input.BaseProjectCoverage, input.BaseBypassCoverage)
	var diagnostics []Diagnostic
	if reported.ProjectCoverage != nil && !reported.ProjectCoverage.Complete {
		diagnostics = append(diagnostics, Diagnostic{
			Kind:    DiagKindProjectCoverageIncomplete,
			Message: "project analysis coverage is incomplete; project observations may be partial",
		})
	}
	baseIncomplete := reported.ProjectBaseAnalyzed && !completeProjectCoverage(reported.BaseProjectCoverage)
	if state.any() || !completeProjectCoverage(reported.ProjectCoverage) || baseIncomplete {
		diagnostics = append(diagnostics, Diagnostic{
			Kind:    DiagKindProjectLifecycleIndeterminate,
			Message: projectLifecycleDiagnosticMessage(reported),
		})
	}
	return diagnostics
}
