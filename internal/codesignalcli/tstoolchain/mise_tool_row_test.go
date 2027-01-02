package tstoolchain

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// miseTomlMinVersionPattern extracts mise.toml's min_version value, e.g.
// `min_version = "2026.9.5"` -> "2026.9.5".
var miseTomlMinVersionPattern = regexp.MustCompile(`(?m)^min_version\s*=\s*"([^"]+)"`)

// ciJobPattern splits a workflow's jobs: a job key is the only line indented by two spaces that ends in a colon.
var ciJobPattern = regexp.MustCompile(`(?m)^  ([A-Za-z0-9_-]+):\s*$`)

var ciMiseVersionPattern = regexp.MustCompile(`(?m)^\s+version:\s*"(\d{4}\.\d+\.\d+)"`)

func ciJobs(t *testing.T) map[string]string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "..", ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatalf("reading ci.yml: %v", err)
	}
	keys := ciJobPattern.FindAllSubmatchIndex(data, -1)
	jobs := map[string]string{}
	for i, key := range keys {
		end := len(data)
		if i+1 < len(keys) {
			end = keys[i+1][0]
		}
		jobs[string(data[key[2]:key[3]])] = string(data[key[1]:end])
	}
	return jobs
}

// TestEveryAcceptedMiseYearHasItsOwnCILeg holds the accepted years to their proof: a year with no leg that pins one of
// its releases and runs the real-mise specs is a year Coach accepts on nobody's evidence.
func TestEveryAcceptedMiseYearHasItsOwnCILeg(t *testing.T) {
	jobs := ciJobs(t)
	var proven []string
	for _, year := range miseSupportedYears {
		job := jobs["real-mise-"+year]
		pin := ciMiseVersionPattern.FindStringSubmatch(job)
		if pin == nil || !strings.HasPrefix(pin[1], year+".") {
			t.Errorf("mise %s is accepted but job real-mise-%s pins no %s release", year, year, year)
			continue
		}
		if !strings.Contains(job, "mise run real-mise-acceptance") {
			t.Errorf("job real-mise-%s does not run the real-mise specs", year)
		}
		proven = append(proven, pin[1])
	}
	if !slices.Contains(proven, miseNamedRelease) {
		t.Errorf("Coach tells a user to install mise %s, which no real-mise leg pins: %v", miseNamedRelease, proven)
	}
}

// TestRealMiseSpecFilesCarryTheLabel keeps a spec that runs a real mise in the per-year legs.
func TestRealMiseSpecFilesCarryTheLabel(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("..", "..", "..", "cmd", "coach", "*_acceptance_test.go"))
	if err != nil || len(files) == 0 {
		t.Fatalf("listing cmd/coach specs: %v (%d files)", err, len(files))
	}
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("reading %s: %v", file, err)
		}
		realMise := strings.Contains(string(data), "newTSToolchain(true)") || strings.Contains(string(data), `LookPath("mise")`)
		if realMise && !strings.Contains(string(data), `Label("real-mise"`) && !strings.Contains(string(data), `"real-mise")`) {
			t.Errorf("%s runs a real mise but has no Label(\"real-mise\")", filepath.Base(file))
		}
	}
}

// TestMiseTomlFloorIsAnAcceptedRelease keeps mise.toml's own floor inside the accepted years.
func TestMiseTomlFloorIsAnAcceptedRelease(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "mise.toml"))
	if err != nil {
		t.Fatalf("reading mise.toml: %v", err)
	}
	m := miseTomlMinVersionPattern.FindSubmatch(data)
	if m == nil || !isMiseToolVersionInRow(string(m[1])) {
		t.Errorf("mise.toml min_version is not a release Coach accepts (years %v)", miseSupportedYears)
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
