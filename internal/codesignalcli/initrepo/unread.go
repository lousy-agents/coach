package initrepo

import (
	"fmt"

	"github.com/lousy-agents/coach/pkg/projectmodel"
)

const namedGaps = 5

// unread names what an incomplete model left out, a few entries at most.
func unread(coverage projectmodel.Coverage) []string {
	if coverage.Complete {
		return nil
	}
	var gaps []string
	for _, diagnostic := range coverage.Diagnostics {
		gap := diagnostic.Code
		if diagnostic.Path != "" {
			gap = diagnostic.Path + " (" + diagnostic.Code + ")"
		}
		gaps = append(gaps, gap)
	}
	if len(gaps) > namedGaps {
		gaps = append(gaps[:namedGaps], fmt.Sprintf("and %d more", len(gaps)-namedGaps))
	}
	if len(gaps) == 0 {
		return []string{"project analysis coverage is incomplete"}
	}
	return gaps
}
