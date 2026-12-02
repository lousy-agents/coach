package render

import (
	"fmt"

	"github.com/lousy-agents/coach/pkg/codesignal"
	"github.com/lousy-agents/coach/pkg/domain"
)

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

// routeOptionsClause counts the registrations whose route options held a spread, or a hook typed other than literally, that the search did not read. The analyzer
// raises one diagnostic per source line, so the count is a floor.
func routeOptionsClause(report *codesignal.Report) string {
	if report.ProjectCoverage == nil {
		return ""
	}
	switch count := domain.CountDiagnostics(report.ProjectCoverage.Diagnostics, domain.IsRouteOptionsGap); count {
	case 0:
		return ""
	case 1:
		return "at least 1 call's route options were not followed (a spread, or a hook typed other than literally, was not read)"
	default:
		return fmt.Sprintf("at least %d calls' route options were not followed (a spread, or a hook typed other than literally, was not read)", count)
	}
}
