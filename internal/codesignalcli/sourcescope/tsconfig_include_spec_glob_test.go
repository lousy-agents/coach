package sourcescope

import "testing"

func TestIncludeSpecGlobReadsALastComponentAsAFileOnlyByAWildcardOrAnExtension(t *testing.T) {
	cases := []struct{ spec, want string }{
		{"src", "src/**/*"},
		{".config", ".config/**/*"},
		{"./.config/", ".config/**/*"},
		{".config.d", ".config.d/**/*"},
		{".config.ts", ".config.ts/**/*"},
		{".a.b", ".a.b/**/*"},
		{"x/.config.d", "x/.config.d/**/*"},
		{"pkg.v2", "pkg.v2"},
		{"x.", "x."},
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
