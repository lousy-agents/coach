package codesignal

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/lousy-agents/coach/pkg/domain"
)

var (
	goCauseConstant = regexp.MustCompile(`(?m)^\s*(?:const\s+)?(?:Diag|TSGap)\w*\s*=\s*"((?:project|ts)_[a-z0-9_]+)"`)
	tsCauseCode     = regexp.MustCompile(`(?:code:\s*|Code\s*=\s*)"(ts_[a-z0-9_]+)"|"(ts_reference_[a-z_]+|ts_extends_cycle|ts_reachability_[a-z_]+_gap)"`)
)

// declaredCauseCodes are the coverage cause codes the Go backends and the TypeScript sidecar declare in their sources.
func declaredCauseCodes(t *testing.T) []string {
	t.Helper()
	var codes []string
	collect := func(pattern string, expression *regexp.Regexp) {
		files, err := filepath.Glob(pattern)
		if err != nil || len(files) == 0 {
			t.Fatalf("no sources match %s: %v", pattern, err)
		}
		for _, file := range files {
			if strings.HasSuffix(file, "_test.go") || strings.HasSuffix(file, ".test.ts") {
				continue
			}
			source, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			for _, match := range expression.FindAllStringSubmatch(string(source), -1) {
				for _, code := range match[1:] {
					if code != "" && !slices.Contains(codes, code) {
						codes = append(codes, code)
					}
				}
			}
		}
	}
	collect("../projectmodel/*.go", goCauseConstant)
	collect("../domain/*.go", goCauseConstant)
	collect("../../js/semantics/src/project-sidecar/*.ts", tsCauseCode)
	return codes
}

func TestEveryDeclaredCoverageCauseHasAScope(t *testing.T) {
	for _, code := range declaredCauseCodes(t) {
		if _, listed := ProjectCauseKindOf(code); !listed {
			t.Errorf("%s is declared as a coverage cause but projectCauses does not say which rules it degrades", code)
		}
	}
}

func TestTheCauseTableListsOnlyCodesABackendDeclares(t *testing.T) {
	declared := declaredCauseCodes(t)
	for _, code := range ProjectCauseCodes() {
		if !slices.Contains(declared, code) {
			t.Errorf("projectCauses lists %s, which no backend declares", code)
		}
	}
}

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
