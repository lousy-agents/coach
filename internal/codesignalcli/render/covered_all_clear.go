package render

import (
	"fmt"
	"strings"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

// renderCoveredAllClear is the verdict of a project scan that found nothing and analyzed every path. It says which project
// files a layer rule was applied to and which none was, so neither the layer-membership line nor a reach clause is needed
// beside it.
func renderCoveredAllClear(b *strings.Builder, report *codesignal.Report) {
	lead := withNotSourceNote(coveredScanLead(report), report)
	bypass := bypassVerdictClause(report)
	if cause := policyVerdictClause(report); cause != "" {
		fmt.Fprintf(b, "%s, but %s.", lead, cause)
		if bypass != "" {
			fmt.Fprintf(b, " Separately, %s.", bypass)
		}
		b.WriteString("\n")
		return
	}
	if bypass != "" {
		lead += "; " + bypass
	}
	fmt.Fprintf(b, "%s.\n", lead)
}
