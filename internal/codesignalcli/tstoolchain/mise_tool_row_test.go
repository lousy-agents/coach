package tstoolchain

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

// miseTomlMinVersionPattern extracts mise.toml's min_version value, e.g.
// `min_version = "2026.9.5"` -> "2026.9.5".
var miseTomlMinVersionPattern = regexp.MustCompile(`(?m)^min_version\s*=\s*"([^"]+)"`)

// TestMiseToolSupportedCalverYearTracksMiseToml guards against the row's
// year silently drifting from mise.toml's min_version after a bump: it reads
// the repository's actual mise.toml and derives the year from its
// min_version, rather than comparing against a second hardcoded literal, so
// a real mise.toml bump makes this test fail rather than staying green
// alongside the drift it exists to catch.
func TestMiseToolSupportedCalverYearTracksMiseToml(t *testing.T) {
	path := filepath.Join("..", "..", "..", "mise.toml")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading %s: %v", path, err)
	}
	m := miseTomlMinVersionPattern.FindSubmatch(data)
	if m == nil {
		t.Fatalf("%s has no `min_version = \"...\"` line; update this test to match its new format", path)
	}
	year, ok := miseCalverYear(string(m[1]))
	if !ok {
		t.Fatalf("mise.toml min_version %q is not a parseable calver version (want YYYY.M.P)", string(m[1]))
	}
	if miseToolSupportedCalverYear != year {
		t.Errorf("miseToolSupportedCalverYear = %q, want %q (mise.toml min_version's year)", miseToolSupportedCalverYear, year)
	}
}

// TestMiseTomlMinVersionYearExtraction covers the extraction helper's
// failure modes directly (missing/malformed min_version), independent of
// the real mise.toml's current contents.
func TestMiseTomlMinVersionYearExtraction(t *testing.T) {
	cases := []struct {
		name     string
		toml     string
		wantYear string
		wantOK   bool
	}{
		{"pinned calver min_version", `min_version = "2026.9.5"` + "\n", "2026", true},
		{"no min_version line", "[tools]\ngo = \"1.27.1\"\n", "", false},
		{"min_version value has no calver separator", `min_version = "2026"` + "\n", "", false},
		{"min_version value is non-numeric", `min_version = "vnext.1.0"` + "\n", "", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			checkMiseTomlMinVersionYearExtraction(t, tc)
		})
	}
}

func TestIsMiseToolVersionInRow(t *testing.T) {
	cases := []struct {
		name    string
		version string
		want    bool
	}{
		{"matches the pinned year, patch zero", "2026.1.0", true},
		{"matches the pinned year, exact tested release", "2026.9.5", true},
		{"matches the pinned year, later patch", "2026.12.0", true},
		{"older calver year is outside the row", "2025.12.1", false},
		{"the 2027 releases are inside the row", "2027.1.0", true},
		{"a year after the accepted ones is outside the row", "2028.1.0", false},
		{"empty version is outside the row", "", false},
		{"missing calver separator is outside the row", "2026", false},
		{"non-numeric year is outside the row", "vnext.1.0", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			checkIsMiseToolVersionRow(t, tc)
		})
	}
}

func checkMiseTomlMinVersionYearExtraction(t *testing.T, tc struct {
	name     string
	toml     string
	wantYear string
	wantOK   bool
}) {
	m := miseTomlMinVersionPattern.FindSubmatch([]byte(tc.toml))
	var year string
	var ok bool
	if m != nil {
		year, ok = miseCalverYear(string(m[1]))
	}
	if ok != tc.wantOK || year != tc.wantYear {
		t.Errorf("extraction of %q = (%q, %v), want (%q, %v)", tc.toml, year, ok, tc.wantYear, tc.wantOK)
	}
}

func checkIsMiseToolVersionRow(t *testing.T, tc struct {
	name    string
	version string
	want    bool
}) {
	if got := isMiseToolVersionInRow(tc.version); got != tc.want {
		t.Errorf("isMiseToolVersionInRow(%q) = %v, want %v", tc.version, got, tc.want)
	}
}
