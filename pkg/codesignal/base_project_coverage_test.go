package codesignal

import (
	"testing"

	"github.com/lousy-agents/coach/pkg/domain"
)

type baseCoverageCase struct {
	name  string
	input Input
	want  bool
}

func (c baseCoverageCase) run(t *testing.T) {
	diagnostics := []Diagnostic{{Kind: DiagKindProjectLifecycleIndeterminate, Message: projectLifecycleDiagnosticMessage(c.input)}}
	if got := BaseProjectCoverageIncomplete(diagnostics); got != c.want {
		t.Fatalf("BaseProjectCoverageIncomplete(%q) = %v, want %v", diagnostics[0].Message, got, c.want)
	}
}

func TestBaseProjectCoverageIncompleteReadsTheMessageTheLifecycleDiagnosticGives(t *testing.T) {
	complete := &domain.Coverage{Complete: true}
	incomplete := &domain.Coverage{}
	tests := []baseCoverageCase{
		{"the base is incomplete", Input{ProjectCoverage: complete, ProjectBaseAnalyzed: true, BaseProjectCoverage: incomplete}, true},
		{"the base is unavailable", Input{ProjectCoverage: complete, ProjectBaseAnalyzed: true}, true},
		{"only the head is incomplete", Input{ProjectCoverage: incomplete, ProjectBaseAnalyzed: true, BaseProjectCoverage: complete}, false},
		{"both sides are incomplete", Input{ProjectCoverage: incomplete, ProjectBaseAnalyzed: true, BaseProjectCoverage: incomplete}, true},
		{"a baseline scan has no base side", Input{ProjectCoverage: incomplete}, false},
	}
	for _, test := range tests {
		t.Run(test.name, test.run)
	}
}

func TestBaseProjectCoverageIncompleteIgnoresOtherDiagnostics(t *testing.T) {
	other := []Diagnostic{{Kind: DiagKindProjectCoverageIncomplete, Message: baseCoverageIncompleteReason}, {Kind: "other"}}

	if BaseProjectCoverageIncomplete(other) {
		t.Fatal("a diagnostic that is not the lifecycle diagnostic named the base side")
	}
}
