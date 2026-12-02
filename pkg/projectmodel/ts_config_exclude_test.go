package projectmodel

import "testing"

// tsc does not apply a config's exclude to a file its files lists, so the exclude does not leave such a file out, and the
// message must not say that it does (#1150 follow-up, Key A on #1152).
func TestAFileThatFilesListsIsNotLeftOutByTheConfigsExclude(t *testing.T) {
	texts := map[string][]byte{
		"tsconfig.json": []byte(`{"files":["src/a.ts"],"exclude":["src/a.ts"]}`),
	}
	build := buildConfigFor("tsconfig.json", []string{"src/a.ts"}, texts)
	if build.path != "tsconfig.json" || build.excluded {
		t.Errorf("named %+v; want tsconfig.json, not excluded: its files list the file, and exclude does not apply to files", build)
	}
}

// The exclude is not blamed for a file the include reaches and the exclude does not match: src/a.ts lies outside dist, so
// the config is named and not excluded. This row kills the mutant that drops the check that the exclude matches the path.
func TestAnExcludeIsNotBlamedForAFileTheIncludeReachesAndTheExcludeDoesNotMatch(t *testing.T) {
	texts := map[string][]byte{
		"tsconfig.json": []byte(`{"include":["src/**/*"],"exclude":["dist"]}`),
	}
	build := buildConfigFor("tsconfig.json", []string{"src/a.ts"}, texts)
	if build.path != "tsconfig.json" || build.excluded {
		t.Errorf("named %+v; want tsconfig.json, not excluded: its exclude names dist, not src/a.ts", build)
	}
}
