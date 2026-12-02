package sourcescope

import "testing"

// The project analysis is handed IsTestOnlyPath, and it reads a Go file under testdata through its own skipped-directory
// rule: a file there that cannot be read is named as the reason a root analysed nothing. Calling it test-only would drop
// it from that account, which the file-local label (isGoTestOnlyPath) does not.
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
