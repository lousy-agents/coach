package domain

import "strings"

// The TypeScript sidecar raises two diagnostics under ts_reachability_dynamic_import_gap, told apart only by their message:
// js/semantics/src/project-sidecar/reachability-routes.ts raises one when a route handler is itself resolved through a
// dynamic import (the handler is never entered), and reachability-gaps.ts raises the other for a call inside a handler the
// walk did enter. ts_reachability_unresolved_handler_gap is raised when a handler does not resolve to a named function.
const (
	TSGapUnresolvedHandler = "ts_reachability_unresolved_handler_gap"
	TSGapDynamicImport     = "ts_reachability_dynamic_import_gap"
	TSGapLocalCall         = "ts_reachability_local_call_not_followed_gap"
	TSGapUnresolvedType    = "ts_reachability_unresolved_type_gap"

	tsHandlerDynamicImportMessagePrefix = "route handler is resolved through a dynamic import"
	tsUnestablishedImportMessagePrefix  = "a static import of "
)

// IsUnenteredHandlerGap is whether d says a route handler's body was never entered by the depth-1 walk.
func IsUnenteredHandlerGap(d Diagnostic) bool {
	return d.Code == TSGapUnresolvedHandler ||
		(d.Code == TSGapDynamicImport && strings.HasPrefix(d.Message, tsHandlerDynamicImportMessagePrefix))
}

// IsUnestablishedImportGap is whether d says a static import in the code searched for a route handler names no file in the
// snapshot and no module the project establishes outside it, so the search never read what it loads. It is raised under the
// unresolved-type code and told apart from a call through an unresolved import by its message, as the dynamic-import gaps are.
func IsUnestablishedImportGap(d Diagnostic) bool {
	return d.Code == TSGapUnresolvedType && strings.HasPrefix(d.Message, tsUnestablishedImportMessagePrefix)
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
