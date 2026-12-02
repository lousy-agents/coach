package projectmodel

import (
	"strings"

	"github.com/lousy-agents/coach/pkg/domain"
)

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

// TypeScriptNoRouteSources is whether diagnostics say the reachability walk entered no route handler.
func TypeScriptNoRouteSources(diagnostics []Diagnostic) bool {
	return domain.CountDiagnostics(diagnostics, func(d Diagnostic) bool { return d.Code == domain.DiagTSNoRouteSources }) > 0
}

// TypeScriptFrameworkTypesCauses returns diagnostics with the DiagTSFrameworkTypesUnavailable causes kept once per
// package, and DiagTSNoRouteSources kept, when a layer-bypass search was requested, and both dropped otherwise: each speaks
// only of that search. The sidecar raises the framework-types cause once per tsconfig project that imports the package.
func TypeScriptFrameworkTypesCauses(diagnostics []Diagnostic, bypassRequested bool) []Diagnostic {
	filter := frameworkTypesCauseFilter{bypassRequested: bypassRequested, seen: map[string]bool{}}
	kept := make([]Diagnostic, 0, len(diagnostics))
	for _, d := range diagnostics {
		if filter.keep(d) {
			kept = append(kept, d)
		}
	}
	return kept
}

type frameworkTypesCauseFilter struct {
	bypassRequested bool
	seen            map[string]bool
}

func (f frameworkTypesCauseFilter) keep(d Diagnostic) bool {
	if d.Code == domain.DiagTSNoRouteSources {
		return f.bypassRequested
	}
	if d.Code != DiagTSFrameworkTypesUnavailable {
		return true
	}
	pkg := frameworkOfCause(d.Message)
	if !f.bypassRequested || f.seen[pkg] {
		return false
	}
	f.seen[pkg] = true
	return true
}

// frameworkOfCause is the package a DiagTSFrameworkTypesUnavailable message names. The message also names the file that
// imported it, which differs between the tsconfig projects that raise it, so one cause is kept per package.
func frameworkOfCause(message string) string {
	pkg, _, _ := strings.Cut(strings.TrimPrefix(message, "types for "), " ")
	return pkg
}
