package codesignal

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/lousy-agents/coach/pkg/domain"
)

const baseProjectCoverageKey = "base_project_coverage"

func marshalReportKeys(t *testing.T, input Input, options Options) map[string]json.RawMessage {
	t.Helper()
	builder, err := New(options)
	if err != nil {
		t.Fatalf("New(%+v): %v", options, err)
	}
	report, err := builder.Build(context.Background(), input)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	raw, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	keys := map[string]json.RawMessage{}
	if err := json.Unmarshal(raw, &keys); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	return keys
}

func TestBaseProjectCoverageIsCarriedWhenTheBaseSideIsIncomplete(t *testing.T) {
	keys := marshalReportKeys(t, projectLifecycleBaseIncompleteInput(), Options{ProjectEnabled: true})

	rawBase, ok := keys[baseProjectCoverageKey]
	if !ok {
		t.Fatalf("report has no %q: keys %v", baseProjectCoverageKey, keys)
	}
	var base domain.Coverage
	if err := json.Unmarshal(rawBase, &base); err != nil {
		t.Fatalf("%s is not a coverage: %v", baseProjectCoverageKey, err)
	}
	if base.Complete || base.Phase != "go_model_build" {
		t.Errorf("base coverage = %+v, want incomplete in phase go_model_build", base)
	}
	if len(base.Diagnostics) != 2 || base.Diagnostics[0] != (domain.Diagnostic{Code: "project_callgraph_build_failed", Message: "go.mod requires Go 1.99 or later", Path: "go.mod"}) {
		t.Errorf("base diagnostics = %+v, want the base side's own, with code, message and path", base.Diagnostics)
	}

	var head domain.Coverage
	if err := json.Unmarshal(keys["project_coverage"], &head); err != nil {
		t.Fatalf("project_coverage: %v", err)
	}
	if !head.Complete || len(head.Diagnostics) != 0 {
		t.Errorf("head coverage = %+v, want the complete head side alone, with none of the base's diagnostics", head)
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
		t.Run(test.name, func(t *testing.T) {
			if _, present := marshalReportKeys(t, test.input, test.options)[baseProjectCoverageKey]; present {
				t.Errorf("report carries %q, want it absent", baseProjectCoverageKey)
			}
		})
	}
}
