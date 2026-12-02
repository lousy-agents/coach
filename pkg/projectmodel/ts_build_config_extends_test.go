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
