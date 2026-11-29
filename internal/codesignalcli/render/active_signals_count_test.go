package render

import (
	"strings"
	"testing"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

// The header's active signals count names a file-local and a project part only when the Project summary counts fewer
// than the header does. Each row is one clause of that guard flipping the outcome on its own.
func TestHeaderActiveSignalsCount(t *testing.T) {
	tests := []struct {
		name    string
		summary *codesignal.ProjectSummary
		active  int
		want    string
	}{
		{"no Project summary, which has nothing to disagree with", nil, 3, "active signals: 3,"},
		{"the Project summary counts the same, so nothing disagrees", &codesignal.ProjectSummary{ActiveChanges: 3}, 3, "active signals: 3,"},
		{"the Project summary counts more than the header, which no scan reports, so no negative count is printed", &codesignal.ProjectSummary{ActiveChanges: 2}, 1, "active signals: 1,"},
		{"the header counts more than the Project summary, so the difference is file-local", &codesignal.ProjectSummary{ActiveChanges: 1}, 3, "active signals: 3 (2 file-local, 1 project),"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { expectHeader(t, headerOf(tt.active, tt.summary), tt.want) })
	}
}

func headerOf(active int, summary *codesignal.ProjectSummary) string {
	return ReportText(&codesignal.Report{
		Scope:          codesignal.Scope{AppliedScope: "production"},
		Summary:        codesignal.Summary{FilesAnalyzed: 1, ActiveSignals: active},
		ProjectSummary: summary,
	})
}

func expectHeader(t *testing.T, got, want string) {
	t.Helper()
	if !strings.Contains(got, want) {
		t.Errorf("header should contain %q; got:\n%s", want, got)
	}
}
