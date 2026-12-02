package render

import (
	"fmt"
	"strings"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

// renderRelatedLines prints a `related:` line for each distinct place a signal covers. Two calls on one line are
// one place to jump to; the JSON report keeps every location.
func renderRelatedLines(b *strings.Builder, signal codesignal.Signal) {
	var previous string
	for _, location := range signal.RelatedLocations {
		place := fmt.Sprintf("%s:%d", location.Path, location.Location.StartRow+1)
		if place != previous {
			fmt.Fprintf(b, "related: %s:%d\n", terminalText(location.Path), location.Location.StartRow+1)
		}
		previous = place
	}
}
