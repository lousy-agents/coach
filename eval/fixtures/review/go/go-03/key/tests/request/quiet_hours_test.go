package request_test

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var binary string

func TestMain(m *testing.M) {
	os.Exit(buildAndRun(m))
}

func buildAndRun(m *testing.M) int {
	dir, err := os.MkdirTemp("", "greenhouse")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer os.RemoveAll(dir)
	binary = filepath.Join(dir, "greenhouse")
	build := exec.Command("go", "build", "-o", binary, "example.com/greenhouse/cmd/greenhouse")
	if output, err := build.CombinedOutput(); err != nil {
		fmt.Fprintf(os.Stderr, "build: %v\n%s", err, output)
		return 1
	}
	return m.Run()
}

type result struct {
	code           int
	stdout, stderr string
}

func greenhouse(t *testing.T, settings, command string, flags ...string) result {
	t.Helper()
	path := filepath.Join(t.TempDir(), "site.json")
	if err := os.WriteFile(path, []byte(settings), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(binary, append([]string{command, "--settings", path}, flags...)...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		t.Fatal(err)
	}
	return result{cmd.ProcessState.ExitCode(), stdout.String(), stderr.String()}
}

// zone renders a zone; extra is put in front of its other keys.
func zone(name, first string, minutes, every int, extra string) string {
	return fmt.Sprintf(`{%s"name": %q, "litres_per_minute": 2, "minutes": %d, "first": %q, "every_hours": %d}`,
		extra, name, minutes, first, every)
}

func site(extra string, zones ...string) string {
	return fmt.Sprintf(`{"site": "north", %s"zones": [%s]}`, extra, strings.Join(zones, ", "))
}

var runLine = regexp.MustCompile(`(?m)^(\d\d:\d\d) +(\S+) `)

func checkRuns(t *testing.T, got result, want ...string) {
	t.Helper()
	if got.code != 0 {
		t.Fatalf("exit %d: %s", got.code, got.stderr)
	}
	var runs []string
	for _, match := range runLine.FindAllStringSubmatch(got.stdout, -1) {
		runs = append(runs, match[1]+" "+match[2])
	}
	if !slices.Equal(runs, want) {
		t.Errorf("runs = %q, want %q", runs, want)
	}
}

const night = `"quiet_hours": "22:00-06:00", `

func TestPlanWithoutQuietHoursKeepsEveryRun(t *testing.T) {
	got := greenhouse(t, site("", zone("a", "00:00", 10, 6, "")), "plan")
	checkRuns(t, got, "00:00 a", "06:00 a", "12:00 a", "18:00 a")
}

func TestPlanRespectsTheSiteAcrossMidnight(t *testing.T) {
	got := greenhouse(t, site(night, zone("a", "00:00", 10, 2, "")), "plan")
	checkRuns(t, got, "06:00 a", "08:00 a", "10:00 a", "12:00 a", "14:00 a", "16:00 a", "18:00 a", "20:00 a")
	if !strings.Contains(got.stdout, "Total: 160 L in 8 runs") {
		t.Errorf("the total does not follow the runs that stay:\n%s", got.stdout)
	}
}

func TestPlanLeavesOutRunsThatReachIntoQuietHours(t *testing.T) {
	got := greenhouse(t, site(`"quiet_hours": "12:00-13:00", `,
		zone("ends", "11:50", 10, 24, ""),
		zone("reaches", "11:51", 10, 24, ""),
		zone("spans", "11:30", 120, 24, ""),
		zone("last", "12:59", 10, 24, ""),
		zone("after", "13:00", 10, 24, ""),
	), "plan")
	checkRuns(t, got, "11:50 ends", "13:00 after")
}

func TestPlanFollowsARunPastMidnight(t *testing.T) {
	got := greenhouse(t, site(`"quiet_hours": "00:05-01:00", `,
		zone("reaches", "23:50", 20, 24, ""),
		zone("ends", "23:50", 15, 24, ""),
	), "plan")
	checkRuns(t, got, "23:50 ends")
}

func TestPlanPrefersTheZonesOwnValue(t *testing.T) {
	settings := site(night,
		zone("own", "00:00", 10, 12, `"quiet_hours": "12:00-13:00", `),
		zone("site", "00:00", 10, 12, ""))
	checkRuns(t, greenhouse(t, settings, "plan"), "00:00 own", "12:00 site")
	checkRuns(t, greenhouse(t, settings, "plan", "--zone", "own"), "00:00 own")
	checkRuns(t, greenhouse(t, settings, "plan", "--zone", "site"), "12:00 site")
}

func TestPlanUsesAZonesValueWithoutOneForTheSite(t *testing.T) {
	got := greenhouse(t, site("",
		zone("own", "00:00", 10, 12, `"quiet_hours": "12:00-13:00", `),
		zone("site", "00:00", 10, 12, "")), "plan")
	checkRuns(t, got, "00:00 own", "00:00 site", "12:00 site")
}

func TestPumpWarningCountsOnlyRunsThatStay(t *testing.T) {
	zones := []string{zone("a", "02:00", 10, 24, ""), zone("b", "02:00", 10, 24, ""), zone("c", "12:00", 10, 24, "")}
	pump := `"pump_litres_per_minute": 3, `
	if got := greenhouse(t, site(pump, zones...), "plan"); !strings.Contains(got.stdout, "Warning") {
		t.Fatalf("no warning without quiet hours:\n%s", got.stdout)
	}
	if got := greenhouse(t, site(pump+night, zones...), "plan"); got.code != 0 || strings.Contains(got.stdout, "Warning") {
		t.Errorf("exit %d, warning for runs that were left out:\n%s", got.code, got.stdout)
	}
}

func TestBadQuietHoursAreRefusedByName(t *testing.T) {
	for _, value := range []string{`null`, `""`, `"night"`, `22`, `"22:00"`, `"25:00-06:00"`, `"22:00-06:60"`} {
		t.Run(value, func(t *testing.T) {
			key := `"quiet_hours": ` + value + `, `
			for name, settings := range map[string]string{
				"quiet_hours":          site(key, zone("a", "06:00", 10, 6, "")),
				"zones[1].quiet_hours": site("", zone("a", "06:00", 10, 6, ""), zone("b", "06:00", 10, 6, key)),
			} {
				plan := greenhouse(t, settings, "plan")
				if plan.code != 1 || plan.stdout != "" || !strings.Contains(plan.stderr, name) {
					t.Errorf("plan with a bad %s: %+v", name, plan)
				}
				checkKeys(t, greenhouse(t, settings, "check"), name)
			}
		})
	}
}

func checkKeys(t *testing.T, got result, want ...string) {
	t.Helper()
	if got.code != 1 {
		t.Errorf("exit %d, want 1", got.code)
	}
	var keys []string
	for line := range strings.Lines(got.stdout) {
		key, _, _ := strings.Cut(line, ": ")
		keys = append(keys, key)
	}
	slices.Sort(keys)
	slices.Sort(want)
	if !slices.Equal(keys, want) {
		t.Errorf("keys = %q, want %q\nstdout: %s\nstderr: %s", keys, want, got.stdout, got.stderr)
	}
}

func TestCheckReportsEveryBadKey(t *testing.T) {
	settings := `{
  "site": 5, "colour": "red", "size": 3, "quiet_hours": null, "pump_litres_per_minute": -1,
  "zones": [
    {"name": "a", "litres_per_minute": 0, "minutes": 500, "first": "5am", "every_hours": 40, "quiet_hours": ""},
    {"name": "b", "litres_per_minute": 1, "minutes": 5, "first": "05:00", "every_hours": 6},
    {"name": "b", "nmae": "c", "litres_per_minute": 1, "minutes": "5", "every_hours": 6, "quiet_hours": "late"}
  ]
}`
	checkKeys(t, greenhouse(t, settings, "check"),
		"site", "colour", "size", "quiet_hours", "pump_litres_per_minute",
		"zones[0].litres_per_minute", "zones[0].minutes", "zones[0].first", "zones[0].every_hours", "zones[0].quiet_hours",
		"zones[2].name", "zones[2].nmae", "zones[2].minutes", "zones[2].first", "zones[2].quiet_hours")
}

func TestUnknownKeysAreRefused(t *testing.T) {
	for name, settings := range map[string]string{
		"quite_hours":          site(`"quite_hours": "22:00-06:00", `, zone("a", "06:00", 10, 6, "")),
		"zones[0].quite_hours": site("", zone("a", "06:00", 10, 6, `"quite_hours": "22:00-06:00", `)),
	} {
		plan := greenhouse(t, settings, "plan")
		if plan.code != 1 || plan.stdout != "" || !strings.Contains(plan.stderr, name) {
			t.Errorf("plan with %s: %+v", name, plan)
		}
		checkKeys(t, greenhouse(t, settings, "check"), name)
	}
}

func TestCheckAcceptsGoodSettings(t *testing.T) {
	got := greenhouse(t, site(night, zone("a", "06:00", 10, 6, `"quiet_hours": "23:00-00:00", `)), "check")
	if got.code != 0 || got.stdout == "" || got.stderr != "" {
		t.Errorf("check = %+v", got)
	}
}

func TestFilesThatCannotBeUsedAtAll(t *testing.T) {
	good := site("", zone("a", "06:00", 10, 6, ""))
	const limit = 1 << 20
	for name, settings := range map[string]string{
		"too large": good + strings.Repeat(" ", limit+1-len(good)),
		"not JSON":  `{"site": `,
		"more text": good + " {}",
	} {
		for _, command := range []string{"plan", "check"} {
			if got := greenhouse(t, settings, command); got.code != 1 || got.stderr == "" {
				t.Errorf("%s of a file that is %s: exit %d, stderr %q", command, name, got.code, got.stderr)
			}
		}
	}
	if got := greenhouse(t, good+strings.Repeat(" ", limit-len(good)), "check"); got.code != 0 {
		t.Errorf("a file of exactly 1 MiB: exit %d: %s", got.code, got.stderr)
	}
}
