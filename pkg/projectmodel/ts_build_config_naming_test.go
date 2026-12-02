package projectmodel

import "testing"

func TestIncludeMatchesReachesWhatTheTSConfigIncludeReaches(t *testing.T) {
	cases := []struct {
		pattern, rel string
		want         bool
	}{
		{"src", "src/a.ts", true},
		{"src", "src/legacy/old.ts", true},
		{"./src", "src/a.ts", true},
		{"src/**/*", "src/deep/a.ts", true},
		{"src/*.ts", "src/a.ts", true},
		{"src/*.ts", "src/deep/a.ts", false},
		{"src/main.tsx", "src/main.tsx", true},
		{"src/main.tsx", "src/other.tsx", false},
		{"**/*", "scripts/x.ts", true},
		{"src", "scripts/x.ts", false},
	}
	for _, tc := range cases {
		if got := includeMatches(tc.pattern, tc.rel); got != tc.want {
			t.Errorf("includeMatches(%q, %q) = %v, want %v", tc.pattern, tc.rel, got, tc.want)
		}
	}
}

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
		t.Run(tc.name, func(t *testing.T) {
			if _, got := solutionReferences(tc.text); got != tc.solution {
				t.Errorf("solutionReferences(%s) ok = %v, want %v", tc.text, got, tc.solution)
			}
		})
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
