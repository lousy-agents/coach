package render

import (
	"fmt"
	"strings"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

func renderToolVersionLine(b *strings.Builder, report *codesignal.Report) {
	if report.Scope.ToolVersion == "" {
		return
	}
	fmt.Fprintf(b, "coach %s\n", terminalText(report.Scope.ToolVersion))
}
