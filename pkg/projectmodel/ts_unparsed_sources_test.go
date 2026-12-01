package projectmodel

import (
	"encoding/base64"
	"sort"
	"testing"

	"github.com/lousy-agents/coach/internal/projectbridge"
)

const (
	unparsedTS = "export const broken = ;\n"
	parsingTS  = "export const clean = 1;\n"
)

type unparsedCase struct {
	name          string
	roots         []string
	testOnly      func(string) bool
	includesTests bool
	files         map[string]string
	counted       []string
}

// A first-party TypeScript source in scope that Coach's parser cannot parse makes the model incomplete and is named,
// and a source that parses is not. Each clause of the filter flips alone: the language, the declaration file, the
// directory tsc skips, the test scope, and the declared roots.
func TestAFirstPartyTypeScriptSourceThatDoesNotParseMakesTheModelIncomplete(t *testing.T) {
	cases := []unparsedCase{
		{"a first-party tsx source", []string{"."}, isTestFile, false, map[string]string{"app/page.tsx": "export default () => <main>;\n"}, []string{"app/page.tsx"}},
		{"a first-party ts source", []string{"."}, isTestFile, false, map[string]string{"lib/b.ts": unparsedTS}, []string{"lib/b.ts"}},
		{"a source that parses", []string{"."}, isTestFile, false, map[string]string{"lib/b.ts": parsingTS, "app/page.tsx": "export default () => <main />;\n"}, nil},
		{"no declared root means the whole repository", nil, isTestFile, false, map[string]string{"lib/b.ts": unparsedTS}, []string{"lib/b.ts"}},
		{"a source that is not TypeScript", []string{"."}, isTestFile, false, map[string]string{"lib/b.go": unparsedTS, "lib/c.js": unparsedTS}, nil},
		{"a declaration file", []string{"."}, isTestFile, false, map[string]string{"types/api.d.ts": unparsedTS}, nil},
		{"a file under node_modules", []string{"."}, isTestFile, false, map[string]string{"node_modules/p/n.ts": unparsedTS}, nil},
		{"a file under a dot directory", []string{"."}, isTestFile, false, map[string]string{".hidden/h.ts": unparsedTS}, nil},
		{"a test file under production", []string{"."}, isTestFile, false, map[string]string{"lib/b.test.ts": unparsedTS}, nil},
		{"a test file under all", []string{"."}, isTestFile, true, map[string]string{"lib/b.test.ts": unparsedTS}, []string{"lib/b.test.ts"}},
		{"a source under a declared root", []string{"web"}, isTestFile, false, map[string]string{"web/page.ts": unparsedTS}, []string{"web/page.ts"}},
		{"a source outside every declared root", []string{"web"}, isTestFile, false, map[string]string{"api/page.ts": unparsedTS}, nil},
		{"a dot-named root is not hidden", []string{".app"}, isTestFile, false, map[string]string{".app/bad.ts": unparsedTS}, []string{".app/bad.ts"}},
		{"a dot directory below a dot-named root is hidden", []string{".app"}, isTestFile, false, map[string]string{".app/.cache/h.ts": unparsedTS}, nil},
		{"several sources in order", []string{"."}, isTestFile, false, map[string]string{"b.ts": unparsedTS, "a.ts": unparsedTS, "c.ts": parsingTS}, []string{"a.ts", "b.ts"}},
	}
	for _, c := range cases {
		t.Run(c.name, c.check)
	}
}

func (c unparsedCase) check(t *testing.T) {
	opts := TSSidecarOptions{Roots: c.roots, TestOnly: c.testOnly, IncludesTests: c.includesTests}
	model := modelFromTSSidecarResponse(SnapshotMeta{}, opts, unlistedResponse(".", nil), projectFiles(c.files))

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

// projectFiles are the files in path order, the order the collector sends them in.
func projectFiles(contents map[string]string) []projectbridge.ProjectFile {
	paths := make([]string, 0, len(contents))
	for p := range contents {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	files := make([]projectbridge.ProjectFile, 0, len(paths))
	for _, p := range paths {
		files = append(files, projectbridge.ProjectFile{Path: p, ContentB64: base64.StdEncoding.EncodeToString([]byte(contents[p]))})
	}
	return files
}

// An empty TypeScript source is a valid module with nothing to analyse, so it is not named and leaves the model complete,
// whatever the Go side says of an empty Go file.
func TestAnEmptyFirstPartyTypeScriptSourceIsNotNamedAndLeavesTheModelComplete(t *testing.T) {
	model := modelFromTSSidecarResponse(SnapshotMeta{}, TSSidecarOptions{Roots: []string{"."}}, unlistedResponse(".", nil), projectFiles(map[string]string{"lib/empty.ts": "", "lib/blank.ts": " \n\t\n"}))

	if len(model.Coverage.Diagnostics) != 0 {
		t.Errorf("diagnostics = %+v; want none", model.Coverage.Diagnostics)
	}
	if !model.Coverage.Complete {
		t.Errorf("complete = false; want true")
	}
}

// A source that cannot be read as TypeScript for a reason other than a syntax error or emptiness, such as binary
// content, is named as unavailable and makes the model incomplete.
func TestABinaryFirstPartyTypeScriptSourceIsNamedUnavailableAndMakesTheModelIncomplete(t *testing.T) {
	model := modelFromTSSidecarResponse(SnapshotMeta{}, TSSidecarOptions{Roots: []string{"."}}, unlistedResponse(".", nil), projectFiles(map[string]string{"lib/binary.ts": "\x00\x01\x02 not text"}))

	got := diagnosticsOf(model.Coverage, DiagFileUnavailable)
	if len(got) != 1 || got[0].Path != "lib/binary.ts" {
		t.Fatalf("diagnostics = %+v; want one for lib/binary.ts", model.Coverage.Diagnostics)
	}
	if model.Coverage.Complete {
		t.Errorf("complete = true; want false")
	}
	if syntax := diagnosticsOf(model.Coverage, DiagFileSyntaxError); len(syntax) != 0 {
		t.Errorf("binary content is not a syntax error: %+v", syntax)
	}
}
