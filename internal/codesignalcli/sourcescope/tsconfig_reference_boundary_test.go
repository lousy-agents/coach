package sourcescope

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveTSConfigReferenceStaysInsideTheSnapshot(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	for dir, content := range map[string]string{filepath.Join(root, "inside"): "{}", outside: "{}"} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "tsconfig.json"), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(outside, filepath.Join(root, "escape")); err != nil {
		t.Fatal(err)
	}
	resolvedRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		reference string
		want      bool
	}{
		{"inside", true},
		{"./inside/tsconfig.json", true},
		{"escape", false},
		{"../" + filepath.Base(outside), false},
		{"missing", false},
		{"", false},
	}
	for _, tc := range cases {
		if _, ok := resolveTSConfigReference(resolvedRoot, resolvedRoot, tsReference{Path: tc.reference}); ok != tc.want {
			t.Errorf("resolveTSConfigReference(%q) ok = %v, want %v", tc.reference, ok, tc.want)
		}
	}
}
