package projectmodel

import "testing"

// tsc reads each files entry as a literal path, so a glob in files covers nothing: the config reaches only the files it
// names (#1150, Key B on #1160). A glob is named as a covering pattern only through include.
func TestAGlobInFilesCoversNothing(t *testing.T) {
	texts := map[string][]byte{
		"tsconfig.json": []byte(`{"files":["src/a.ts","test/*.ts"]}`),
	}
	if got := buildConfigNamedFor("tsconfig.json", []string{"test/a.test.ts"}, texts); got != "" {
		t.Errorf("named %q for a file only a glob in files reaches; want none, because tsc does not read files as globs", got)
	}
}

// A files entry is relative to its config's directory, so a nested config that lists ../src/a.ts reaches src/a.ts.
func TestANestedConfigsFilesEntryIsReadRelativeToItsDirectory(t *testing.T) {
	texts := map[string][]byte{
		"config/tsconfig.json": []byte(`{"files":["../src/a.ts"],"exclude":["../src/a.ts"]}`),
	}
	build := buildConfigFor("config/tsconfig.json", []string{"src/a.ts"}, texts)
	if build.path != "config/tsconfig.json" || build.excluded {
		t.Errorf("named %+v; want config/tsconfig.json, not excluded: its files list src/a.ts relative to config/", build)
	}
}

// Guard row: the include reaches the file, the exclude removes it, and files lists another file. The remedy must keep
// naming the exclude, so a mutant that clears the excluded flag whenever files is present is caught (AGENTS.md guard-clause rule).
func TestAnExcludeThatRemovesAFileTheIncludeReachesIsStillNamedWhenFilesIsPresent(t *testing.T) {
	texts := map[string][]byte{
		"tsconfig.json": []byte(`{"files":["src/a.ts"],"include":["test"],"exclude":["test"]}`),
	}
	build := buildConfigFor("tsconfig.json", []string{"test/x.test.ts"}, texts)
	if build.path != "tsconfig.json" || !build.excluded {
		t.Errorf("named %+v; want tsconfig.json with its exclude leaving the file out", build)
	}
}

// A files entry is read with its escaped backslashes normalised to separators, so a JSON string that spells a path with a
// backslash names the file it spells (#1150, Key B's note on #1160). This row kills the mutant that drops the normalisation.
func TestAFilesEntryWithAnEscapedBackslashNamesTheFileItSpells(t *testing.T) {
	texts := map[string][]byte{
		"tsconfig.json": []byte(`{"files":["src\\a.ts"],"exclude":["src/legacy"]}`),
	}
	build := buildConfigFor("tsconfig.json", []string{"src/a.ts"}, texts)
	if build.path != "tsconfig.json" || build.excluded {
		t.Errorf("named %+v; want tsconfig.json, not excluded: its files entry spells src\\a.ts, the file src/a.ts", build)
	}
}
