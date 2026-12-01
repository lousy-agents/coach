package sourcescope

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAReferenceEndingInJSONNamesAFileWhateverItsCaseNeverADirectory(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "app.JSON"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "app.JSON", "tsconfig.json"), []byte(`{}`), 0o644); err != nil {
		t.Fatal(err)
	}
	resolvedRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		t.Fatal(err)
	}

	if _, ok := resolveTSConfigReference(resolvedRoot, resolvedRoot, tsReference{Path: "./app.JSON"}); ok {
		t.Error("a reference ending in .JSON is a file, which the project analysis is not sent, so the directory's tsconfig.json is not read")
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
