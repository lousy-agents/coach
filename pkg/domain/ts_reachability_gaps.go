package domain

import "strings"

// The TypeScript sidecar raises two diagnostics under ts_reachability_dynamic_import_gap, told apart only by their message:
// js/semantics/src/project-sidecar/reachability-routes.ts raises one when a route handler is itself resolved through a
// dynamic import (the handler is never entered), and reachability-gaps.ts raises the other for a call inside a handler the
// walk did enter. ts_reachability_unresolved_handler_gap is raised when a handler does not resolve to a named function.
// ts_reachability_standard_library_gap is raised once per run when the checker has no standard library and a registration's
// handler could not be judged for want of it.

// DiagTSNoRouteSources is raised once per run whose reachability walk entered no route handler, so a layer-bypass search
// over it searched nothing. It mirrors js/semantics/src/project-sidecar/reachability-registry.ts's NO_ROUTE_SOURCES.
const DiagTSNoRouteSources = "ts_reachability_no_route_sources"

const (
	// DiagTSFrameworkTypesUnavailable is raised once per route or sink framework package the program imports without its
	// types resolving. It mirrors js/semantics/src/project-sidecar/reachability-registry.ts's FRAMEWORK_TYPES_UNAVAILABLE.
	DiagTSFrameworkTypesUnavailable = "ts_reachability_framework_types_unavailable"

	TSGapUnresolvedHandler = "ts_reachability_unresolved_handler_gap"
	TSGapStandardLibrary   = "ts_reachability_standard_library_gap"
	TSGapDynamicImport     = "ts_reachability_dynamic_import_gap"
	// TSGapUntracedRouteReceiver is raised for a call in a file importing express that has a route registration's shape (a
	// route method or use, a route path or a string the scan cannot read, a function passed after it) on a receiver the
	// types do not trace.
	TSGapUntracedRouteReceiver = "ts_reachability_untraced_route_receiver_gap"
	// TSGapUnreadRoutePath is raised for a route registration on a receiver the types trace, in a file importing express or
	// on a method express's declarations give, whose path is a value the scan cannot read, so it cannot tell the call from a
	// cache read with a loader.
	TSGapUnreadRoutePath = "ts_reachability_unread_route_path_gap"
	// TSGapSpecifierHopCap is raised for a call with a route registration's shape on a receiver whose binding comes through more
	// first-party re-exports than the search follows to find out whether it is an Express application.
	TSGapSpecifierHopCap = "ts_reachability_specifier_hop_cap_gap"
	// TSGapUnmatchedSinkCall is raised for a resolved call that names a registry sink method on a value of the sink class's
	// type, whose declaration the registry does not match, as a generated Prisma client's delegate methods are not.
	TSGapUnmatchedSinkCall   = "ts_reachability_unmatched_sink_call_gap"
	TSGapLocalCall           = "ts_reachability_local_call_not_followed_gap"
	TSGapUnestablishedImport = "ts_reachability_unestablished_import_gap"

	tsHandlerDynamicImportMessagePrefix = "route handler is resolved through a dynamic import"
)

// IsUnenteredHandlerGap is whether d says a route handler's body was never entered by the depth-1 walk.
func IsUnenteredHandlerGap(d Diagnostic) bool {
	return d.Code == TSGapUnresolvedHandler ||
		d.Code == TSGapStandardLibrary ||
		(d.Code == TSGapDynamicImport && strings.HasPrefix(d.Message, tsHandlerDynamicImportMessagePrefix))
}

// IsUnestablishedImportGap is whether d says a static import in the code searched for a route handler names no file in the
// snapshot and no module the project establishes outside it, so the search never read what it loads.
func IsUnestablishedImportGap(d Diagnostic) bool {
	return d.Code == TSGapUnestablishedImport
}

// IsDynamicImportCallGap is whether d says a call inside a handler the walk entered goes through a dynamic import.
func IsDynamicImportCallGap(d Diagnostic) bool {
	return d.Code == TSGapDynamicImport && !IsUnenteredHandlerGap(d)
}

// CountDiagnostics is how many of diagnostics satisfy match.
func CountDiagnostics(diagnostics []Diagnostic, match func(Diagnostic) bool) int {
	count := 0
	for _, d := range diagnostics {
		if match(d) {
			count++
		}
	}
	return count
}

// IsUntracedRouteGap is whether d says a route-shaped call on a receiver the search could not trace went unsearched, whether
// its types and imports did not reach an Express application or its imports were followed past the hop cap.
func IsUntracedRouteGap(d Diagnostic) bool {
	return d.Code == TSGapUntracedRouteReceiver || d.Code == TSGapSpecifierHopCap
}

// IsUnreadRoutePathGap is whether d says a typed route registration went unsearched because its path could not be read.
func IsUnreadRoutePathGap(d Diagnostic) bool {
	return d.Code == TSGapUnreadRoutePath
}

// IsUnmatchedSinkCallGap is whether d says a call that looks like a data-layer sink was not searched as one.
func IsUnmatchedSinkCallGap(d Diagnostic) bool {
	return d.Code == TSGapUnmatchedSinkCall
}
