package domain

import "strings"

// The TypeScript sidecar raises two diagnostics under ts_reachability_dynamic_import_gap, told apart only by their message:
// js/semantics/src/project-sidecar/reachability-routes.ts raises one when a route handler is itself resolved through a
// dynamic import (the handler is never entered), and reachability-gaps.ts raises the other for a call inside a handler the
// walk did enter. ts_reachability_unresolved_handler_gap is raised when a handler does not resolve to a named function.
// ts_reachability_standard_library_gap is raised once per run when the checker has no standard library and a registration's
// handler could not be judged for want of it.
const (
	TSGapUnresolvedHandler = "ts_reachability_unresolved_handler_gap"
	TSGapStandardLibrary   = "ts_reachability_standard_library_gap"
	TSGapDynamicImport     = "ts_reachability_dynamic_import_gap"
	TSGapLocalCall         = "ts_reachability_local_call_not_followed_gap"

	tsHandlerDynamicImportMessagePrefix = "route handler is resolved through a dynamic import"
)

// IsUnenteredHandlerGap is whether d says a route handler's body was never entered by the depth-1 walk.
func IsUnenteredHandlerGap(d Diagnostic) bool {
	return d.Code == TSGapUnresolvedHandler ||
		d.Code == TSGapStandardLibrary ||
		(d.Code == TSGapDynamicImport && strings.HasPrefix(d.Message, tsHandlerDynamicImportMessagePrefix))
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
