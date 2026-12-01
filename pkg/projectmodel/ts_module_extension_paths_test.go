package projectmodel

import (
	"reflect"
	"testing"
	"testing/fstest"
)

// .mts and .cts are TypeScript sources, and a declaration file of any of the three is not a source (#1065, Task B).
func TestModuleSpecificExtensionsAreTypeScriptSourcesAndTheirDeclarationFilesAreNot(t *testing.T) {
	cases := []struct {
		path        string
		source      bool
		declaration bool
	}{
		{"src/a.ts", true, false},
		{"src/a.tsx", true, false},
		{"src/a.mts", true, false},
		{"src/a.cts", true, false},
		{"src/a.d.ts", true, true},
		{"src/a.d.mts", true, true},
		{"src/a.d.cts", true, true},
		{"src/a.js", false, false},
		{"src/a.mjs", false, false},
		{"src/a.cjs", false, false},
		{"src/a.json", false, false},
		{"src/amts", false, false},
	}
	for _, c := range cases {
		if got := isTypeScriptSource(c.path); got != c.source {
			t.Errorf("isTypeScriptSource(%q) = %v, want %v", c.path, got, c.source)
		}
		if got := isDeclarationFile(c.path); got != c.declaration {
			t.Errorf("isDeclarationFile(%q) = %v, want %v", c.path, got, c.declaration)
		}
	}
}

func TestTheCollectorForwardsModuleSpecificSourcesWithTheirBytes(t *testing.T) {
	snapshot := fstest.MapFS{
		"tsconfig.json": {Data: []byte(`{}`)},
		"src/a.mts":     {Data: []byte("export const a = 1;\n")},
		"src/b.cts":     {Data: []byte("export const b = 1;\n")},
		"src/c.d.mts":   {Data: []byte("export declare const c: number;\n")},
	}

	input := collectTSSidecarFiles(snapshot, nil, GoBudgets{})
	files, filesSeen := input.files, input.filesSeen

	var sent []string
	for _, f := range files {
		sent = append(sent, f.Path)
	}
	want := []string{"src/a.mts", "src/b.cts", "src/c.d.mts", "tsconfig.json"}
	if !reflect.DeepEqual(sent, want) {
		t.Fatalf("files %v, want %v", sent, want)
	}
	if filesSeen != len(want) {
		t.Fatalf("files_seen %d, want %d", filesSeen, len(want))
	}
}

func TestAModuleSpecificSourceIsATypeScriptFileFact(t *testing.T) {
	for _, p := range []string{"src/a.mts", "src/a.cts", "src/a.ts"} {
		language, ok := tsSidecarFileLanguage(p)
		if !ok || language != "typescript" {
			t.Errorf("tsSidecarFileLanguage(%q) = (%q, %v), want typescript", p, language, ok)
		}
	}
	if language, _ := tsSidecarFileLanguage("src/a.tsx"); language != "tsx" {
		t.Errorf("a .tsx file is %q, want tsx", language)
	}
}
