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
		line := fmt.Sprintf("related: %s:%d\n", location.Path, location.Location.StartRow+1)
		if line != previous {
			b.WriteString(line)
		}
		previous = line
	}
}
