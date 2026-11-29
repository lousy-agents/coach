package evalharness

import (
	"encoding/json"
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
	output, err := runIn(work, nil, "", coach, args...)
	status := antipatternExit(err)
	if status != 0 && status != coachIncomplete {
		return scanResult{}, coachRunError{fmt.Sprintf("fixture %s: coach failed: %v: %s", label, err, strings.TrimSpace(output))}
	}
	report, err := readReport(output)
	if err != nil {
		return scanResult{}, fmt.Errorf("fixture %s: %v", label, err)
	}
	if refusal := report.globalCompilerRefusal("fixture " + label); refusal != "" {
		return scanResult{}, fmt.Errorf("%s", refusal)
	}
	return scanResult{scan: strings.Join(args, " "), findings: *report.Signals, complete: status == 0, diagnostics: report.kinds()}, nil
}

// coachReport is the part of a coach report the table reads.
type coachReport struct {
	Signals     *[]observedFinding `json:"signals"`
	Diagnostics []struct {
		Kind string `json:"kind"`
	} `json:"diagnostics"`
	Provenance struct {
		Runtime struct {
			CompilerOrigin string `json:"compiler_origin"`
		} `json:"runtime"`
	} `json:"project_provenance"`
}

// globalCompilerOrigin is what coach reports when it resolved the TypeScript compiler from the machine's mise and not from
// the project, which the run refuses: the pinned compiler is copied into the tree, so a scan that did not use it
// depends on the machine (design section 8, isolation step 1).
const globalCompilerOrigin = "mise_global"

// globalCompilerRefusal is the message of the refusal for a scan labelled label, or "" when its compiler did not come from the
// machine's mise.
func (r coachReport) globalCompilerRefusal(label string) string {
	if r.Provenance.Runtime.CompilerOrigin != globalCompilerOrigin {
		return ""
	}
	return fmt.Sprintf("%s: coach resolved the TypeScript compiler from the machine's mise (compiler_origin %s), not the pinned compiler installed in the tree, so the scan depends on the machine", label, globalCompilerOrigin)
}

func (r coachReport) kinds() []string {
	kinds := []string{}
	for _, diagnostic := range r.Diagnostics {
		kinds = append(kinds, diagnostic.Kind)
	}
	return kinds
}

func readReport(report string) (coachReport, error) {
	var parsed coachReport
	if err := json.Unmarshal([]byte(report), &parsed); err != nil {
		return coachReport{}, fmt.Errorf("the coach report is not JSON: %v", err)
	}
	if parsed.Signals == nil {
		return coachReport{}, fmt.Errorf("the coach report has no signals key")
	}
	return parsed, nil
}

// coachRunError is a scan that coach itself failed, as eval-detection tells from an input it cannot use.
type coachRunError struct{ message string }

func (e coachRunError) Error() string { return e.message }
