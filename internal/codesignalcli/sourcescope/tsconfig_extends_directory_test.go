package sourcescope

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDirectoryTSConfigTargetReadsThePackageJSONTSConfigFieldBeforeTSConfigJSON(t *testing.T) {
	cases := []struct {
		name     string
		manifest string
		want     string
	}{
		{"no package.json", "", "tsconfig.json"},
		{"a field that names a file", `{"tsconfig":"./custom.json"}`, "custom.json"},
		{"a bare file name", `{"tsconfig":"custom.json"}`, "custom.json"},
		{"a name without .json gets it", `{"tsconfig":"./custom"}`, "custom.json"},
		{"a parent directory is allowed", `{"tsconfig":"../outer.json"}`, "../outer.json"},
		{"a backslash is a separator", `{"tsconfig":".\\custom.json"}`, "custom.json"},
		{"a file that is not there", `{"tsconfig":"./not-there.json"}`, "tsconfig.json"},
		{"a directory", `{"tsconfig":"./sub"}`, "tsconfig.json"},
		{"an empty field", `{"tsconfig":""}`, "tsconfig.json"},
		{"a field that is not a string", `{"tsconfig":5}`, "tsconfig.json"},
		{"an absolute path", `{"tsconfig":"/custom.json"}`, "tsconfig.json"},
		{"a package.json that is not JSON", `{"tsconfig":`, "tsconfig.json"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { expectDirectoryTarget(t, tc.manifest, tc.want) })
	}
}

// writeDirectoryFixture lays out dir/{custom.json,tsconfig.json,sub/}, a sibling outer.json, and dir/package.json when
// manifest is not empty, and returns dir.
func writeDirectoryFixture(t *testing.T, manifest string) string {
	t.Helper()
	root := t.TempDir()
	directory := filepath.Join(root, "dir")
	if err := os.MkdirAll(filepath.Join(directory, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{"dir/custom.json": "{}", "dir/tsconfig.json": "{}", "outer.json": "{}"}
	if manifest != "" {
		files["dir/package.json"] = manifest
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(root, filepath.FromSlash(name)), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return directory
}

func expectDirectoryTarget(t *testing.T, manifest, want string) {
	t.Helper()
	directory := writeDirectoryFixture(t, manifest)
	expected := filepath.Clean(filepath.Join(directory, filepath.FromSlash(want)))
	if got := directoryTSConfigTarget(directory); got != expected {
		t.Errorf("directoryTSConfigTarget = %q, want %q", got, expected)
	}
}
