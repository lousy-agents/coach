package codesignal

import "strings"

// The reasons the project_lifecycle_indeterminate diagnostic gives, one per side that cannot support a lifecycle claim.
// BaseProjectCoverageIncomplete reads the base side's from the same constants.
const (
	headCoverageUnavailableReason = "head coverage unavailable"
	headCoverageIncompleteReason  = "head coverage incomplete"
	baseCoverageUnavailableReason = "base coverage unavailable"
	baseCoverageIncompleteReason  = "base coverage incomplete"
)

func projectLifecycleDiagnosticMessage(input Input) string {
	reasons := make([]string, 0, 2)
	if input.ProjectCoverage == nil {
		reasons = append(reasons, headCoverageUnavailableReason)
	} else if !input.ProjectCoverage.Complete {
		reasons = append(reasons, headCoverageIncompleteReason)
	}
	// Only blame the base side when a base model was analyzed or base
	// observations were actually supplied. Baseline runs and head-only
	// diffs never expect base coverage.
	baseSideExpected := input.ProjectBaseAnalyzed || len(input.BaseProjectChanges) > 0
	if baseSideExpected {
		if !input.ProjectBaseAnalyzed || input.BaseProjectCoverage == nil {
			reasons = append(reasons, baseCoverageUnavailableReason)
		} else if !input.BaseProjectCoverage.Complete {
			reasons = append(reasons, baseCoverageIncompleteReason)
		}
	}
	if len(reasons) == 0 {
		return "project lifecycle is indeterminate"
	}
	return "project lifecycle is indeterminate: " + strings.Join(reasons, "; ")
}
