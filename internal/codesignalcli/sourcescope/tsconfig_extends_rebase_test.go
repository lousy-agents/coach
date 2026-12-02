package sourcescope

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/lousy-agents/coach/internal/codesignalcli/gitrepo"
	"github.com/lousy-agents/coach/pkg/semantics"
)

func TestApplySourceScopeRebasesInheritedExcludeToBaseDirectory(t *testing.T) {

	repo := newScopeTestRepo(t, map[string]string{
		"tsconfig.json":                   `{"extends": "./packages/shared/tsconfig.json"}`,
		"packages/shared/tsconfig.json":   `{"exclude": ["test/**/*.ts"]}`,
		"src/app.ts":                      "export const app = 1\n",
		"packages/shared/test/fixture.ts": "export const fixture = 1\n",
		"test/root.ts":                    "export const root = 1\n",
	})
	head := scopeTestCommit(t, repo)

	files, _, err := Apply(repo, head, "", "production", []gitrepo.SelectedFile{
		{Path: "src/app.ts", Status: "modified", Language: semantics.LanguageTypeScript},
		{Path: "packages/shared/test/fixture.ts", Status: "modified", Language: semantics.LanguageTypeScript},
		{Path: "test/root.ts", Status: "modified", Language: semantics.LanguageTypeScript},
	})
	if err != nil {
		t.Fatalf("ApplySourceScope() error = %v", err)
	}
	expectSourceScopes(t, files, map[string]string{"src/app.ts": Production, "packages/shared/test/fixture.ts": Unknown, "test/root.ts": Production})
}

func TestLoadTSConfigRebasesExtendsPatternsWhenDirIsASymlink(t *testing.T) {

	real := t.TempDir()
	writeScopeTestFile(t, real, "tsconfig.json", `{"extends": "./packages/shared/tsconfig.json"}`)
	writeScopeTestFile(t, real, "packages/shared/tsconfig.json", `{"exclude": ["test/**/*.ts"]}`)

	linked := filepath.Join(t.TempDir(), "linked")
	if err := os.Symlink(real, linked); err != nil {
		t.Fatal(err)
	}

	set, ok, err := loadTSConfigSet(linked)
	if err != nil {
		t.Fatalf("loadTSConfigSet() error = %v", err)
	}
	if !ok {
		t.Fatal("loadTSConfigSet() ok = false, want true")
	}
	want := []string{"packages/shared/test/**/*.ts"}
	for _, config := range set {
		if !reflect.DeepEqual(config.Exclude, want) {
			t.Fatalf("loadTSConfigSet() Exclude = %v, want %v for every config (the base's exclude pattern must be rebased relative to the resolved snapshot root, not the raw symlinked dir)", config.Exclude, want)
		}
	}
}
