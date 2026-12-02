package sourcescope

import (
	"maps"
	"os"
	"path/filepath"
	"testing"

	"github.com/lousy-agents/coach/internal/codesignalcli/gitrepo"
	"github.com/lousy-agents/coach/pkg/semantics"
)

// An extends that cannot be resolved contributes nothing, and the config keeps its own patterns, as TypeScript and the
// project analysis treat it (#628). Neither is ever read from outside the snapshot.
func TestApplySourceScopeUnresolvableExtendsKeepsTheConfigsOwnPatterns(t *testing.T) {
	const own = `, "exclude": ["test/**/*.ts"]}`
	cases := []struct {
		name  string
		files map[string]string
		// wantTest is the label of test/app.ts: unknown where the config's own exclude applies, production where it has none.
		wantTest string
	}{
		{"a circular extends chain", map[string]string{"tsconfig.json": `{"extends": "./tsconfig.base.json"` + own, "tsconfig.base.json": `{"extends": "./tsconfig.json"}`}, Unknown},
		{"an extends that escapes the snapshot", map[string]string{"tsconfig.json": `{"extends": "../../../../../../etc/passwd"` + own}, Unknown},
		{"a scoped npm package", map[string]string{"tsconfig.json": `{"extends": "@tsconfig/node18/tsconfig.json"` + own, "@tsconfig/node18/tsconfig.json": `{"files": ["src/app.ts"]}`}, Unknown},
		{"a bare npm package", map[string]string{"tsconfig.json": `{"extends": "some-base-config"` + own, "some-base-config": `{"files": ["src/app.ts"]}`}, Unknown},
		{"an npm package partway up a chain", map[string]string{"tsconfig.json": `{"extends": "./tsconfig.mid.json"` + own, "tsconfig.mid.json": `{"extends": "@tsconfig/node18/tsconfig.json"}`}, Unknown},
		{"an absolute path outside the snapshot", map[string]string{"tsconfig.json": `{"extends": "/etc/passwd"` + own}, Unknown},
		{"a target not named tsconfig*.json is applied, so its exclude applies", map[string]string{"tsconfig.json": `{"extends": "./base.json"}`, "base.json": `{"exclude": ["test/**/*.ts"]}`}, Unknown},
		{"an npm package and no patterns of its own", map[string]string{"tsconfig.json": `{"extends": "@tsconfig/node18/tsconfig.json"}`}, Production},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := newScopeTestRepo(t, withAppAndTestSources(tc.files))
			head := scopeTestCommit(t, repo)

			expectSourceScopeOfAppAndTest(t, repo, head, Production, tc.wantTest)
		})
	}
}

func withAppAndTestSources(configs map[string]string) map[string]string {
	files := map[string]string{"src/app.ts": "export const app = 1\n", "test/app.ts": "export const test = 1\n"}
	maps.Copy(files, configs)
	return files
}

func TestApplySourceScopeExtendsSymlinkEscapingSnapshotIsNotRead(t *testing.T) {
	outside := t.TempDir()
	secretPath := filepath.Join(outside, "tsconfig.base.json")
	if err := os.WriteFile(secretPath, []byte(`{"files": ["src/app.ts"]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	repo := newScopeTestRepo(t, map[string]string{
		"tsconfig.json": `{"extends": "./tsconfig.base.json"}`,
		"src/app.ts":    "export const app = 1\n",
		"test/app.ts":   "export const test = 1\n",
	})
	if err := os.Symlink(secretPath, filepath.Join(repo, "tsconfig.base.json")); err != nil {
		t.Fatal(err)
	}
	head := scopeTestCommit(t, repo)

	// Read through the link, the base would select src/app.ts alone and leave test/app.ts unknown. The project analysis
	// refuses a base behind a link, so it reads no config here, and neither file is labelled production (#1193).
	expectSourceScopeOfAppAndTest(t, repo, head, Unknown, Unknown)
}

func expectSourceScopeOfAppAndTest(t *testing.T, repo, head, wantApp, wantTest string) {
	t.Helper()
	files, _, err := Apply(repo, head, "", "production", []gitrepo.SelectedFile{
		{Path: "src/app.ts", Status: "modified", Language: semantics.LanguageTypeScript},
		{Path: "test/app.ts", Status: "modified", Language: semantics.LanguageTypeScript},
	})
	if err != nil {
		t.Fatalf("Apply() error = %v", err)
	}
	if len(files) != 2 {
		t.Fatalf("Apply() = %#v, want both files retained", files)
	}
	want := map[string]string{"src/app.ts": wantApp, "test/app.ts": wantTest}
	for _, file := range files {
		if file.SourceScope != want[file.Path] {
			t.Errorf("%s source scope = %q, want %q", file.Path, file.SourceScope, want[file.Path])
		}
	}
}
