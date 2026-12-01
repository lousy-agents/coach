package sourcescope

import "testing"

func TestWrittenAsAbsoluteIsTheProjectAnalysisTestOfAReferenceThatNamesNoConfigHere(t *testing.T) {
	cases := []struct {
		path string
		want bool
	}{
		{"/x", true},
		{"C:/x", true},
		{`C:\x`, true},
		{"c:/x", true},
		{"C:", false},
		{"C:x", false},
		{"ab/x", false},
		{"1:/x", false},
		{"x/y", false},
		{"", false},
		{`\x`, false},
	}
	for _, tc := range cases {
		if got := writtenAsAbsolute(tc.path); got != tc.want {
			t.Errorf("writtenAsAbsolute(%q) = %v, want %v", tc.path, got, tc.want)
		}
	}
}
