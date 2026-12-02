package projectmodel

import "testing"

func TestIncludeMatchesReachesWhatTheTSConfigIncludeReaches(t *testing.T) {
	cases := []struct {
		pattern, rel string
		want         bool
	}{
		{"src", "src/a.ts", true},
		{"src", "src/legacy/old.ts", true},
		{"./src", "src/a.ts", true},
		{"src/**/*", "src/deep/a.ts", true},
		{"src/*.ts", "src/a.ts", true},
		{"src/*.ts", "src/deep/a.ts", false},
		{"src/main.tsx", "src/main.tsx", true},
		{"src/main.tsx", "src/other.tsx", false},
		{"**/*", "scripts/x.ts", true},
		{"src", "scripts/x.ts", false},
	}
	for _, tc := range cases {
		if got := includeMatches(tc.pattern, tc.rel); got != tc.want {
			t.Errorf("includeMatches(%q, %q) = %v, want %v", tc.pattern, tc.rel, got, tc.want)
		}
	}
}
