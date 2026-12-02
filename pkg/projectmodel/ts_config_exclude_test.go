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
