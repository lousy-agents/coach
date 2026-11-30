package evalharness

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const policyPath = ".lousy-agents/coach.json"

// observedFinding is a signal Coach reported on a variant.
type observedFinding struct {
	RuleID         string `json:"rule_id"`
	Path           string `json:"path"`
	Subject        string `json:"subject"`
	Confidence     string `json:"confidence,omitempty"`
	Recommendation string `json:"recommendation,omitempty"`
}

func (f observedFinding) key() findingKey { return findingKey{f.RuleID, f.Path, f.Subject} }

// scanResult is what scanning one variant found, and the arguments that found it.
type scanResult struct {
	scan        string
	findings    []observedFinding
	complete    bool
	diagnostics []string
}

// coachIncomplete is the exit status of coach codesignal --fail-on-incomplete-coverage when coverage was incomplete.
const coachIncomplete = 3

// scanVariant copies a variant, checks that it is a valid program of its language, commits it, and scans its baseline.
func scanVariant(coach, fixture, variant string, valid validity) (scanResult, error) {
	work, err := os.MkdirTemp("", "coach-eval-antipattern")
	if err != nil {
		return scanResult{}, err
	}
	defer os.RemoveAll(work)
	label := filepath.Base(fixture) + "/" + filepath.Base(variant)
	if err := materialise(variant, work); err != nil {
		return scanResult{}, fmt.Errorf("fixture %s: %v", label, err)
	}
	if err := valid.check(work); err != nil {
		return scanResult{}, fmt.Errorf("fixture %s: %v", label, err)
	}
	if err := commitAll(work); err != nil {
		return scanResult{}, fmt.Errorf("fixture %s: %v", label, err)
	}
	args := []string{"codesignal", "--baseline", "--no-interactive", "--fail-on-incomplete-coverage", "--format", "json"}
	if language := valid.projectLanguage(); language != "" {
		args = append(args, "--project-language", language)
	}
	if _, err := os.Stat(filepath.Join(work, policyPath)); err == nil {
		args = append(args, "--project-config", policyPath)
	}
	stdout, stderr, err := runSplit(work, coach, args...)
	status := antipatternExit(err)
	if status != 0 && status != coachIncomplete {
		return scanResult{}, coachRunError{fmt.Sprintf("fixture %s: coach failed: %v: %s", label, err, strings.TrimSpace(stderr+stdout))}
	}
	report, err := readReport(stdout)
	if err != nil {
		return scanResult{}, fmt.Errorf("fixture %s: %v", label, err)
	}
	if refusal := report.globalCompilerRefusal("fixture " + label); refusal != "" {
		return scanResult{}, fmt.Errorf("%s", refusal)
	}
	return scanResult{scan: strings.Join(args, " "), findings: *report.Signals, complete: status == 0, diagnostics: report.kinds()}, nil
}

// coachRunError is a scan that coach itself failed, as eval-detection tells from an input it cannot use.
type coachRunError struct{ message string }

func (e coachRunError) Error() string { return e.message }
