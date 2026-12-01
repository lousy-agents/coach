package sourcescope

import (
	"testing"

	"github.com/lousy-agents/coach/internal/codesignalcli/gitrepo"
	"github.com/lousy-agents/coach/pkg/semantics"
)

func TestApplySourceScopeIncludeAndFilesAreAdditive(t *testing.T) {
	repo := newScopeTestRepo(t, map[string]string{
		"tsconfig.json":         `{"files": ["src/explicit.ts"], "include": ["src/included/**/*.ts"]}`,
		"src/explicit.ts":       "export const explicit = 1\n",
		"src/included/extra.ts": "export const extra = 1\n",
		"src/other.ts":          "export const other = 1\n",
	})
	head := scopeTestCommit(t, repo)

	files, _, err := Apply(repo, head, "", "production", []gitrepo.SelectedFile{
		{Path: "src/explicit.ts", Status: "modified", Language: semantics.LanguageTypeScript},
		{Path: "src/included/extra.ts", Status: "modified", Language: semantics.LanguageTypeScript},
		{Path: "src/other.ts", Status: "modified", Language: semantics.LanguageTypeScript},
	})
	if err != nil {
		t.Fatalf("ApplySourceScope() error = %v", err)
	}
	expectSourceScopes(t, files, map[string]string{"src/explicit.ts": Production, "src/included/extra.ts": Production, "src/other.ts": Unknown})
}

func TestApplySourceScopeReadsAnUnparseableTSConfigAsAnEmptyOne(t *testing.T) {
	repo := newScopeTestRepo(t, map[string]string{
		"tsconfig.json": "not valid json at all {{{",
		"src/app.ts":    "export const app = 1\n",
		"test/app.ts":   "export const test = 1\n",
	})
	head := scopeTestCommit(t, repo)

	files, _, err := Apply(repo, head, "", "production", []gitrepo.SelectedFile{
		{Path: "src/app.ts", Status: "modified", Language: semantics.LanguageTypeScript},
		{Path: "test/app.ts", Status: "modified", Language: semantics.LanguageTypeScript},
	})
	if err != nil {
		t.Fatalf("ApplySourceScope() error = %v", err)
	}
	if len(files) != 2 {
		t.Fatalf("ApplySourceScope() = %#v, want both files retained, selected by the default include of an empty config", files)
	}
	for _, file := range files {
		if file.SourceScope != Production {
			t.Errorf("%s source scope = %q, want %q: TypeScript reads a config it cannot parse as an empty one", file.Path, file.SourceScope, Production)
		}
	}
}

func TestTSConfigExplicitEmptyFilesSelectsNoFiles(t *testing.T) {
	emptyFiles := []string{}
	config := tsConfig{Files: &emptyFiles}
	if config.matchesInclude("src/app.ts") {
		t.Fatal("matchesInclude() = true, want false for an explicit empty files setting")
	}
}
