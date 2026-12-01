package sourcescope

import (
	"os"
	"path/filepath"
	"testing"
)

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

// TypeScript reads a config it cannot parse as an empty one, so the project analysis lists the default include for it;
// source scope reads it the same way and never labels a listed file unknown.
func TestAnUnparseableConfigIsReadAsAnEmptyConfigAndDoesNotHideTheConfigsAfterIt(t *testing.T) {
	labels := classifyTS(t, map[string]string{
		"a/tsconfig.json": `{ this is not json`,
		"b/tsconfig.json": `{"include":["src"]}`,
	}, "a/src/y.ts", "b/src/x.ts", "b/other/z.ts")

	want := map[string]string{"a/src/y.ts": Production, "b/src/x.ts": Production, "b/other/z.ts": Unknown}
	for path, label := range want {
		if labels[path] != label {
			t.Errorf("%s = %q, want %q", path, labels[path], label)
		}
	}
}

// A tsconfig.json that is a symlink to a directory cannot be read, and the configs after it are still read.
func TestAConfigThatCannotBeReadDoesNotStopTheConfigsAfterIt(t *testing.T) {
	root := t.TempDir()
	for path, content := range map[string]string{"a/real/keep.txt": "", "b/tsconfig.json": `{"include":["src"]}`} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(root, path)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, path), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(filepath.Join(root, "a", "real"), filepath.Join(root, "a", "tsconfig.json")); err != nil {
		t.Fatal(err)
	}

	set, ok, err := loadTSConfigSet(root)

	if err != nil || !ok || len(set) != 1 || !set.selects("b/src/x.ts") {
		t.Errorf("loadTSConfigSet() = (%v, %v, %v), want only b/tsconfig.json read, selecting b/src/x.ts", set, ok, err)
	}
}
