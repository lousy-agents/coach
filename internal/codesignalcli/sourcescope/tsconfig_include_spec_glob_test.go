package sourcescope

import "testing"

func TestIncludeSpecGlobReadsALastComponentAsAFileOnlyByAWildcardOrAnExtension(t *testing.T) {
	cases := []struct{ spec, want string }{
		{"src", "src/**/*"},
		{".config", ".config/**/*"},
		{"./.config/", ".config/**/*"},
		{"pkg.v2", "pkg.v2"},
		{"src/*.ts", "src/*.ts"},
		{"src/ap?", "src/ap?"},
		{"src/app*", "src/app*"},
		{".", "**/*"},
		{"./", "**/*"},
	}
	for _, tc := range cases {
		if got := includeSpecGlob(tc.spec); got != tc.want {
			t.Errorf("includeSpecGlob(%q) = %q, want %q", tc.spec, got, tc.want)
		}
	}
}
