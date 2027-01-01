package sourcescope

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/lousy-agents/coach/internal/codesignalcli/gitrepo"
	"github.com/lousy-agents/coach/pkg/codesignal"
	"github.com/lousy-agents/coach/pkg/semantics"
)

func TestNestedTSConfigsInNodeModulesSelectNothing(t *testing.T) {
	labels, excluded := classifyTSWithExcluded(t, map[string]string{
		"tsconfig.json":                  `{"include":["src"]}`,
		"node_modules/pkg/tsconfig.json": `{"include":["."]}`,
	}, "src/a.ts", "node_modules/pkg/p.ts")

	want := map[string]string{"src/a.ts": Production}
	if wantExcluded := []codesignal.CoverageGroup{{Reason: Vendored, Language: "typescript", Count: 1}}; !reflect.DeepEqual(excluded, wantExcluded) {
		t.Errorf("excluded = %v, want %v", excluded, wantExcluded)
	}
	for path, label := range want {
		if labels[path] != label {
			t.Errorf("%s = %q, want %q", path, labels[path], label)
		}
	}
}

func TestANestedTSConfigWithoutARootConfigSelectsItsOwnFiles(t *testing.T) {
	labels := classifyTS(t, map[string]string{
		"packages/app/tsconfig.json": `{"include":["src"]}`,
	}, "packages/app/src/a.ts", "src/b.ts")

	if labels["packages/app/src/a.ts"] != Production || labels["src/b.ts"] != Unknown {
		t.Errorf("labels = %v, want the nested config's file production and the other unknown", labels)
	}
}

func TestANestedTSConfigThatIsASymlinkOutOfTheSnapshotIsNotRead(t *testing.T) {
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "tsconfig.json"), []byte(`{"include":["."]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	repo := newScopeTestRepo(t, map[string]string{
		"tsconfig.json":   `{"include":["a"]}`,
		"a/a.ts":          "export const a = 1\n",
		"packages/x/x.ts": "export const x = 1\n",
	})
	if err := os.MkdirAll(filepath.Join(repo, "packages", "x"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(outside, "tsconfig.json"), filepath.Join(repo, "packages", "x", "tsconfig.json")); err != nil {
		t.Fatal(err)
	}
	head := scopeTestCommit(t, repo)

	classified, _, err := Apply(repo, head, "", "production", []gitrepo.SelectedFile{
		{Path: "a/a.ts", Status: "modified", Language: semantics.LanguageTypeScript},
		{Path: "packages/x/x.ts", Status: "modified", Language: semantics.LanguageTypeScript},
	})
	if err != nil {
		t.Fatalf("Apply() error = %v", err)
	}
	expectSourceScopes(t, classified, map[string]string{"a/a.ts": Production, "packages/x/x.ts": Unknown})
}
