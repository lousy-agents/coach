package render

import (
	"fmt"

	"github.com/lousy-agents/coach/pkg/codesignal"
	"github.com/lousy-agents/coach/pkg/domain"
)

// untracedRouteCallsClause counts the calls shaped like a route registration on a receiver the search could not trace to express,
// a floor for the same reason. They are not route handlers the search failed to enter, so they are counted apart from those.
func untracedRouteCallsClause(report *codesignal.Report) string {
	if report.ProjectCoverage == nil {
		return ""
	}
	switch count := domain.CountDiagnostics(report.ProjectCoverage.Diagnostics, domain.IsUntracedRouteGap); count {
	case 0:
		return ""
	case 1:
		return "at least 1 route-shaped call on a receiver not traced to express was not searched"
	default:
		return fmt.Sprintf("at least %d route-shaped calls on a receiver not traced to express were not searched", count)
	}
}

// unreadRoutePathsClause counts the typed route registrations whose path the scan could not read, a floor for the same reason.
func unreadRoutePathsClause(report *codesignal.Report) string {
	if report.ProjectCoverage == nil {
		return ""
	}
	switch count := domain.CountDiagnostics(report.ProjectCoverage.Diagnostics, domain.IsUnreadRoutePathGap); count {
	case 0:
		return ""
	case 1:
		return "at least 1 route-shaped call whose path could not be read was not searched"
	default:
		return fmt.Sprintf("at least %d route-shaped calls whose path could not be read were not searched", count)
	}
}

// noRouteHandlerClause says the search entered no route handler, so it searched nothing at all.
func noRouteHandlerClause(report *codesignal.Report) string {
	if report.ProjectCoverage == nil || domain.CountDiagnostics(report.ProjectCoverage.Diagnostics, func(d domain.Diagnostic) bool { return d.Code == domain.DiagTSNoRouteSources }) == 0 {
		return ""
	}
	return "no route handler was entered"
}
