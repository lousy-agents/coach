package main_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// detectionCoach is a coach that answers --version, and otherwise prints the report.json of the tree it is run in
// and exits with the status in exit_code, so that the base and the mutated tree of a fixture each carry the report
// the real coach would give them. Every call is logged to log when it is not empty.
func detectionCoach(log string) string {
	path := filepath.Join(GinkgoT().TempDir(), "coach")
	record := ""
	if log != "" {
		record = "echo \"ARGS $*\" >> " + log + "\n"
	}
	if log != "" {
		record += "echo \"NODE_MODULES $(ls node_modules 2>/dev/null | tr '\\n' ' ')\" >> " + log + "\n"
		record += "echo \"COMMITTED $(git ls-files | tr '\\n' ' ')\" >> " + log + "\n"
	}
	script := "#!/bin/sh\nif [ \"$1\" = \"--version\" ]; then echo 'coach 9.9.9-canned'; exit 0; fi\n" + record + "cat report.json\nexit $(cat exit_code 2>/dev/null || echo 0)\n"
	Expect(os.WriteFile(path, []byte(script), 0o755)).To(Succeed())
	return path
}

const detectionPolicy = `{"schema_version":"1","roots":["."],"layers":[{"name":"a","prefixes":["a"]}]}`

// detectionTree is the files of one tree of a fixture: its report, as the canned coach prints it, and the policy.
func detectionTree(report string, extra map[string]string) map[string]string {
	files := map[string]string{"report.json": report, ".lousy-agents/coach.json": detectionPolicy, "a/a.go": "package a\n"}
	for name, content := range extra {
		files[name] = content
	}
	return files
}

type detectionFixture struct {
	key      string
	language string
	rows     []string
	// source is the members of the manifest's source object, as JSON members without the braces.
	source  string
	base    map[string]string
	mutated map[string]string
}

func (f detectionFixture) manifest() string {
	language := f.language
	if language == "" {
		language = "go"
	}
	source := `"sha":"` + f.key + `"`
	if f.source != "" {
		source += "," + f.source
	}
	return `{"schema_version":"1","id":"` + f.key + `","kind":"detection_fixture","language":["` + language + `"],"source":{` + source + `},"rows":[` + strings.Join(f.rows, ",") + `]}`
}

func (f detectionFixture) write(root string) {
	dir := filepath.Join(root, f.key)
	Expect(os.MkdirAll(dir, 0o755)).To(Succeed())
	Expect(os.WriteFile(filepath.Join(dir, "manifest.json"), []byte(f.manifest()), 0o644)).To(Succeed())
	for tree, files := range map[string]map[string]string{"base": f.base, "mutated": f.mutated} {
		for name, content := range files {
			target := filepath.Join(dir, tree, name)
			Expect(os.MkdirAll(filepath.Dir(target), 0o755)).To(Succeed())
			Expect(os.WriteFile(target, []byte(content), 0o644)).To(Succeed())
		}
	}
}

const (
	violationRule    = "architecture.layer_violation"
	violationPath    = "internal/domain/order.go"
	violationSubject = "architecture.layer_violation:internal/domain->internal/infra"
	branchRule       = "complexity.branch_density"
)

func row(id, rule, expect, path, subject string, extra string) string {
	member := ""
	if extra != "" {
		member = "," + extra
	}
	return `{"row_id":"` + id + `","rule_id":"` + rule + `","expect":"` + expect + `","path":"` + path + `","subject":"` + subject + `"` + member + `}`
}

func violationRow(expect string) string {
	return row("r1", violationRule, expect, violationPath, violationSubject, "")
}

func violationSignal() string {
	return violationRule + "|" + violationPath + "|" + violationSubject
}

func branchSignal() string {
	return branchRule + "|" + violationPath + "|complexity.branch_density:order"
}

func runDetection(fixtures, coach string, extraArgs ...string) generateOutcome {
	return runDetectionWith(nil, fixtures, coach, extraArgs...)
}

func runDetectionWith(env []string, fixtures, coach string, extraArgs ...string) generateOutcome {
	args := []string{"detection", "--fixtures", fixtures}
	if coach != "" {
		args = append(args, "--coach", coach)
	}
	cmd := exec.Command(coachEvalBinary, append(args, extraArgs...)...)
	cmd.Env = append(os.Environ(), env...)
	return runGenerateCommand(cmd)
}

type detectionTable struct {
	Coach struct {
		Version       string `json:"version"`
		Configuration struct {
			Policy string `json:"policy"`
			Scan   string `json:"scan"`
		} `json:"configuration"`
	} `json:"coach"`
	Fixtures []struct {
		ID         string            `json:"id"`
		Source     string            `json:"source"`
		Language   string            `json:"language"`
		BaseSHA    string            `json:"base_sha"`
		MutatedSHA string            `json:"mutated_sha"`
		Result     string            `json:"result"`
		Detail     string            `json:"detail"`
		BaseFP     *[]string         `json:"coach_base_fp"`
		Variants   map[string]string `json:"variants"`
	} `json:"fixtures"`
	Rules []struct {
		RuleID      string `json:"rule_id"`
		Source      string `json:"source"`
		Status      string `json:"status"`
		Reason      string `json:"reason"`
		Fire        int    `json:"fire"`
		MustNotFire int    `json:"must_not_fire"`
		KnownMiss   int    `json:"known_miss"`
		Contested   int    `json:"contested"`
		Result      string `json:"result"`
	} `json:"rules"`
	WithoutRule []struct {
		ID     string `json:"id"`
		Reason string `json:"reason"`
	} `json:"anti_patterns_without_rule"`
	SkippedCacheEntries int `json:"skipped_cache_entries"`
	Summary             struct {
		Pass            int      `json:"pass"`
		Fail            int      `json:"fail"`
		RulesCovered    int      `json:"rules_covered"`
		RulesNotCovered []string `json:"rules_not_covered"`
	} `json:"summary"`
}

func decodeDetection(stdout string) detectionTable {
	var table detectionTable
	ExpectWithOffset(1, json.Unmarshal([]byte(stdout), &table)).To(Succeed(), stdout)
	return table
}

func ruleOf(table detectionTable, id string) int {
	for index, rule := range table.Rules {
		if rule.RuleID == id {
			return index
		}
	}
	Fail("the table has no rule " + id)
	return -1
}

// incompleteCoach is a coach whose every scan ends as --fail-on-incomplete-coverage says an incomplete one does: the report
// with a coverage diagnostic, and exit status 3. It is a fake of its own so that no other case shares its behaviour.
func incompleteCoach() string {
	path := filepath.Join(GinkgoT().TempDir(), "coach")
	script := "#!/bin/sh\nif [ \"$1\" = \"--version\" ]; then echo 'coach 9.9.9-canned'; exit 0; fi\ncat <<'REPORT'\n" +
		`{"signals":[],"diagnostics":[{"kind":"project_coverage_incomplete"}]}` + "\nREPORT\nexit 3\n"
	Expect(os.WriteFile(path, []byte(script), 0o755)).To(Succeed())
	return path
}

// crashingCoach is a coach whose every scan fails with status 1 and prints no report, as a coach does when it cannot run.
func crashingCoach() string {
	path := filepath.Join(GinkgoT().TempDir(), "coach")
	script := "#!/bin/sh\nif [ \"$1\" = \"--version\" ]; then echo 'coach 9.9.9-canned'; exit 0; fi\necho 'coach: cannot read the repository' >&2\nexit 1\n"
	Expect(os.WriteFile(path, []byte(script), 0o755)).To(Succeed())
	return path
}
