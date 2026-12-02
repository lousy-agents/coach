package render

import (
	"fmt"

	"github.com/lousy-agents/coach/pkg/codesignal"
	"github.com/lousy-agents/coach/pkg/domain"
)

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

// unsearchedHandlersClause counts the route handlers whose bodies the search never entered. The analyzer raises one diagnostic
// per source line, so two registrations on a line are one diagnostic: the count is a floor, and is worded as one.
func unsearchedHandlersClause(report *codesignal.Report) string {
	if report.ProjectCoverage == nil {
		return ""
	}
	switch count := domain.CountDiagnostics(report.ProjectCoverage.Diagnostics, domain.IsUnenteredHandlerGap); count {
	case 0:
		return ""
	case 1:
		return "at least 1 route handler was not searched (the search does not enter it)"
	default:
		return fmt.Sprintf("at least %d route handlers were not searched (the search does not enter them)", count)
	}
}

// dynamicImportCallsClause counts the calls, inside handlers the search did enter, that go through a dynamic import and were
// not followed, a floor for the same reason. It is not the handlers' count: those handlers were searched as far as their own body.
func dynamicImportCallsClause(report *codesignal.Report) string {
	if report.ProjectCoverage == nil {
		return ""
	}
	switch count := domain.CountDiagnostics(report.ProjectCoverage.Diagnostics, domain.IsDynamicImportCallGap); count {
	case 0:
		return ""
	case 1:
		return "at least 1 call through a dynamic import was not followed"
	default:
		return fmt.Sprintf("at least %d calls through dynamic imports were not followed", count)
	}
}

// routeOptionsSpreadClause counts the registrations whose route options held a spread the search could not read. The analyzer
// raises one diagnostic per source line, so the count is a floor.
func routeOptionsSpreadClause(report *codesignal.Report) string {
	if report.ProjectCoverage == nil {
		return ""
	}
	switch count := domain.CountDiagnostics(report.ProjectCoverage.Diagnostics, domain.IsRouteOptionsSpreadGap); count {
	case 0:
		return ""
	case 1:
		return "at least 1 call's route options were not followed (a spread in them cannot be read)"
	default:
		return fmt.Sprintf("at least %d calls' route options were not followed (a spread in them cannot be read)", count)
	}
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
