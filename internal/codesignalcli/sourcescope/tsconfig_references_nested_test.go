package sourcescope

import "testing"

func TestNestedTSConfigsInNodeModulesAndDotDirectoriesSelectNothing(t *testing.T) {
	labels := classifyTS(t, map[string]string{
		"tsconfig.json":                  `{"include":["src"]}`,
		"node_modules/pkg/tsconfig.json": `{"include":["."]}`,
		".config/tsconfig.json":          `{"include":["."]}`,
		"packages/.hidden/tsconfig.json": `{"include":["."]}`,
	}, "src/a.ts", "node_modules/pkg/p.ts", ".config/c.ts", "packages/.hidden/h.ts")

	want := map[string]string{"src/a.ts": Production, "node_modules/pkg/p.ts": Unknown, ".config/c.ts": Unknown, "packages/.hidden/h.ts": Unknown}
	for path, label := range want {
		if labels[path] != label {
			t.Errorf("%s = %q, want %q", path, labels[path], label)
		}
	}
}

func TestANestedTSConfigWithoutARootConfigSelectsItsOwnFiles(t *testing.T) {
	labels := classifyTS(t, map[string]string{
		"packages/app/tsconfig.json": `{"include":["src"]}`,
	}, "packages/app/src/a.ts", "src/b.ts")

	if labels["packages/app/src/a.ts"] != Production || labels["src/b.ts"] != Unknown {
		t.Errorf("labels = %v, want the nested config's file production and the other unknown", labels)
	}
}
