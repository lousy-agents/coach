package render

import (
	"strings"
	"testing"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

func TestToolVersionLine(t *testing.T) {
	tests := []struct {
		name    string
		version string
		want    string
	}{
		{"an unset version prints no line", "", ""},
		{"a release version is printed as is", "v1.2.3", "coach v1.2.3\n"},
		{"a control character in the version is shown escaped, not sent to the terminal", "v1\x1b[31m", `coach "v1\x1b[31m"` + "\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var b strings.Builder
			renderToolVersionLine(&b, &codesignal.Report{Scope: codesignal.Scope{ToolVersion: tt.version}})
			if got := b.String(); got != tt.want {
				t.Errorf("line = %q, want %q", got, tt.want)
			}
		})
	}
}
