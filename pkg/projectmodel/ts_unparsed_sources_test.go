package projectmodel

import "testing"

type unparsedCase struct {
	name          string
	roots         []string
	testOnly      func(string) bool
	includesTests bool
	unparsed      []string
	counted       []string
}

// A first-party TypeScript source in scope that the per-file analysis could not parse makes the model incomplete and is
// named. Each clause of the filter flips alone: the language, the declaration file, the directory tsc skips, the test
// scope, and the declared roots.
func TestAFirstPartyTypeScriptSourceThatDoesNotParseMakesTheModelIncomplete(t *testing.T) {
	cases := []unparsedCase{
		{"a first-party tsx source", []string{"."}, isTestFile, false, []string{"app/page.tsx"}, []string{"app/page.tsx"}},
		{"a first-party ts source", []string{"."}, isTestFile, false, []string{"lib/b.ts"}, []string{"lib/b.ts"}},
		{"no declared root means the whole repository", nil, isTestFile, false, []string{"lib/b.ts"}, []string{"lib/b.ts"}},
		{"a source that is not TypeScript", []string{"."}, isTestFile, false, []string{"lib/b.go", "lib/c.js"}, nil},
		{"a declaration file", []string{"."}, isTestFile, false, []string{"types/api.d.ts"}, nil},
		{"a file under node_modules", []string{"."}, isTestFile, false, []string{"node_modules/p/n.ts"}, nil},
		{"a test file under production", []string{"."}, isTestFile, false, []string{"lib/b.test.ts"}, nil},
		{"a test file under all", []string{"."}, isTestFile, true, []string{"lib/b.test.ts"}, []string{"lib/b.test.ts"}},
		{"a source under a declared root", []string{"web"}, isTestFile, false, []string{"web/page.tsx"}, []string{"web/page.tsx"}},
		{"a source outside every declared root", []string{"web"}, isTestFile, false, []string{"api/page.tsx"}, nil},
		{"one source in scope among others", []string{"."}, isTestFile, false, []string{"lib/b.go", "app/page.tsx", "types/api.d.ts"}, []string{"app/page.tsx"}},
	}
	for _, c := range cases {
		t.Run(c.name, c.check)
	}
}

func (c unparsedCase) check(t *testing.T) {
	opts := TSSidecarOptions{Roots: c.roots, TestOnly: c.testOnly, IncludesTests: c.includesTests, UnparsedSources: c.unparsed}
	model := modelFromTSSidecarResponse(SnapshotMeta{}, opts, unlistedResponse(".", nil), nil)

	got := diagnosticsOf(model.Coverage, DiagFileSyntaxError)
	if len(got) != len(c.counted) {
		t.Fatalf("diagnostics = %+v; want one for each of %v", got, c.counted)
	}
	for i, want := range c.counted {
		if got[i].Path != want {
			t.Errorf("diagnostic %d names %q; want %q", i, got[i].Path, want)
		}
	}
	if model.Coverage.Complete != (len(c.counted) == 0) {
		t.Errorf("complete = %v; want %v", model.Coverage.Complete, len(c.counted) == 0)
	}
}
