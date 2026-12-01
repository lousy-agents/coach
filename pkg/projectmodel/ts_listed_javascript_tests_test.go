package projectmodel

import (
	"reflect"
	"strings"
	"testing"
)

func TestOnlyAFileNamedLikeATestIsLeftOutAndNoted(t *testing.T) {
	raw := []RootScope{
		{Root: "a", ListedJavaScriptPaths: []string{"a/x.test.js", "a/y.js", "a/.gen/z.test.js", "a/__tests__/w.mjs"}},
		{Root: "b", ListedJavaScriptPaths: []string{"b/x.spec.cjs", "a/x.test.js"}},
	}
	production := sourceScope{hides: isTypeScriptSkippedDirectory}

	if got := listedJavaScriptTestSources(raw, production); got != 3 {
		t.Errorf("production leaves out %d test files, want 3: a/x.test.js (once), a/__tests__/w.mjs and b/x.spec.cjs; the one under a dot directory is hidden", got)
	}
	all := sourceScope{hides: isTypeScriptSkippedDirectory, includesTests: true}
	if got := listedJavaScriptTestSources(raw, all); got != 0 {
		t.Errorf("--scope all leaves out %d test files, want 0: they are counted as any listed JavaScript is", got)
	}
}

func TestTheListedJavaScriptTestNoteStatesTheCountAndOnlyWhenThereIsOne(t *testing.T) {
	if note := listedJavaScriptTestNote(0); note != nil {
		t.Errorf("no test file, no note: %+v", note)
	}
	one := listedJavaScriptTestNote(1)
	many := listedJavaScriptTestNote(3)
	two := listedJavaScriptTestNote(2)
	if one == nil || one.Code != DiagTestSourcesListedNotAnalysed || !strings.Contains(one.Message, "1 JavaScript test file that a tsconfig.json lists,") {
		t.Errorf("the note for one: %+v", one)
	}
	if two == nil || !strings.Contains(two.Message, "2 JavaScript test files that a tsconfig.json lists,") {
		t.Errorf("the note for two: %+v", two)
	}
	if many == nil || !strings.Contains(many.Message, "3 JavaScript test files that a tsconfig.json lists,") {
		t.Errorf("the note for three: %+v", many)
	}
}

func TestTheOutcomeOfListedJavaScriptIncludesTheNoteWithoutMakingTheModelIncomplete(t *testing.T) {
	raw := []RootScope{{Root: ".", ListedJavaScriptPaths: []string{"src/x.test.js"}}}
	rules := sourceScope{hides: isTypeScriptSkippedDirectory}
	counts := map[string]int{"files_seen": 2}

	outcome := listedJavaScriptOutcomeOf(raw, firstPartyListedJavaScript(raw, rules), counts, rules)

	if outcome.incomplete {
		t.Errorf("a lone test file must not make the model incomplete: %+v", outcome)
	}
	if len(outcome.diagnostics) != 1 || outcome.diagnostics[0].Code != DiagTestSourcesListedNotAnalysed {
		t.Errorf("want the note alone: %+v", outcome.diagnostics)
	}
	if !reflect.DeepEqual(outcome.counts, map[string]int{"files_seen": 2, "test_sources_listed_not_analysed": 1}) {
		t.Errorf("counts %v", outcome.counts)
	}
	if !reflect.DeepEqual(counts, map[string]int{"files_seen": 2}) {
		t.Errorf("the response's counts were changed: %v", counts)
	}
}
