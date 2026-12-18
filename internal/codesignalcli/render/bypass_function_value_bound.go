package render

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/lousy-agents/coach/pkg/domain"
)

// functionValueBounds are the calls through a function value that a handler reaches on the layer-bypass search graph,
// and the calls there that hand a function reaching a sink to code outside the roots. The search does not follow them,
// so a clean result is bounded by them rather than an all-clear (#1208, #1232).
func functionValueBounds(coverage *domain.Coverage) []domain.Diagnostic {
	var bounds []domain.Diagnostic
	for _, diagnostic := range coverage.Diagnostics {
		if diagnostic.Code == domain.DiagLayerBypassFunctionValueNotFollowed || diagnostic.Code == domain.DiagLayerBypassFunctionValuePassedNotFollowed {
			bounds = append(bounds, diagnostic)
		}
	}
	return bounds
}

// headState is what the first screen calls a head whose coverage is complete: bounded when the search left a call
// through a function value unfollowed, so the reader does not take a clean layer-bypass result for an all-clear.
func headState(bounds []domain.Diagnostic) string {
	if len(bounds) > 0 {
		return "bounded"
	}
	return "complete"
}

func writeFunctionValueBound(b *strings.Builder, bounds []domain.Diagnostic) {
	if len(bounds) == 0 {
		return
	}
	called, passed := splitFunctionValueBounds(bounds)
	switch len(called) {
	case 0:
	case 1:
		b.WriteString("  layer bypass: 1 call through a function value that a handler reaches was not followed, so a bypass through it is not ruled out\n")
	default:
		fmt.Fprintf(b, "  layer bypass: %d calls through a function value that a handler reaches were not followed, so a bypass through them is not ruled out\n", len(called))
	}
	switch len(passed) {
	case 0:
	case 1:
		b.WriteString("  layer bypass: 1 call that hands a function value to code outside the roots, where the function can reach a sink, was not followed, so a bypass through it is not ruled out\n")
	default:
		fmt.Fprintf(b, "  layer bypass: %d calls that hand a function value to code outside the roots, where the function can reach a sink, were not followed, so a bypass through them is not ruled out\n", len(passed))
	}
	ordered := slices.Concat(called, passed)
	for _, bound := range ordered[:min(len(ordered), maxFirstScreenCauses)] {
		fmt.Fprintf(b, "  not followed: %s, %s\n", cmp.Or(bound.Path, "a call with no source position"), boundDetail(bound))
	}
	if more := len(bounds) - maxFirstScreenCauses; more > 0 {
		fmt.Fprintf(b, "  and %d more, listed under Project coverage below\n", more)
	}
}

func splitFunctionValueBounds(bounds []domain.Diagnostic) (called, passed []domain.Diagnostic) {
	for _, bound := range bounds {
		if bound.Code == domain.DiagLayerBypassFunctionValuePassedNotFollowed {
			passed = append(passed, bound)
		} else {
			called = append(called, bound)
		}
	}
	return called, passed
}

// boundDetail is the part of a bound's message that names the function and the handler, after the words the summary
// line already says for that kind of bound.
func boundDetail(bound domain.Diagnostic) string {
	if bound.Code == domain.DiagLayerBypassFunctionValuePassedNotFollowed {
		return strings.TrimPrefix(bound.Message, "a call that hands a function value to code outside the roots ")
	}
	return strings.TrimPrefix(bound.Message, "a call through a function value ")
}
