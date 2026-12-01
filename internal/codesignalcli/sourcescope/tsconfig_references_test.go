package sourcescope

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/lousy-agents/coach/internal/codesignalcli/gitrepo"
	"github.com/lousy-agents/coach/pkg/semantics"
)

func classifyTS(t *testing.T, tsconfigs map[string]string, paths ...string) map[string]string {
	t.Helper()
	files := map[string]string{}
	for name, content := range tsconfigs {
		files[name] = content
	}
	for _, path := range paths {
		files[path] = "export const x = 1\n"
	}
	repo := newScopeTestRepo(t, files)
	head := scopeTestCommit(t, repo)
	selected := make([]gitrepo.SelectedFile, len(paths))
	for i, path := range paths {
		selected[i] = gitrepo.SelectedFile{Path: path, Status: "modified", Language: semantics.LanguageTypeScript}
	}
	classified, _, err := Apply(repo, head, "", "production", selected)
	if err != nil {
		t.Fatalf("Apply() error = %v", err)
	}
	labels := map[string]string{}
	for _, file := range classified {
		labels[file.Path] = file.SourceScope
	}
	return labels
}

func TestReferencedConfigInheritsFromItsExtendsRelativeToItsOwnDirectory(t *testing.T) {
	labels := classifyTS(t, map[string]string{
		"tsconfig.json":     `{"files":[],"references":[{"path":"pkg"}]}`,
		"pkg/tsconfig.json": `{"extends":"../base.json"}`,
		"base.json":         `{"include":["lib"]}`,
	}, "lib/a.ts", "pkg/lib/a.ts", "other/a.ts")

	// The base's include is relative to the base's directory, the repository root, not to the referencing pkg.
	want := map[string]string{"lib/a.ts": Production, "pkg/lib/a.ts": Unknown, "other/a.ts": Unknown}
	for path, label := range want {
		if labels[path] != label {
			t.Errorf("%s = %q, want %q", path, labels[path], label)
		}
	}
}

func TestReferencesAreNotInheritedThroughExtends(t *testing.T) {
	labels := classifyTS(t, map[string]string{
		"tsconfig.json":     `{"extends":"./base.json","include":["a"]}`,
		"base.json":         `{"references":[{"path":"pkg"}]}`,
		"pkg/tsconfig.json": `{"include":["src"]}`,
	}, "a/a.ts", "pkg/src/p.ts")

	if labels["pkg/src/p.ts"] != Unknown {
		t.Errorf("pkg/src/p.ts = %q, want %q: a base's references are not the extender's", labels["pkg/src/p.ts"], Unknown)
	}
	if labels["a/a.ts"] != Production {
		t.Errorf("a/a.ts = %q, want %q", labels["a/a.ts"], Production)
	}
}

func TestReferencesReachConfigsTransitivelyAndOnlyOnce(t *testing.T) {
	labels := classifyTS(t, map[string]string{
		"tsconfig.json":   `{"files":[],"references":[{"path":"a"},{"path":"a"}]}`,
		"a/tsconfig.json": `{"files":[],"references":[{"path":"../b"}]}`,
		"b/tsconfig.json": `{"include":["src"],"references":[{"path":"../a"},{"path":".."}]}`,
	}, "b/src/b.ts", "a/src/a.ts")

	if labels["b/src/b.ts"] != Production {
		t.Errorf("b/src/b.ts = %q, want %q", labels["b/src/b.ts"], Production)
	}
	if labels["a/src/a.ts"] != Unknown {
		t.Errorf("a/src/a.ts = %q, want %q", labels["a/src/a.ts"], Unknown)
	}
}

func TestAReferenceThroughASymlinkOutOfTheSnapshotIsNotFollowed(t *testing.T) {
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "tsconfig.json"), []byte(`{"include":["."]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	repo := newScopeTestRepo(t, map[string]string{
		"tsconfig.json": `{"include":["a"],"references":[{"path":"escape"}]}`,
		"a/a.ts":        "export const a = 1\n",
		"z/z.ts":        "export const z = 1\n",
	})
	if err := os.Symlink(outside, filepath.Join(repo, "escape")); err != nil {
		t.Fatal(err)
	}
	head := scopeTestCommit(t, repo)

	classified, _, err := Apply(repo, head, "", "production", []gitrepo.SelectedFile{
		{Path: "a/a.ts", Status: "modified", Language: semantics.LanguageTypeScript},
		{Path: "z/z.ts", Status: "modified", Language: semantics.LanguageTypeScript},
	})
	if err != nil {
		t.Fatalf("Apply() error = %v", err)
	}
	expectSourceScopes(t, classified, map[string]string{"a/a.ts": Production, "z/z.ts": Unknown})
}

func TestAMalformedReferencesValueKeepsTheConfigsOwnPatterns(t *testing.T) {
	labels := classifyTS(t, map[string]string{
		"tsconfig.json": `{"include":["a"],"references":"pkg"}`,
	}, "a/a.ts", "z/z.ts")

	if labels["a/a.ts"] != Production || labels["z/z.ts"] != Unknown {
		t.Errorf("labels = %v, want a/a.ts production and z/z.ts unknown", labels)
	}
}

func TestResolveTSConfigReferenceStaysInsideTheSnapshot(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	for dir, content := range map[string]string{filepath.Join(root, "inside"): "{}", outside: "{}"} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "tsconfig.json"), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(outside, filepath.Join(root, "escape")); err != nil {
		t.Fatal(err)
	}
	resolvedRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		reference string
		want      bool
	}{
		{"inside", true},
		{"./inside/tsconfig.json", true},
		{"escape", false},
		{"../" + filepath.Base(outside), false},
		{"missing", false},
		{"", false},
	}
	for _, tc := range cases {
		if _, ok := resolveTSConfigReference(resolvedRoot, resolvedRoot, tc.reference); ok != tc.want {
			t.Errorf("resolveTSConfigReference(%q) ok = %v, want %v", tc.reference, ok, tc.want)
		}
	}
}
