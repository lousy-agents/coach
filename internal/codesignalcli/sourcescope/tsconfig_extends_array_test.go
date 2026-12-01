package sourcescope

import "testing"

func TestAReferenceToAFileEndingInJSONIsMatchedWithoutRegardToCase(t *testing.T) {
	labels := classifyTS(t, map[string]string{
		"tsconfig.json":         `{"files":[],"references":[{"path":"./app/tsconfig.app.JSON"}]}`,
		"app/tsconfig.app.JSON": `{"include":["**/*"]}`,
	}, "app/a.ts")

	if labels["app/a.ts"] != Production {
		t.Errorf("app/a.ts = %q, want %q: a reference ending in .JSON names a file, as the project analysis reads it", labels["app/a.ts"], Production)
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
