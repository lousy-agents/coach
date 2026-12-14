package evalfreshclone

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Classify judges one coach result. A non-zero exit or a start error is a
// failure whatever stdout holds, because a partial report from a crashed run
// is not what a person was promised.
func Classify(check Check, result Result) Verdict {
	if result.StartErr != nil {
		return failure("coach did not start: %v", result.StartErr)
	}
	if result.ExitCode != 0 {
		if remedy, ok := refusalRemedy(result); ok {
			return Verdict{Outcome: OutcomeRefusal, Reason: remedy}
		}
		return failure("coach exited %d", result.ExitCode)
	}
	if check == CheckProject {
		return classifyProjectCheck(result.Stdout)
	}
	return classifyBaseline(result.Stdout)
}

// refusalRemedy recognises a coach that declined to run: exit 1 or 2, nothing on stdout, and a single stderr line
// naming what to do. Any more output and the person has to work out which line matters.
func refusalRemedy(result Result) (string, bool) {
	if result.ExitCode != 1 && result.ExitCode != 2 {
		return "", false
	}
	if strings.TrimSpace(result.Stdout) != "" {
		return "", false
	}
	lines := strings.Split(strings.TrimSpace(result.Stderr), "\n")
	if len(lines) != 1 || strings.TrimSpace(lines[0]) == "" {
		return "", false
	}
	return strings.TrimSpace(lines[0]), true
}

func classifyBaseline(stdout string) Verdict {
	var report struct {
		Scope   *json.RawMessage `json:"scope"`
		Summary *json.RawMessage `json:"summary"`
	}
	if err := json.Unmarshal([]byte(stdout), &report); err != nil {
		return failure("stdout is not a JSON report: %v", err)
	}
	if report.Scope == nil || report.Summary == nil {
		return failure("stdout JSON has no scope and summary")
	}
	return Verdict{Outcome: OutcomeReport}
}

func classifyProjectCheck(stdout string) Verdict {
	var readiness struct {
		Status      string            `json:"status"`
		NextActions []json.RawMessage `json:"next_actions"`
	}
	if err := json.Unmarshal([]byte(stdout), &readiness); err != nil {
		return failure("stdout is not a JSON readiness result: %v", err)
	}
	if readiness.Status == "ready" {
		return Verdict{Outcome: OutcomeReport}
	}
	if len(readiness.NextActions) == 1 {
		return Verdict{Outcome: OutcomeNextAction}
	}
	return failure("status %q names %d next actions, want exactly 1", readiness.Status, len(readiness.NextActions))
}

func failure(format string, args ...any) Verdict {
	return Verdict{Outcome: OutcomeFailure, Reason: fmt.Sprintf(format, args...)}
}
