package projectmodel

import "testing"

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

// A config with extends whose own files and exclude state its patterns is named. tsc also inherits the base's include when
// a config states only files, so the base's include applies as well; the naming holds because the config's own files reach
// the path. This row kills the mutant that stops counting files as the config's own patterns.
func TestAnExtendingConfigWithItsOwnFilesAndExcludeIsNamed(t *testing.T) {
	texts := map[string][]byte{
		"tsconfig.json": []byte(`{"extends":"./tsconfig.base.json","files":["src/a.ts"],"exclude":["src/legacy"]}`),
	}
	if got := buildConfigNamedFor("tsconfig.json", []string{"src/a.ts"}, texts); got != "tsconfig.json" {
		t.Errorf("named %q for a config that states its own files and exclude; want tsconfig.json", got)
	}
}
