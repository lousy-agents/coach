package projectmodel

import (
	"reflect"
	"strings"
	"testing"

	"github.com/lousy-agents/coach/pkg/domain"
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
		{Code: DiagSourcesListedNotAnalysed, Path: "a", Message: "2 JavaScript files are part of this project and Coach analyses TypeScript only, so rules did not read them. Files: a/x.js, a/y.cjs. " + domain.ListedJavaScriptLimit},
		{Code: DiagSourcesListedNotAnalysed, Path: "c", Message: "1 JavaScript file is part of this project and Coach analyses TypeScript only, so rules did not read it. Files: c/z.mjs. " + domain.ListedJavaScriptLimit},
	}
	if !reflect.DeepEqual(diagnostics, want) {
		t.Fatalf("got %+v, want %+v", diagnostics, want)
	}
}

func TestTheCauseNamesEveryFileUpToTheCapAndSaysHowManyMoreBeyondIt(t *testing.T) {
	const headline = " JavaScript files are part of this project and Coach analyses TypeScript only, so rules did not read them. "
	cases := []struct {
		name  string
		paths []string
		want  string
	}{
		{
			name:  "exactly the cap names every file and no remainder",
			paths: []string{"r/c.js", "r/a.js", "r/b.js"},
			want:  "3" + headline + "Files: r/a.js, r/b.js, r/c.js. " + domain.ListedJavaScriptLimit,
		},
		{
			name:  "one past the cap names the first three sorted and one more",
			paths: []string{"r/d.js", "r/b.js", "r/c.js", "r/a.js"},
			want:  "4" + headline + "Files: r/a.js, r/b.js, r/c.js and 1 more. " + domain.ListedJavaScriptLimit,
		},
		{
			name:  "listed and imported files are counted together and the remainder is the rest",
			paths: []string{"r/e.mjs", "r/a.js", "r/b.cjs", "r/c.jsx", "r/d.js"},
			want:  "5" + headline + "Files: r/a.js, r/b.cjs, r/c.jsx and 2 more. " + domain.ListedJavaScriptLimit,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			split := len(tc.paths) / 2
			diagnostics := listedJavaScriptDiagnostics([]RootScope{{
				Root:                    "r",
				ListedJavaScriptPaths:   tc.paths[:split],
				ImportedJavaScriptPaths: tc.paths[split:],
			}})

			if len(diagnostics) != 1 || diagnostics[0].Message != tc.want {
				t.Fatalf("got %+v, want one cause with message %q", diagnostics, tc.want)
			}
		})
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

// A file under nested roots is listed by the project of each root that holds it, but it is one file: the counts name each
// file once, however many roots hold it, as the count of test files does.
func TestAFileUnderNestedRootsIsCountedOnce(t *testing.T) {
	scopes := []RootScope{
		{Root: ".", ListedJavaScriptPaths: []string{"a.js", "src/inner/x.js"}},
		{Root: "src/inner", ListedJavaScriptPaths: []string{"src/inner/x.js"}},
	}

	got := withListedJavaScriptCounts(map[string]int{}, scopes)

	if !reflect.DeepEqual(got, map[string]int{"listed_js_files": 2}) {
		t.Errorf("two distinct files, got %v", got)
	}
}
