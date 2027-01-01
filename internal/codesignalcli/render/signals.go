package render

import (
	"fmt"
	"strings"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

func renderSignal(b *strings.Builder, signal codesignal.Signal, appliedScope string) {
	fmt.Fprintf(b, "rule_id: %s\n", signal.RuleID)
	fmt.Fprintf(b, "severity: %s\n", signal.Severity)
	fmt.Fprintf(b, "path: %s\n", terminalText(signal.Path))
	if signal.Subject != "" {
		fmt.Fprintf(b, "subject: %s\n", terminalText(signal.Subject))
	}
	fmt.Fprintf(b, "line: %d\n", signal.Location.StartRow+1)
	fmt.Fprintf(b, "lifecycle: %s\n", signal.Lifecycle)
	if signal.SourceScope != "unknown" && signal.SourceScope != appliedScope {
		fmt.Fprintf(b, "source_scope: %s\n", signal.SourceScope)
	}
	fmt.Fprintf(b, "changed: %t\n", signal.Changed)
	fmt.Fprintf(b, "evidence: %s\n", terminalLines(signal.Evidence, "\n  "))
	renderMachineEvidence(b, signal.MachineEvidence)
	fmt.Fprintf(b, "why it matters: %s\n", terminalLines(signal.WhyItMatters, "\n  "))
	fmt.Fprintf(b, "recommendation: %s\n", terminalLines(signal.Recommendation, "\n  "))
	renderRelatedLines(b, signal)
}

func renderFileLocalSignals(b *strings.Builder, signals []codesignal.Signal, projectSignalIDs map[string]struct{}, appliedScope string) bool {
	rendered := false
	for _, signal := range signals {
		if _, isProject := projectSignalIDs[signal.ID]; isProject {
			continue
		}
		if rendered {
			b.WriteString("\n")
		}
		renderSignal(b, signal, appliedScope)
		rendered = true
	}
	return rendered
}
