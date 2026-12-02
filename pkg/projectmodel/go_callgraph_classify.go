package projectmodel

import (
	"fmt"
	"go/token"
	"go/types"
	"path/filepath"
	"slices"
	"strings"

	"golang.org/x/tools/go/ssa"
)

// callSiteDiagnosticCounts maps each call-site diagnostic code classifyCallSite
// can emit to the Coverage.Counts key BuildGoCallGraph increments for it.
var callSiteDiagnosticCounts = map[string]string{
	DiagCallUnresolvedInterface:             "unresolved_interface",
	DiagCallUnresolvedFunctionValue:         "unresolved_function_value",
	DiagCallUnresolvedReflection:            "unresolved_reflection",
	DiagCallUnresolvedFrameworkRegistration: "unresolved_framework_registration",
	DiagCallUnresolvedSyntheticWrapper:      "unresolved_synthetic_wrapper",
}

// callSiteClassification is the result of classifying one ssa.CallInstruction:
// the CallFacts it resolves to plus zero or more coverage diagnostics. A call
// contributes one CallFact per declared function calleeResolver finds for
// it. An interface call with no implementation, an unresolved function value,
// and a reflection dispatch each contribute exactly one diagnostic and no
// CallFact; a call reaching a wrapper whose target cannot be followed
// contributes one diagnostic naming the wrappers; a resolved call to a
// frameworkRegistrationCallees entry contributes its CallFact plus zero or
// more diagnostics, one per handler-typed argument.
type callSiteClassification struct {
	Facts          []CallFact
	Diagnostics    []Diagnostic
	InterfaceSinks []interfaceSink
}

// classifyCallSite resolves site's callee within fn and reports the
// resulting CallFacts and/or diagnostics. It touches no shared call-graph
// state -- BuildGoCallGraph merges the result into its own
// callFacts/counts/diagnostics.
func classifyCallSite(fn *ssa.Function, site ssa.CallInstruction, tempDir string, httpHandlerIface *types.Interface, callees *calleeResolver) callSiteClassification {
	sitePath := relCallSitePath(tempDir, fn.Prog.Fset.Position(site.Pos()))
	common := site.Common()

	var resolved resolvedCallees
	if common.IsInvoke() {
		resolved = callees.interfaceCall(common)
	} else {
		// go/ssa gives a builtin such as len no static callee, yet it has no body to follow and reaches no sink.
		if _, builtin := common.Value.(*ssa.Builtin); builtin {
			return callSiteClassification{}
		}
		callee := common.StaticCallee()
		if callee == nil {
			return callSiteClassification{Diagnostics: []Diagnostic{{Code: DiagCallUnresolvedFunctionValue, Path: sitePath}}}
		}
		if isReflectDynamicCall(callee) {
			return callSiteClassification{Diagnostics: []Diagnostic{{Code: DiagCallUnresolvedReflection, Path: sitePath}}}
		}
		resolved = callees.staticCall(callee)
	}

	return classifyResolved(graphNodeID(fn), resolved, sitePath, func(target *ssa.Function) []Diagnostic {
		return frameworkRegistrationDiagnostics(target, common, sitePath, httpHandlerIface)
	})
}

// classifyResolved turns what a call from the node from resolved to into CallFacts and diagnostics: a call that
// reaches nothing, no wrapper and no bound is an interface call with no implementation, a bound adds nothing (the
// report states it once), and the wrappers it could not follow are one diagnostic naming them all.
func classifyResolved(from string, resolved resolvedCallees, sitePath string, registration func(target *ssa.Function) []Diagnostic) callSiteClassification {
	if len(resolved.targets) == 0 && len(resolved.unresolved) == 0 && len(resolved.interfaceSinks) == 0 && !resolved.bounded {
		return callSiteClassification{Diagnostics: []Diagnostic{{Code: DiagCallUnresolvedInterface, Path: sitePath}}}
	}
	result := callSiteClassification{Facts: interfaceSinkFacts(from, resolved.interfaceSinks), InterfaceSinks: resolved.interfaceSinks}
	for _, target := range resolved.targets {
		result.Facts = append(result.Facts, CallFact{From: from, To: graphNodeID(target)})
		result.Diagnostics = append(result.Diagnostics, registration(target)...)
	}
	if len(resolved.unresolved) > 0 {
		result.Diagnostics = append(result.Diagnostics, unresolvedWrapperDiagnostic(resolved.unresolved, sitePath))
	}
	return result
}

// isReflectDynamicCall reports whether fn is reflect.Value.Call or
// reflect.Value.CallSlice: SSA resolves both as ordinary static method
// calls (reflect.Value is a concrete type), but the function they actually
// invoke is chosen at runtime and is invisible to static analysis.
func isReflectDynamicCall(fn *ssa.Function) bool {
	if fn.Pkg == nil || fn.Pkg.Pkg.Path() != "reflect" {
		return false
	}
	switch fn.Name() {
	case "Call", "CallSlice":
		return true
	default:
		return false
	}
}

func unresolvedWrapperDiagnostic(wrappers []string, sitePath string) Diagnostic {
	slices.Sort(wrappers)
	return Diagnostic{
		Code:    DiagCallUnresolvedSyntheticWrapper,
		Path:    sitePath,
		Message: fmt.Sprintf("a call reaches the compiler-generated wrapper %s, whose target method has no function to follow because its package is outside the program, so the route through it is not followed", strings.Join(wrappers, ", ")),
	}
}

func relCallSitePath(tempDir string, pos token.Position) string {
	if pos.Filename == "" {
		return ""
	}
	rel, err := filepath.Rel(tempDir, pos.Filename)
	if err != nil {
		return ""
	}
	return fmt.Sprintf("%s:%d", filepath.ToSlash(rel), pos.Line)
}

// unresolvedCallSiteCount sums the five classifyCallSite unresolved-site
// Coverage.Counts keys so reachability and layer-bypass stay in lockstep
// when a new class is added.
func unresolvedCallSiteCount(counts map[string]int) int {
	return counts["unresolved_interface"] +
		counts["unresolved_function_value"] +
		counts["unresolved_reflection"] +
		counts["unresolved_framework_registration"] +
		counts["unresolved_synthetic_wrapper"]
}
