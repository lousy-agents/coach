package sourcescope

import "testing"

// IsTestOnlyPath is handed to the project analysis and to the authoring preview. The Go project analysis prunes testdata
// by itself, so a Go file there changes nothing for it; only the authoring preview's source list would change, so the
// file-local label (isGoTestOnlyPath) and this answer differ on purpose until that is decided separately.
func TestIsTestOnlyPathLeavesGoUnderTestdataToTheProjectAnalysis(t *testing.T) {
	cases := []struct {
		path               string
		wantTestOnlyPath   bool
		wantFileLocalLabel bool
	}{
		{"pkg/a_test.go", true, true},
		{"testdata/x/x.go", false, true},
		{"pkg/a.go", false, false},
		{"mytestdata/x.go", false, false},
	}
	for _, tc := range cases {
		if got := IsTestOnlyPath(tc.path); got != tc.wantTestOnlyPath {
			t.Errorf("IsTestOnlyPath(%q) = %v, want %v", tc.path, got, tc.wantTestOnlyPath)
		}
		if got := isGoTestOnlyPath(tc.path); got != tc.wantFileLocalLabel {
			t.Errorf("isGoTestOnlyPath(%q) = %v, want %v", tc.path, got, tc.wantFileLocalLabel)
		}
	}
}
