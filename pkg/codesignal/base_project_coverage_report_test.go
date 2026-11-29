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
