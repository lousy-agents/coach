package render

import (
	"fmt"
	"slices"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

// The TypeScript layer-bypass search follows direct calls from a route handler's own body and no further, on every scan
// with a required_layer (#1136). These helpers say so wherever a reader could take "no bypass" for more than that.

const bypassBoundClause = "checks only calls in the handler's own body"

const bypassNotSearchedClause = "calls through helper functions were not searched"

// bypassVerdictClause is what a clean verdict adds: no direct bypass was found, which is all a search bounded to the
// handler's own body can say, and only where the scoped sentence beside it could be said too.
func bypassVerdictClause(report *codesignal.Report) string {
	if _, searched := searchedRegistrationsToName(report); !searched {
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
	for _, clause := range []string{unsearchedHandlersClause(report), dynamicImportCallsClause(report), untracedRouteCallsClause(report), unreadRoutePathsClause(report), noRouteHandlerClause(report), scopedAllClearClause(report)} {
		if clause != "" {
			line += "; " + clause
		}
	}
	return line
}

const (
	// routeRegistrationsCount is the sidecar's count of every route registration it met, and routeRegistrationsSearchedCount of
	// the ones it entered every handler of and read to the end without meeting a gap.
	routeRegistrationsCount         = "route_registrations"
	routeRegistrationsSearchedCount = "route_registrations_searched"
)

// searchedRegistrationsToName is the number of route registrations a clean search may name, and false wherever no all-clear may
// be said: the search did not run to its end or found a bypass, the rule was never evaluated (a required layer that matches
// nothing searched no registration whatever the count says), none was searched, or a registration was left unsearched because
// that registration is outside what the sentence would name and the gap beside it speaks instead. Both all-clears, the scoped
// sentence and the verdict's, ask this one question, so neither can say more than the other.
func searchedRegistrationsToName(report *codesignal.Report) (int, bool) {
	if !noDirectBypassFound(report) || report.ProjectCoverage == nil || bypassNotEvaluated(report) {
		return 0, false
	}
	counts := report.ProjectCoverage.Counts
	searched := counts[routeRegistrationsSearchedCount]
	if searched <= 0 || searched != counts[routeRegistrationsCount] {
		return 0, false
	}
	return searched, true
}

// scopedAllClearClause is the all-clear a clean search may make, and it says what it searched: every route registration the
// scan met, counted.
func scopedAllClearClause(report *codesignal.Report) string {
	searched, ok := searchedRegistrationsToName(report)
	switch {
	case !ok:
		return ""
	case searched == 1:
		return "no direct bypass found in the 1 route registration searched"
	default:
		return fmt.Sprintf("no direct bypass found in the %d route registrations searched", searched)
	}
}

func bypassNotEvaluated(report *codesignal.Report) bool {
	notEvaluated, _ := projectRuleStates(incompleteCauseDiagnostics(report.ProjectCoverage))
	return slices.Contains(notEvaluated, codesignal.LayerBypassRuleID)
}
