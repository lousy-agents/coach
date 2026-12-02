package projectmodel

import (
	"sort"

	"golang.org/x/tools/go/ssa"
	"golang.org/x/tools/go/ssa/ssautil"
)

// sortedLocalFunctions returns every function with a body (fn.Blocks != nil) written in a package in localPkgPaths,
// sorted by RelString(nil) so budget truncation cuts the same trailing set on every call regardless of ssa/go-types'
// internal map iteration order. The program is built with ssa.InstantiateGenerics, which builds a generic function's
// body once per instantiation and not for the generic function itself, so the instantiations are what is returned for
// generic code.
func sortedLocalFunctions(prog *ssa.Program, localPkgPaths map[string]bool) []*ssa.Function {
	all := ssautil.AllFunctions(prog)
	out := make([]*ssa.Function, 0, len(all))
	for fn := range all {
		if fn.Blocks == nil {
			continue
		}
		if !localPkgPaths[writtenPackagePath(fn)] {
			continue
		}
		out = append(out, fn)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].RelString(nil) < out[j].RelString(nil) })
	return out
}

// graphNodeID is the call-graph identity of fn: the RelString(nil) of the function as written, so every instantiation of
// a generic function is one node, named and positioned by its declaration.
func graphNodeID(fn *ssa.Function) string {
	if origin := fn.Origin(); origin != nil {
		return origin.RelString(nil)
	}
	return fn.RelString(nil)
}

// writtenPackagePath is the path of the package fn was written in, or "" for a compiler-generated function written in
// none.
func writtenPackagePath(fn *ssa.Function) string {
	if origin := fn.Origin(); origin != nil {
		fn = origin
	}
	if fn.Pkg == nil {
		return ""
	}
	return fn.Pkg.Pkg.Path()
}
