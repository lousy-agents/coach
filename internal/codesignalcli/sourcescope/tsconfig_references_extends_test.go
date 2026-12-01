package sourcescope

import "testing"

// tsconfig.app.json is not named tsconfig.json, so the walk does not find it and only a reference reaches it.
func TestReferencedConfigInheritsFromItsExtendsRelativeToTheBasesDirectory(t *testing.T) {
	labels := classifyTS(t, map[string]string{
		"tsconfig.json":         `{"files":[],"references":[{"path":"pkg/tsconfig.app.json"}]}`,
		"pkg/tsconfig.app.json": `{"extends":"../tsconfig.base.json"}`,
		"tsconfig.base.json":    `{"include":["lib"]}`,
	}, "lib/a.ts", "pkg/lib/a.ts", "other/a.ts")

	// The base's include is relative to the base's directory, the repository root, not to the referencing pkg.
	want := map[string]string{"lib/a.ts": Production, "pkg/lib/a.ts": Unknown, "other/a.ts": Unknown}
	for path, label := range want {
		if labels[path] != label {
			t.Errorf("%s = %q, want %q", path, labels[path], label)
		}
	}
}

// tsconfig.app.json is not named tsconfig.json, so the walk does not find it and only a reference can reach it.
func TestReferencesAreNotInheritedThroughExtends(t *testing.T) {
	labels := classifyTS(t, map[string]string{
		"tsconfig.json":         `{"extends":"./tsconfig.base.json","include":["a"]}`,
		"tsconfig.base.json":    `{"references":[{"path":"pkg/tsconfig.app.json"}]}`,
		"pkg/tsconfig.app.json": `{"include":["src"]}`,
	}, "a/a.ts", "pkg/src/p.ts")

	if labels["pkg/src/p.ts"] != Unknown {
		t.Errorf("pkg/src/p.ts = %q, want %q: a base's references are not the extender's", labels["pkg/src/p.ts"], Unknown)
	}
	if labels["a/a.ts"] != Production {
		t.Errorf("a/a.ts = %q, want %q", labels["a/a.ts"], Production)
	}
}

func TestAReferenceReachesAConfigTheWalkDoesNotFindByName(t *testing.T) {
	labels := classifyTS(t, map[string]string{
		"tsconfig.json":         `{"files":[],"references":[{"path":"pkg/tsconfig.app.json"}]}`,
		"pkg/tsconfig.app.json": `{"include":["src"]}`,
	}, "pkg/src/p.ts")

	if labels["pkg/src/p.ts"] != Production {
		t.Errorf("pkg/src/p.ts = %q, want %q", labels["pkg/src/p.ts"], Production)
	}
}
