package main_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var (
	antipatternCoachOnce sync.Once
	antipatternCoachPath string
)

// antipatternCoach is the coach built from this checkout, once per run.
func antipatternCoach() string {
	antipatternCoachOnce.Do(func() {
		antipatternCoachPath = filepath.Join(buildDir, "coach-antipatterns")
		build := exec.Command("go", "build", "-o", antipatternCoachPath, "./cmd/coach")
		build.Dir = repositoryRoot()
		output, err := build.CombinedOutput()
		Expect(err).NotTo(HaveOccurred(), string(output))
	})
	return antipatternCoachPath
}

const (
	validMain = "package main\n\nfunc main() {}\n"
	validMod  = "module example.com/fixture\n\ngo 1.26.0\n"
)

// cannedCoach is a coach that prints the report.json in the directory it is run in, so that each variant carries the
// report the real coach would give it.
func cannedCoach() string {
	path := filepath.Join(GinkgoT().TempDir(), "coach")
	Expect(os.WriteFile(path, []byte("#!/bin/sh\ncat report.json\nexit $(cat exit_code 2>/dev/null || echo 0)\n"), 0o755)).To(Succeed())
	return path
}

// incompleteVariant is a variant whose scan reports incomplete coverage: coach exits 3, as --fail-on-incomplete-coverage does.
func incompleteVariant(report string) map[string]string {
	withDiagnostic := strings.TrimSuffix(report, "}") + `,"diagnostics":[{"kind":"project_coverage_incomplete"}]}`
	return variantFiles(withDiagnostic, map[string]string{"exit_code": "3"})
}

func reportOf(signals ...string) string {
	var entries []string
	for _, signal := range signals {
		parts := strings.SplitN(signal, "|", 3)
		entries = append(entries, `{"rule_id":"`+parts[0]+`","path":"`+parts[1]+`","subject":"`+parts[2]+`"}`)
	}
	return `{"signals":[` + strings.Join(entries, ",") + `]}`
}

func variantFiles(report string, extra map[string]string) map[string]string {
	files := map[string]string{"go.mod": validMod, "main.go": validMain, "report.json": report}
	for name, content := range extra {
		files[name] = content
	}
	return files
}

// writeFixture writes fixtures/<id>/{expect.json,bad,good}; an empty expect writes no expect.json.
func writeFixture(root, id, expect string, bad, good map[string]string) {
	dir := filepath.Join(root, id)
	if expect != "" {
		Expect(os.MkdirAll(dir, 0o755)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(dir, "expect.json"), []byte(expect), 0o644)).To(Succeed())
	}
	for variant, files := range map[string]map[string]string{"bad": bad, "good": good} {
		for name, content := range files {
			target := filepath.Join(dir, variant, name)
			Expect(os.MkdirAll(filepath.Dir(target), 0o755)).To(Succeed())
			Expect(os.WriteFile(target, []byte(content), 0o644)).To(Succeed())
		}
	}
}

const layerExpect = `{"id":"layer","name":"Layer breach","source":"Martin","seed":"none","status":"covered",
 "expect":{"bad":[{"rule_id":"architecture.layer_violation","path":"internal/domain/order.go","subject":"architecture.layer_violation:internal/domain->internal/infra"}],"good":"none"}}`

var layerSignal = "architecture.layer_violation|internal/domain/order.go|architecture.layer_violation:internal/domain->internal/infra"

func runAntipatterns(fixtures, coach string, extraArgs ...string) generateOutcome {
	return runAntipatternsWith(nil, fixtures, coach, extraArgs...)
}

// runAntipatternsWith runs the command with extra environment entries after the caller's own.
func runAntipatternsWith(env []string, fixtures, coach string, extraArgs ...string) generateOutcome {
	args := []string{"antipatterns", "--fixtures", fixtures}
	if coach != "" {
		args = append(args, "--coach", coach)
	}
	cmd := exec.Command(coachEvalBinary, append(args, extraArgs...)...)
	cmd.Env = append(os.Environ(), env...)
	return runGenerateCommand(cmd)
}

// variantOutcome is what the runner reports for one variant of a fixture.
type variantOutcome struct {
	Result           string   `json:"result"`
	Scan             string   `json:"scan"`
	CoverageComplete bool     `json:"coverage_complete"`
	Diagnostics      []string `json:"diagnostics"`
}

type fixtureOutcome struct {
	ID     string         `json:"id"`
	Status string         `json:"status"`
	Bad    variantOutcome `json:"bad"`
	Good   variantOutcome `json:"good"`
	Fire   variantOutcome `json:"fire"`
}

// variants is the variants the fixture has: a fire fixture has its fire variant and no bad or good one.
func (f fixtureOutcome) variants() []variantOutcome {
	if f.Fire.Result != "" {
		return []variantOutcome{f.Fire}
	}
	return []variantOutcome{f.Bad, f.Good}
}

type antipatternTable struct {
	Fixtures []fixtureOutcome `json:"fixtures"`
	Summary  struct {
		Pass       int      `json:"pass"`
		Fail       int      `json:"fail"`
		NotCovered []string `json:"not_covered"`
		Incomplete []string `json:"incomplete"`
	} `json:"summary"`
}

func decodeTable(stdout string) antipatternTable {
	var table antipatternTable
	ExpectWithOffset(1, json.Unmarshal([]byte(stdout), &table)).To(Succeed(), stdout)
	return table
}
