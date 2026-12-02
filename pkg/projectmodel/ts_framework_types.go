package projectmodel

import "github.com/lousy-agents/coach/pkg/domain"

// DiagTSFrameworkTypesUnavailable: the program imports a package the reachability registry knows as a route or sink
// framework, and that package's types did not resolve, so the search could recognise none of its routes or sinks.
const DiagTSFrameworkTypesUnavailable = domain.DiagTSFrameworkTypesUnavailable

// TypeScriptFrameworkTypesUnavailable is whether diagnostics hold a DiagTSFrameworkTypesUnavailable cause.
func TypeScriptFrameworkTypesUnavailable(diagnostics []Diagnostic) bool {
	for _, d := range diagnostics {
		if d.Code == DiagTSFrameworkTypesUnavailable {
			return true
		}
	}
	return false
}

// TypeScriptFrameworkTypesCauses returns diagnostics with the DiagTSFrameworkTypesUnavailable causes kept once per
// message when a layer-bypass search was requested, and dropped otherwise: the cause speaks only of that search, and the
// sidecar raises it once per tsconfig project that imports the package.
func TypeScriptFrameworkTypesCauses(diagnostics []Diagnostic, bypassRequested bool) []Diagnostic {
	kept := make([]Diagnostic, 0, len(diagnostics))
	seen := map[string]bool{}
	for _, d := range diagnostics {
		if d.Code == DiagTSFrameworkTypesUnavailable {
			if !bypassRequested || seen[d.Message] {
				continue
			}
			seen[d.Message] = true
		}
		kept = append(kept, d)
	}
	return kept
}
