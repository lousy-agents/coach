package codesignal

import (
	"testing"

	"github.com/lousy-agents/coach/pkg/domain"
)

func expectNoBaseProjectCoverage(t *testing.T, input Input, options Options) {
	t.Helper()
	if _, present := marshalReportKeys(t, input, options)[baseProjectCoverageKey]; present {
		t.Errorf("report carries %q, want it absent", baseProjectCoverageKey)
	}
}

// Pins: each holds before the field exists and must keep holding. The field is absent when no base side was analyzed,
// when the base side was expected but unavailable, and when its coverage is complete.
func TestBaseProjectCoverageIsAbsentWhenThereIsNoIncompleteBaseSide(t *testing.T) {
	complete := &domain.Coverage{Phase: "full", Complete: true}
	tests := []struct {
		name    string
		input   Input
		options Options
	}{
		{"a baseline scan", Input{Scope: Scope{Revision: "stu901"}, ProjectCoverage: complete}, Options{ProjectEnabled: true, Baseline: true}},
		{"a diff whose head alone was analyzed", Input{Scope: Scope{Revision: "pqr678", Base: "main"}, ProjectCoverage: complete}, Options{ProjectEnabled: true}},
		{"a diff whose base is complete", Input{Scope: Scope{Revision: "pqr678", Base: "main"}, ProjectBaseAnalyzed: true, ProjectCoverage: complete, BaseProjectCoverage: complete}, Options{ProjectEnabled: true}},
		{"a diff whose base was expected but is unavailable", Input{
			Scope: Scope{Revision: "pqr678", Base: "main"}, ProjectCoverage: complete,
			BaseProjectChanges: []ProjectChange{projectLifecycleChange("bypass:service:go-C", "go")},
		}, Options{ProjectEnabled: true}},
		{"a base coverage supplied although no base side was analyzed", Input{
			Scope: Scope{Revision: "pqr678", Base: "main"}, ProjectCoverage: complete,
			BaseProjectCoverage: &domain.Coverage{Phase: "go_model_build", Diagnostics: []domain.Diagnostic{{Code: "project_callgraph_build_failed", Message: "a failure"}}},
		}, Options{ProjectEnabled: true}},
		{"a scan without project analysis", Input{Scope: Scope{Revision: "pqr678", Base: "main"}, ProjectBaseAnalyzed: true, BaseProjectCoverage: &domain.Coverage{Phase: "full"}}, Options{}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) { expectNoBaseProjectCoverage(t, test.input, test.options) })
	}
}
