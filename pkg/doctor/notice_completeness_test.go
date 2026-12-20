package doctor

import (
	"reflect"
	"testing"
)

func TestWithCompletenessDerivesCompleteAndCausesFromNotices(t *testing.T) {
	tests := []struct {
		name         string
		notices      []Notice
		wantComplete bool
		wantCauses   []IncompleteCause
	}{
		{
			name:         "no notices leave the run complete",
			notices:      nil,
			wantComplete: true,
			wantCauses:   []IncompleteCause{},
		},
		{
			name:         "notices that do not mark the run incomplete leave it complete",
			notices:      []Notice{{Code: "ignored-agent-file"}, {Code: "symlink-outside-root"}},
			wantComplete: true,
			wantCauses:   []IncompleteCause{},
		},
		{
			name: "incomplete notices are counted per code, sorted by code, and complete notices are left out",
			notices: []Notice{
				{Code: "unreadable-file", Incomplete: true},
				{Code: "limit-reached", Incomplete: true},
				{Code: NoticeCancelled, Incomplete: true},
				{Code: "ignored-agent-file"},
				{Code: NoticeCheckFailed, Incomplete: true},
				{Code: NoticeCancelled, Incomplete: true},
			},
			wantComplete: false,
			wantCauses: []IncompleteCause{
				{Code: NoticeCancelled, Count: 2}, {Code: NoticeCheckFailed, Count: 1},
				{Code: "limit-reached", Count: 1}, {Code: "unreadable-file", Count: 1},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			expectCompletenessEveryTime(t, tt.notices, tt.wantComplete, tt.wantCauses)
		})
	}
}

// expectCompletenessEveryTime derives completeness repeatedly, because map order changes between calls and a missing
// sort would show only in some of them.
func expectCompletenessEveryTime(t *testing.T, notices []Notice, wantComplete bool, wantCauses []IncompleteCause) {
	t.Helper()
	for range 10 {
		expectCompleteness(t, withCompleteness(Report{Notices: notices}), wantComplete, wantCauses)
	}
}

func expectCompleteness(t *testing.T, got Report, wantComplete bool, wantCauses []IncompleteCause) {
	t.Helper()
	if got.Complete != wantComplete {
		t.Errorf("Complete = %v, want %v", got.Complete, wantComplete)
	}
	if !reflect.DeepEqual(got.IncompleteCauses, wantCauses) {
		t.Errorf("IncompleteCauses = %+v, want %+v", got.IncompleteCauses, wantCauses)
	}
}
