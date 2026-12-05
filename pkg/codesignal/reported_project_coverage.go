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
