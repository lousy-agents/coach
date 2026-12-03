package projectmodel

import (
	"context"
	"go/types"
)

// findGoReachabilitySourcesFromLoaded walks loaded's local functions and
// returns every function whose signature is identical to a route handler's:
// the HandlerFunc of net/http, gin or echo (see routeHandlerPackages).
// Source identification needs each function's own signature, which
// CallGraphResult's From/To strings do not carry, so this walk stays
// separate from the call-graph walk rather than growing CallFact.
func findGoReachabilitySourcesFromLoaded(ctx context.Context, loaded *loadedGoSnapshot) ([]string, bool, []Diagnostic) {
	if ctx.Err() != nil {
		return nil, false, []Diagnostic{{Code: DiagReachabilityBudgetExceeded}}
	}

	search := goReachabilitySourceSearch{
		seen:     map[string]bool{},
		complete: loaded.discovery.Complete,
	}
	for _, root := range loaded.roots {
		if search.collectRoot(ctx, loaded, root) {
			break
		}
	}
	return mapKeysSorted(search.seen), search.complete, search.diagnostics
}

type goReachabilitySourceSearch struct {
	seen        map[string]bool
	diagnostics []Diagnostic
	complete    bool
}

func (s *goReachabilitySourceSearch) collectRoot(ctx context.Context, loaded *loadedGoSnapshot, root loadedGoRoot) (stop bool) {
	if ctx.Err() != nil {
		s.complete = false
		s.diagnostics = append(s.diagnostics, Diagnostic{Code: DiagReachabilityBudgetExceeded, Path: root.dir})
		return true
	}
	if root.loadErr != nil {
		s.complete = false
		s.diagnostics = append(s.diagnostics, Diagnostic{Code: DiagReachabilitySourceLoadFailed, Path: root.dir, Message: loadFailureMessage(root.loadErr, loaded.tempDir)})
		return false
	}
	for _, p := range root.pkgs {
		if len(p.Errors) > 0 {
			s.complete = false
		}
	}
	handlerSigs := routeHandlerSignatures(root.prog, root.pkgs)
	if len(handlerSigs) == 0 {
		return false
	}
	for _, fn := range sortedLocalFunctions(root.prog, root.localPkgPaths) {
		if ctx.Err() != nil {
			s.complete = false
			s.diagnostics = append(s.diagnostics, Diagnostic{Code: DiagReachabilityBudgetExceeded, Path: root.dir})
			return true
		}
		if hasRouteHandlerSignature(fn.Signature, handlerSigs) {
			s.seen[graphNodeID(fn)] = true
		}
	}
	return false
}

func hasRouteHandlerSignature(sig *types.Signature, handlerSigs []*types.Signature) bool {
	for _, handlerSig := range handlerSigs {
		if types.Identical(sig, handlerSig) {
			return true
		}
	}
	return false
}
