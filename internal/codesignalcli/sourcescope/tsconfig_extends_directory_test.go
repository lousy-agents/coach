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
		{"a directory reads its tsconfig.json", `{"tsconfig":"./sub"}`, "sub/tsconfig.json"},
		{"a trailing slash is only the directory", `{"tsconfig":"./both/"}`, "both/tsconfig.json"},
		{"the .json file is read before the directory", `{"tsconfig":"./both"}`, "both.json"},
		{"a name ending in .json that is a directory reads its tsconfig.json", `{"tsconfig":"./dotjson.json"}`, "dotjson.json/tsconfig.json"},
		{"a name ending in .json is read with .json added when it is not there", `{"tsconfig":"./only.json"}`, "only.json.json"},
		{"an extensionless file is not read", `{"tsconfig":"./plain"}`, "tsconfig.json"},
		{"the repository root is its tsconfig.json", `{"tsconfig":".."}`, "../tsconfig.json"},
		{"an upper-case .JSON is not read", `{"tsconfig":"./Upper.JSON"}`, "tsconfig.json"},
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
	files := map[string]string{
		"dir/custom.json": "{}", "dir/tsconfig.json": "{}", "outer.json": "{}", "tsconfig.json": "{}",
		"dir/sub/tsconfig.json": "{}", "dir/both.json": "{}", "dir/both/tsconfig.json": "{}", "dir/dotjson.json/tsconfig.json": "{}",
		"dir/only.json.json": "{}", "dir/plain": "{}", "dir/Upper.JSON": "{}",
	}
	if manifest != "" {
		files["dir/package.json"] = manifest
	}
	for name, content := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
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
