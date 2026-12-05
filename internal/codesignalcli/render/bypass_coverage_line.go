package render

import (
	"strings"

	"github.com/lousy-agents/coach/pkg/codesignal"
	"github.com/lousy-agents/coach/pkg/domain"
)

// writeCompleteCoverageLine says the model is complete, and for a bounded bypass search says "bounded" instead, because
// "complete" would claim a bypass search the depth-1 walk did not make. Either way the bypass line below it states the bound.
func writeCompleteCoverageLine(b *strings.Builder, report *codesignal.Report, bounds []domain.Diagnostic) {
	if bypassBounded(report) || len(bounds) > 0 {
		b.WriteString("project coverage: bounded; the project model is complete\n")
	} else {
		b.WriteString("project coverage: complete\n")
	}
	writeBypassBoundLine(b, report)
}

// headCoverageWord is how the first screen names a head side with no required coverage missing: bounded when its bypass search
// followed only the handler's own body, complete otherwise.
func headCoverageWord(report *codesignal.Report, bounds []domain.Diagnostic) string {
	if bypassBounded(report) {
		return "bounded"
	}
	return headState(bounds)
}

func writeBypassBoundLine(b *strings.Builder, report *codesignal.Report) {
	if line := bypassBoundLine(report); line != "" {
		b.WriteString(line + "\n")
	}
}
