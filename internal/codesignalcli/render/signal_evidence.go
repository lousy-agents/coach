package render

import (
	"fmt"
	"sort"
	"strings"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

func renderPathSteps(b *strings.Builder, steps []codesignal.ProjectPathStep) {
	for _, step := range steps {
		fmt.Fprintf(b, "path step: %s", terminalText(step.NodeID))
		if step.DisplayName != "" {
			fmt.Fprintf(b, " (%s)", terminalText(step.DisplayName))
		}
		if step.Resolution != "" {
			fmt.Fprintf(b, ", resolution: %s", terminalText(step.Resolution))
		}
		if step.Confidence != "" {
			fmt.Fprintf(b, ", confidence: %s", step.Confidence)
		}
		b.WriteByte('\n')
		for _, location := range step.SourceLocations {
			fmt.Fprintf(b, "  source: %s:%d\n", terminalText(location.Path), location.Location.StartRow+1)
		}
	}
}

func renderMachineEvidence(b *strings.Builder, evidence map[string]string) {
	if len(evidence) == 0 {
		return
	}
	keys := make([]string, 0, len(evidence))
	for key := range evidence {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		fmt.Fprintf(b, "machine_evidence.%s: %s\n", key, terminalLines(evidence[key], "\n  "))
	}
}
