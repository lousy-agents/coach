package tstoolchain

import (
	"testing"

	"github.com/lousy-agents/coach/internal/codesignalcli/policyref"
	"github.com/lousy-agents/coach/internal/codesignalcli/projectreadiness"
)

func TestGapLineEscapesARootNameAndAVersion(t *testing.T) {
	tests := []struct {
		name    string
		finding projectreadiness.RootFinding
		want    string
	}{
		{"a root name with an escape", projectreadiness.RootFinding{Root: "pkg\x1bx", Version: "5.9.3"}, `typescript_version_mismatch ("pkg\x1bx"@5.9.3): run coach codesignal --baseline --check-project --project-language typescript`},
		{"a version with a carriage return", projectreadiness.RootFinding{Root: ".", Version: "5.9.3\r"}, `typescript_version_mismatch (.@"5.9.3\r"): run coach codesignal --baseline --check-project --project-language typescript`},
		{"printable values are unchanged", projectreadiness.RootFinding{Root: "apps/web", Version: "5.9.3"}, `typescript_version_mismatch (apps/web@5.9.3): run coach codesignal --baseline --check-project --project-language typescript`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertGapLine(t, tt.finding, tt.want)
		})
	}
}

func assertGapLine(t *testing.T, finding projectreadiness.RootFinding, want string) {
	t.Helper()
	if got := gapRemediationLine("typescript_version_mismatch", policyref.Ref{}, []projectreadiness.RootFinding{finding}); got != want {
		t.Errorf("gapRemediationLine =\n%q\nwant\n%q", got, want)
	}
}
