package sourcescope

import (
	"os"
	"path/filepath"
	"testing"
)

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
