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
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			directory := filepath.Join(root, "dir")
			for _, name := range []string{"dir/custom.json", "dir/tsconfig.json", "outer.json"} {
				if err := os.MkdirAll(filepath.Dir(filepath.Join(root, name)), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(root, name), []byte("{}"), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.MkdirAll(filepath.Join(directory, "sub"), 0o755); err != nil {
				t.Fatal(err)
			}
			if tc.manifest != "" {
				if err := os.WriteFile(filepath.Join(directory, "package.json"), []byte(tc.manifest), 0o644); err != nil {
					t.Fatal(err)
				}
			}

			want := filepath.Join(directory, filepath.FromSlash(tc.want))
			if got := directoryTSConfigTarget(directory); got != filepath.Clean(want) {
				t.Errorf("directoryTSConfigTarget = %q, want %q", got, filepath.Clean(want))
			}
		})
	}
}
