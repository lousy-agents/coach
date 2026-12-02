package render

import "github.com/lousy-agents/coach/pkg/codesignal"

// The TypeScript layer-bypass search follows direct calls from a route handler's own body and no further, on every scan
// with a required_layer (#1136). These helpers say so wherever a reader could take "no bypass" for more than that.

const bypassBoundClause = "checks only calls in the handler's own body"

const bypassNotSearchedClause = "calls through helper functions were not searched"

// bypassVerdictClause is what a clean verdict adds: no direct bypass was found, which is all a search bounded to the
// handler's own body can say.
func bypassVerdictClause(report *codesignal.Report) string {
	if !noDirectBypassFound(report) {
		return ""
	}
	return "no direct layer bypass found (calls through helper functions are not searched)"
}

const localCallGapCode = "ts_reachability_local_call_not_followed_gap"

func leftHelperCallsUnfollowed(report *codesignal.Report) bool {
	return report.ProjectCoverage != nil && hasCoverageDiagnostic(report.ProjectCoverage, localCallGapCode)
}

// bypassBoundLine is the one line the first screen carries whenever a bypass search ran, even one cut short: what it covers,
// what the bound left unsearched when a call was left unfollowed, and no direct bypass found only where the search backs it.
func bypassBoundLine(report *codesignal.Report) string {
	if !bypassSearchRan(report) {
		return ""
	}
	line := "  layer bypass: " + bypassBoundClause
	if bypassBounded(report) || leftHelperCallsUnfollowed(report) {
		line += "; " + bypassNotSearchedClause
	}
	for _, clause := range []string{unsearchedHandlersClause(report), dynamicImportCallsClause(report), routeOptionsSpreadClause(report)} {
		if clause != "" {
			line += "; " + clause
		}
	}
	if noDirectBypassFound(report) && routeOptionsSpreadClause(report) == "" {
		line += "; no direct bypass found"
	}
	return line
}
