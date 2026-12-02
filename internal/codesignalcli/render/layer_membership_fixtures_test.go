package render

import "github.com/lousy-agents/coach/pkg/codesignal"

var coveredNextActions = []codesignal.ProjectNextAction{{Kind: "review_policy_coverage"}}

func ptr[T any](value T) *T {
	return &value
}

func membershipOf(analyzed, outside int, named []string) codesignal.LayerMembershipReport {
	return codesignal.LayerMembershipReport{
		Head: codesignal.LayerMembershipRevisionReport{Revision: "head", AnalyzedFiles: analyzed, FilesOutsideLayers: outside, OutsideFilesNamed: named},
	}
}

func goMembershipOf(analyzed, outside int, named []string) codesignal.LayerMembershipReport {
	membership := membershipOf(analyzed, outside, named)
	membership.KeyedByPackageDirectory = true
	return membership
}
