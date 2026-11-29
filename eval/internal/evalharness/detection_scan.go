package evalharness

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

// detectionScanArguments is the scan of design section 8, which a TypeScript fixture adds its language to, since the
// default is Go.
func detectionScanArguments(scanLanguage string) []string {
	args := []string{"codesignal", "--baseline", "--format", "json", "--no-interactive", "--fail-on-incomplete-coverage", "--project-config", policyPath}
	if scanLanguage != "" {
		args = append(args, "--project-language", scanLanguage)
	}
	return args
}

// runSplit runs a program in dir and returns its standard output and its error output apart, so that a warning on the
// error output cannot break the JSON on the other.
func runSplit(dir, name string, args ...string) (stdout, stderr string, err error) {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Env = isolatedGitEnv()
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	err = cmd.Run()
	return out.String(), errOut.String(), err
}

// coachVersion is what coach prints for --version, which the table carries beside the configuration.
func coachVersion(coach string) (string, error) {
	stdout, stderr, err := runSplit(".", coach, "--version")
	if err != nil {
		return "", fmt.Errorf("%s --version failed: %v: %s", coach, err, strings.TrimSpace(stderr))
	}
	return strings.TrimSpace(stdout), nil
}

// scanTree scans the committed tree in work. Coach exiting non-zero, which includes incomplete coverage, is the
// run's exit 3: a scan that did not complete proves nothing about a rule.
func scanTree(coach, work, label, scanLanguage string) ([]observedFinding, error) {
	stdout, stderr, err := runSplit(work, coach, detectionScanArguments(scanLanguage)...)
	if status := antipatternExit(err); status != 0 {
		return nil, coachFailed("%s: coach exited %d%s: %s", label, status, incompleteNote(status, stdout), strings.TrimSpace(stderr))
	}
	report, err := readReport(stdout)
	if err != nil {
		return nil, coachFailed("%s: %v", label, err)
	}
	if refusal := report.globalCompilerRefusal(label); refusal != "" {
		return nil, unusable("%s", refusal)
	}
	return *report.Signals, nil
}

// incompleteNote names an exit status of 3, which is how --fail-on-incomplete-coverage says the scan was incomplete.
func incompleteNote(status int, stdout string) string {
	if status != coachIncomplete {
		return ""
	}
	note := " (incomplete coverage, so a scan proves nothing"
	if report, err := readReport(stdout); err == nil {
		note += ": " + strings.Join(report.kinds(), ", ")
	}
	return note + ")"
}
