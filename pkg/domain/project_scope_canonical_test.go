package domain

import (
	"slices"
	"testing"
)

func TestCanonicalRootScopesSortsTheJavaScriptPathsAModelCarries(t *testing.T) {
	scopes := canonicalRootScopes([]RootScope{{
		Root:                    ".",
		ListedJavaScriptPaths:   []string{"src/b.js", "src/a.js"},
		ImportedJavaScriptPaths: []string{"src/z.js", "src/y.js"},
	}})

	if want := []string{"src/a.js", "src/b.js"}; !slices.Equal(scopes[0].ListedJavaScriptPaths, want) {
		t.Errorf("ListedJavaScriptPaths = %v, want %v", scopes[0].ListedJavaScriptPaths, want)
	}
	if want := []string{"src/y.js", "src/z.js"}; !slices.Equal(scopes[0].ImportedJavaScriptPaths, want) {
		t.Errorf("ImportedJavaScriptPaths = %v, want %v", scopes[0].ImportedJavaScriptPaths, want)
	}
}
