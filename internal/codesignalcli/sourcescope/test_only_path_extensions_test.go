package sourcescope

import "testing"

// The single test classifier the project analysis is handed names a test by its extension and its name: the module-specific
// forms of .ts name a test as .ts does, and the JavaScript forms do not, because Coach analyses TypeScript only.
func TestIsTestOnlyPathNamesTheModuleSpecificTypeScriptExtensions(t *testing.T) {
	tests := []struct {
		path string
		want bool
	}{
		{"src/a.test.mts", true},
		{"src/a.spec.cts", true},
		{"src/__tests__/a.mts", true},
		{"src/a.mts", false},
		{"src/a.cts", false},
		{"src/a.test.mjs", false},
		{"src/a.test.cjs", false},
		{"src/a.test.ts", true},
		{"src/a_test.go", true},
	}
	for _, test := range tests {
		if got := IsTestOnlyPath(test.path); got != test.want {
			t.Errorf("IsTestOnlyPath(%q) = %v, want %v", test.path, got, test.want)
		}
	}
}
