package render

import (
	"cmp"
	"fmt"
	"strings"

	"github.com/lousy-agents/coach/pkg/domain"
)

// functionValueBounds are the calls through a function value that a handler reaches on the layer-bypass search graph.
// The search does not follow them, so a clean result is bounded by them rather than an all-clear (#1208).
func functionValueBounds(coverage *domain.Coverage) []domain.Diagnostic {
	var bounds []domain.Diagnostic
	for _, diagnostic := range coverage.Diagnostics {
		if diagnostic.Code == domain.DiagLayerBypassFunctionValueNotFollowed {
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
	if len(bounds) == 1 {
		b.WriteString("  layer bypass: 1 call through a function value that a handler reaches was not followed, so a bypass through it is not ruled out\n")
	} else {
		fmt.Fprintf(b, "  layer bypass: %d calls through a function value that a handler reaches were not followed, so a bypass through them is not ruled out\n", len(bounds))
	}
	for _, bound := range bounds[:min(len(bounds), maxFirstScreenCauses)] {
		fmt.Fprintf(b, "  not followed: %s, %s\n", cmp.Or(bound.Path, "a call with no source position"), strings.TrimPrefix(bound.Message, "a call through a function value "))
	}
	if more := len(bounds) - maxFirstScreenCauses; more > 0 {
		fmt.Fprintf(b, "  and %d more, listed under Project coverage below\n", more)
	}
}
