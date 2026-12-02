package projectmodel

import "testing"

func TestSolutionStyleIsAConfigThatReferencesAndListsNoFiles(t *testing.T) {
	cases := []struct {
		name, text string
		solution   bool
	}{
		{"create-vite root", `{"files": [], "references": [{"path": "./tsconfig.app.json"}]}`, true},
		{"references with its own include", `{"include": ["src"], "references": [{"path": "./b.json"}]}`, false},
		{"references with files", `{"files": ["a.ts"], "references": [{"path": "./b.json"}]}`, false},
		{"no references", `{"include": ["src"]}`, false},
	}
	for _, tc := range cases {
		if _, got := solutionReferences(tc.text); got != tc.solution {
			t.Errorf("%s: solutionReferences(%s) ok = %v, want %v", tc.name, tc.text, got, tc.solution)
		}
	}
}

func TestBuildConfigNamedForNamesOnlyAFileThatTheBuildReads(t *testing.T) {
	solutionRoot := `{"files": [], "references": [{"path": "./tsconfig.app.json"}, {"path": "./tsconfig.node.json"}]}`
	app := `{"include": ["src"], "exclude": ["src/legacy"]}`
	node := `{"include": ["vite.config.ts"]}`
	texts := map[string][]byte{
		"tsconfig.json":      []byte(solutionRoot),
		"tsconfig.app.json":  []byte(app),
		"tsconfig.node.json": []byte(node),
	}

	if got := buildConfigNamedFor("tsconfig.json", []string{"src/legacy/old.ts"}, texts); got != "tsconfig.app.json" {
		t.Errorf("solution root: named %q, want tsconfig.app.json", got)
	}
	if got := buildConfigNamedFor("tsconfig.json", []string{"scripts/x.ts"}, texts); got != "" {
		t.Errorf("file no referenced config covers: named %q, want none", got)
	}
	if got := buildConfigNamedFor("tsconfig.json", []string{"src/legacy/old.ts", "scripts/x.ts"}, texts); got != "" {
		t.Errorf("files split across configs: named %q, want none", got)
	}
	if got := buildConfigNamedFor("src/tsconfig.json", []string{"src/a.ts"}, texts); got != "" {
		t.Errorf("no root config read: named %q, want none", got)
	}
	if got := buildConfigNamedFor("tsconfig.json", []string{"src/legacy/old.ts"}, map[string][]byte{"tsconfig.json": []byte(solutionRoot), "tsconfig.app.json": []byte(app)}); got != "" {
		t.Errorf("an unread reference could cover the file: named %q, want none", got)
	}
}

func TestARootConfigIsNamedOnlyWhenItCoversTheUnlistedFiles(t *testing.T) {
	texts := map[string][]byte{"tsconfig.json": []byte(`{"include":["src"]}`)}
	if got := buildConfigNamedFor("tsconfig.json", []string{"scripts/x.ts"}, texts); got != "" {
		t.Errorf("named %q for a file its include does not reach; want none", got)
	}
}

// A config with extends inherits any of include, files and exclude it does not state, so a name is given only when the
// config states its own include or files and its own exclude (Key B on #1152).
func TestAnExtendingRootThatInheritsItsIncludeNamesNothing(t *testing.T) {
	texts := map[string][]byte{
		"tsconfig.json":      []byte(`{"extends":"./tsconfig.base.json"}`),
		"tsconfig.base.json": []byte(`{"include":["src"]}`),
	}
	if got := buildConfigNamedFor("tsconfig.json", []string{"test/x.test.ts"}, texts); got != "" {
		t.Errorf("named %q for a file the inherited include may not reach; want none", got)
	}
}

func TestAnExtendingRootThatInheritsItsExcludeNamesNothing(t *testing.T) {
	texts := map[string][]byte{
		"tsconfig.json":      []byte(`{"extends":"./tsconfig.base.json","include":["**/*.ts"]}`),
		"tsconfig.base.json": []byte(`{"exclude":["test"]}`),
	}
	if got := buildConfigNamedFor("tsconfig.json", []string{"test/x.test.ts"}, texts); got != "" {
		t.Errorf("named %q for a file the inherited exclude may leave out; want none", got)
	}
}

func TestAnExtendingRootThatStatesItsOwnIncludeAndExcludeIsNamed(t *testing.T) {
	texts := map[string][]byte{
		"tsconfig.json":      []byte(`{"extends":"./tsconfig.base.json","include":["src"],"exclude":["src/legacy"]}`),
		"tsconfig.base.json": []byte(`{"compilerOptions":{}}`),
	}
	build := buildConfigFor("tsconfig.json", []string{"src/legacy/old.ts"}, texts)
	if build.path != "tsconfig.json" || !build.excluded {
		t.Errorf("named %+v; want tsconfig.json with its exclude leaving the file out", build)
	}
}

// A config with extends and its own exclude, but no include or files of its own, inherits its include from the base, so
// it names nothing (AGENTS.md's guard-clause rule: this row kills the mutant that drops the include-or-files check).
func TestAnExtendingConfigWithItsOwnExcludeAndNoIncludeOrFilesNamesNothing(t *testing.T) {
	texts := map[string][]byte{
		"tsconfig.json": []byte(`{"extends":"./tsconfig.base.json","exclude":["test"]}`),
	}
	if got := buildConfigNamedFor("tsconfig.json", []string{"src/x.ts"}, texts); got != "" {
		t.Errorf("named %q for a config that inherits its include; want none", got)
	}
}

// A config with extends whose own files and exclude state its patterns is named: files count as its own patterns, so
// only the missing include is inherited, and that is not the case here (this row kills the mutant that drops files).
func TestAnExtendingConfigWithItsOwnFilesAndExcludeIsNamed(t *testing.T) {
	texts := map[string][]byte{
		"tsconfig.json": []byte(`{"extends":"./tsconfig.base.json","files":["src/a.ts"],"exclude":["src/legacy"]}`),
	}
	if got := buildConfigNamedFor("tsconfig.json", []string{"src/a.ts"}, texts); got != "tsconfig.json" {
		t.Errorf("named %q for a config that states its own files and exclude; want tsconfig.json", got)
	}
}
