package projectmodel

import "github.com/lousy-agents/coach/pkg/domain"

// listedJavaScriptOutcome is what the JavaScript a project lists adds to a model: the causes and the note, the counts with
// theirs, and whether the model is incomplete.
type listedJavaScriptOutcome struct {
	diagnostics []Diagnostic
	counts      map[string]int
	incomplete  bool
}

// listedJavaScriptOutcomeOf judges the listed JavaScript of raw, the sidecar's root scopes, and of narrowed, the same
// scopes cut to the first-party sources in scope. counts is the response's and is not changed.
func listedJavaScriptOutcomeOf(raw, narrowed []RootScope, counts map[string]int, rules sourceScope) listedJavaScriptOutcome {
	causes := listedJavaScriptDiagnostics(narrowed)
	outcome := listedJavaScriptOutcome{diagnostics: causes, counts: withListedJavaScriptCounts(counts, narrowed), incomplete: len(causes) > 0}
	left := listedJavaScriptTestSources(raw, rules)
	if note := listedJavaScriptTestNote(left); note != nil {
		outcome.diagnostics = append(outcome.diagnostics, *note)
		outcome.counts = withCount(outcome.counts, domain.CountTestSourcesListedNotAnalysed, left)
	}
	return outcome
}

func withCount(counts map[string]int, key string, value int) map[string]int {
	merged := make(map[string]int, len(counts)+1)
	for k, v := range counts {
		merged[k] = v
	}
	merged[key] = value
	return merged
}
