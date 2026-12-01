package projectmodel

import (
	"reflect"
	"testing"
	"testing/fstest"
)

func javaScriptSnapshot() fstest.MapFS {
	return fstest.MapFS{
		"package.json":             {Data: []byte(`{}`)},
		"tsconfig.json":            {Data: []byte(`{}`)},
		"src/a.ts":                 {Data: []byte("export const a = 1;\n")},
		"src/b.js":                 {Data: []byte("module.exports = 1;\n")},
		"src/c.jsx":                {Data: []byte("export const c = 1;\n")},
		"src/d.mjs":                {Data: []byte("export const d = 1;\n")},
		"src/e.cjs":                {Data: []byte("module.exports = 5;\n")},
		"src/f.json":               {Data: []byte("{}")},
		"node_modules/p/index.js":  {Data: []byte("module.exports = 1;\n")},
		"node_modules/p/index.mjs": {Data: []byte("export const p = 1;\n")},
	}
}

// A JavaScript file goes to the sidecar as a path and never as bytes (#1065), so no input count or budget sees it.
func TestJavaScriptFilesAreForwardedAsPathsOnlyAndCountedNowhere(t *testing.T) {
	input := collectTSSidecarFiles(javaScriptSnapshot(), nil, GoBudgets{})

	wantListing := []string{"src/b.js", "src/c.jsx", "src/d.mjs", "src/e.cjs"}
	if !reflect.DeepEqual(input.listingPaths, wantListing) {
		t.Fatalf("listing paths %v, want %v", input.listingPaths, wantListing)
	}
	var sent []string
	for _, f := range input.files {
		sent = append(sent, f.Path)
	}
	wantSent := []string{"package.json", "src/a.ts", "tsconfig.json"}
	if !reflect.DeepEqual(sent, wantSent) {
		t.Fatalf("files %v, want %v: a JavaScript file must carry no bytes", sent, wantSent)
	}
	if input.filesSeen != len(wantSent) {
		t.Fatalf("files_seen %d, want %d: a JavaScript path is not a source the budgets count", input.filesSeen, len(wantSent))
	}
}

func TestJavaScriptBytesAreNeverReadSoNoByteBudgetCountsThem(t *testing.T) {
	input := collectTSSidecarFiles(javaScriptSnapshot(), nil, GoBudgets{MaxInputFiles: 3, MaxInputBytes: 64})

	if input.truncated {
		t.Fatalf("four JavaScript files must not truncate a walk whose three sources fit the budget: %+v", input)
	}
	if len(input.listingPaths) != 4 {
		t.Fatalf("listing paths %v", input.listingPaths)
	}
}
