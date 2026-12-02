package render

import (
	"fmt"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

const coveredScanLeadWithoutCount = "Complete scan: no findings in files inside declared layers"

// coveredScanLead names the population the all-clear covers. Without a
// layer-membership count it cannot state a number, and says so rather than
// guessing one.
func coveredScanLead(report *codesignal.Report) string {
	membership := report.LayerMembership
	if membership == nil {
		return coveredScanLeadWithoutCount
	}
	covered := membership.Head.AnalyzedFiles - membership.Head.FilesOutsideLayers
	noun := "files"
	if covered == 1 {
		noun = "file"
	}
	return fmt.Sprintf("Complete scan: no findings in the %d project %s inside declared layers", covered, noun)
}
