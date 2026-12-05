package codesignal

import (
	"slices"
	"testing"

	"github.com/lousy-agents/coach/pkg/domain"
)

func TestOnlySearchCauses(t *testing.T) {
	tests := []struct {
		name  string
		codes []string
		want  bool
	}{
		{"a search cause", []string{domain.DiagLayerBypassBudgetExceeded}, true},
		{"no cause at all says nothing about which rules", nil, false},
		{"a model cause beside a search cause", []string{domain.DiagLayerBypassBudgetExceeded, "project_file_syntax_error"}, false},
		{"a layer that matches nothing is a model cause", []string{domain.DiagLayerBypassRequiredLayerUnmatched}, false},
		{"a code the table does not list is a model cause", []string{"project_not_yet_classified"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var diagnostics []domain.Diagnostic
			for _, code := range tt.codes {
				diagnostics = append(diagnostics, domain.Diagnostic{Code: code})
			}
			if got := OnlySearchCauses(diagnostics); got != tt.want {
				t.Fatalf("OnlySearchCauses(%v) = %v, want %v", tt.codes, got, tt.want)
			}
		})
	}
}

func TestProjectCauseRules(t *testing.T) {
	if got := ProjectCauseRules("project_callgraph_build_failed"); !slices.Equal(got, []string{LayerBypassRuleID}) {
		t.Fatalf("a search cause feeds %v, want layer_bypass only", got)
	}
	if got := ProjectCauseRules(domain.DiagLayerBypassAmbiguousLayer); !slices.Equal(got, []string{LayerBypassRuleID, LayerViolationRuleID}) {
		t.Fatalf("an ambiguous layer feeds %v, want both rules", got)
	}
}
