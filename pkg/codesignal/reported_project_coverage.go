package codesignal

import "github.com/lousy-agents/coach/pkg/domain"

// reportedProjectCoverage is the coverage the report states. It is incomplete when the bypass search was, even where the
// lifecycle of a finding from a phase that completed is not: a handler the search never entered leaves the bypass phase
// incomplete and says nothing about whether the model or the layer-violation evaluation finished.
func reportedProjectCoverage(input Input) *domain.Coverage {
	reported := cloneProjectCoverage(input.ProjectCoverage)
	if reported != nil && reported.Complete && input.HeadBypassCoverage != nil && !input.HeadBypassCoverage.Complete {
		reported.Complete = false
	}
	return reported
}

// reportedBaseProjectCoverage is the base side's coverage as the report carries it, incomplete when the base's bypass
// search was, so a base-side witness that reads unknown always has a base side that says why (#1211).
func reportedBaseProjectCoverage(input Input) *domain.Coverage {
	base := input.BaseProjectCoverage
	if base == nil || !base.Complete || input.BaseBypassCoverage == nil || input.BaseBypassCoverage.Complete {
		return base
	}
	incomplete := *base
	incomplete.Complete = false
	return &incomplete
}
