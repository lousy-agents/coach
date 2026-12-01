package sourcescope

import "testing"

// A dot directory is not walked, so only a reference reaches a config in it.
func TestAReferenceEndingInJSONNamesAFileWhateverItsCaseNeverADirectory(t *testing.T) {
	labels := classifyTS(t, map[string]string{
		"tsconfig.json":               `{"files":[],"references":[{"path":"./.cfg/app.JSON"}]}`,
		".cfg/app.JSON/tsconfig.json": `{"include":["**/*"]}`,
	}, ".cfg/app.JSON/x.ts")

	if labels[".cfg/app.JSON/x.ts"] != Unknown {
		t.Errorf(".cfg/app.JSON/x.ts = %q, want %q: a reference ending in .JSON is a file, which the project analysis is not sent, so the directory's tsconfig.json is not read", labels[".cfg/app.JSON/x.ts"], Unknown)
	}
}

func TestAReferenceToAFileTheProjectAnalysisIsNotSentSelectsNothing(t *testing.T) {
	labels := classifyTS(t, map[string]string{
		"tsconfig.json":         `{"files":[],"references":[{"path":"./cfg/app.json"},{"path":"./cfg/tsconfig.app.JSON"}]}`,
		"cfg/app.json":          `{"include":["**/*"]}`,
		"cfg/tsconfig.app.JSON": `{"include":["**/*"]}`,
	}, "cfg/a.ts")

	// cfg/a.ts is not under either referenced config's own tsconfig.json, which does not exist.
	if labels["cfg/a.ts"] != Unknown {
		t.Errorf("cfg/a.ts = %q, want %q", labels["cfg/a.ts"], Unknown)
	}
}

func TestAnExtendsArrayCombinesTheFieldsEachBaseDeclares(t *testing.T) {
	labels := classifyTS(t, map[string]string{
		"tsconfig.json":   `{"extends":["./tsconfig.a.json","./tsconfig.b.json"]}`,
		"tsconfig.a.json": `{"include":["b"]}`,
		"tsconfig.b.json": `{"exclude":["b/skip"]}`,
	}, "b/b.ts", "b/skip/s.ts", "other/o.ts")

	want := map[string]string{"b/b.ts": Production, "b/skip/s.ts": Unknown, "other/o.ts": Unknown}
	for path, label := range want {
		if labels[path] != label {
			t.Errorf("%s = %q, want %q: include comes from the first base and exclude from the second", path, labels[path], label)
		}
	}
}

func TestAnExtendsArrayIgnoresAnElementThatIsNotAString(t *testing.T) {
	labels := classifyTS(t, map[string]string{
		"tsconfig.json":      `{"extends":[1,"./tsconfig.base.json",null]}`,
		"tsconfig.base.json": `{"include":["src"]}`,
	}, "src/a.ts", "other/o.ts")

	if labels["src/a.ts"] != Production || labels["other/o.ts"] != Unknown {
		t.Errorf("labels = %v, want src/a.ts production and other/o.ts unknown", labels)
	}
}

func TestEachBaseOfAnExtendsArrayBringsTheBasesItExtends(t *testing.T) {
	labels := classifyTS(t, map[string]string{
		"tsconfig.json":      `{"extends":["./tsconfig.a.json"]}`,
		"tsconfig.a.json":    `{"extends":"./tsconfig.deep.json"}`,
		"tsconfig.deep.json": `{"include":["deep"]}`,
	}, "deep/d.ts", "other/o.ts")

	if labels["deep/d.ts"] != Production || labels["other/o.ts"] != Unknown {
		t.Errorf("labels = %v, want deep/d.ts production and other/o.ts unknown", labels)
	}
}

// The project analysis lists the files of a config it cannot parse as if the config were empty, so a malformed config
// is not read here at all and is not parity-tested; what is pinned is that it does not hide the configs after it.
func TestAMalformedConfigDoesNotStopTheConfigsAfterItFromBeingRead(t *testing.T) {
	labels := classifyTS(t, map[string]string{
		"a/tsconfig.json": `{ this is not json`,
		"b/tsconfig.json": `{"include":["src"]}`,
	}, "b/src/x.ts")

	if labels["b/src/x.ts"] != Production {
		t.Errorf("b/src/x.ts = %q, want %q: a/tsconfig.json sorts first and cannot be read, b/tsconfig.json can", labels["b/src/x.ts"], Production)
	}
}
