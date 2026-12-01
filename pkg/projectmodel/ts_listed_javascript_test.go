package projectmodel

import (
	"reflect"
	"strings"
	"testing"
)

func isJavaScriptTestFile(p string) bool { return strings.HasSuffix(p, ".test.js") }

type listedJavaScriptCase struct {
	name          string
	testOnly      func(string) bool
	includesTests bool
	listed        []string
	kept          []string
}

// Only a first-party JavaScript source in scope counts (#1065). Each clause of the filter flips alone: the directories
// tsc skips, the test classifier and the scope.
func TestOnlyAFirstPartyListedJavaScriptSourceInScopeCounts(t *testing.T) {
	cases := []listedJavaScriptCase{
		{"a first-party source", nil, false, []string{"src/a.js"}, []string{"src/a.js"}},
		{"a file under a dot directory is skipped, as tsc skips it", nil, false, []string{".gen/a.js", "src/b.js"}, []string{"src/b.js"}},
		{"a file under node_modules is skipped", nil, false, []string{"node_modules/p/a.js", "src/b.js"}, []string{"src/b.js"}},
		{"a test file under production, when the classifier names it", isJavaScriptTestFile, false, []string{"src/a.test.js", "src/b.js"}, []string{"src/b.js"}},
		{"a test file under all", isJavaScriptTestFile, true, []string{"src/a.test.js", "src/b.js"}, []string{"src/a.test.js", "src/b.js"}},
		{"a test file when nothing is classified a test: the JavaScript naming decides, under production", nil, false, []string{"src/a.test.js"}, nil},
		{"a test file when nothing is classified a test: the JavaScript naming decides, under all", nil, true, []string{"src/a.test.js"}, []string{"src/a.test.js"}},
		{"a spec file of another JavaScript extension under production", nil, false, []string{"src/a.spec.mjs", "src/b.js"}, []string{"src/b.js"}},
		{"a file under __tests__ under production", nil, false, []string{"src/__tests__/a.js", "src/b.js"}, []string{"src/b.js"}},
		{"a file under __mocks__ under production", nil, false, []string{"src/__mocks__/a.cjs", "src/b.js"}, []string{"src/b.js"}},
		{"a file whose name only contains the word test", nil, false, []string{"src/latest.js", "src/test.js", "src/attest.mjs"}, []string{"src/latest.js", "src/test.js", "src/attest.mjs"}},
	}
	for _, c := range cases {
		t.Run(c.name, c.check)
	}
}

func (c listedJavaScriptCase) check(t *testing.T) {
	rules := sourceScope{testOnly: c.testOnly, includesTests: c.includesTests, hides: isTypeScriptSkippedDirectory}
	in := []RootScope{{Root: ".", ListedJavaScriptPaths: c.listed}}

	got := firstPartyListedJavaScript(in, rules)[0].ListedJavaScriptPaths

	if !reflect.DeepEqual(got, c.kept) {
		t.Fatalf("kept %v, want %v", got, c.kept)
	}
	if !reflect.DeepEqual(in[0].ListedJavaScriptPaths, c.listed) {
		t.Fatalf("the caller's scope was changed: %v", in[0].ListedJavaScriptPaths)
	}
}

func TestOneCausePerRootThatListsJavaScriptStatesTheTotal(t *testing.T) {
	diagnostics := listedJavaScriptDiagnostics([]RootScope{
		{Root: "a", ListedJavaScriptPaths: []string{"a/x.js", "a/y.cjs"}},
		{Root: "b"},
		{Root: "c", ListedJavaScriptPaths: []string{"c/z.mjs"}},
	})

	want := []Diagnostic{
		{Code: DiagSourcesListedNotAnalysed, Path: "a", Message: "2 JavaScript files are part of this project and Coach analyses TypeScript only, so rules did not read them"},
		{Code: DiagSourcesListedNotAnalysed, Path: "c", Message: "1 JavaScript file is part of this project and Coach analyses TypeScript only, so rules did not read it"},
	}
	if !reflect.DeepEqual(diagnostics, want) {
		t.Fatalf("got %+v, want %+v", diagnostics, want)
	}
}

func TestListedJavaScriptIsCountedPerExtensionAndSummedOverTheRoots(t *testing.T) {
	counts := map[string]int{"files_seen": 4}

	got := withListedJavaScriptCounts(counts, []RootScope{
		{Root: "a", ListedJavaScriptPaths: []string{"a/x.js", "a/y.js", "a/z.jsx"}},
		{Root: "b", ListedJavaScriptPaths: []string{"b/w.js", "b/v.cjs"}},
	})

	want := map[string]int{"files_seen": 4, "listed_js_files": 3, "listed_jsx_files": 1, "listed_cjs_files": 1}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	if !reflect.DeepEqual(counts, map[string]int{"files_seen": 4}) {
		t.Fatalf("the response's counts were changed: %v", counts)
	}
}

func TestNothingListedLeavesTheCountsAsTheyCame(t *testing.T) {
	counts := map[string]int{"files_seen": 4}

	got := withListedJavaScriptCounts(counts, []RootScope{{Root: "a"}})

	if !reflect.DeepEqual(got, counts) {
		t.Fatalf("got %v, want %v", got, counts)
	}
}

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
	if one == nil || one.Code != DiagTestSourcesListedNotAnalysed || !strings.Contains(one.Message, "1 JavaScript test file that a tsconfig.json lists,") {
		t.Errorf("the note for one: %+v", one)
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
