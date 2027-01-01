package findingmatch

import (
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"regexp"
	"strconv"
	"strings"
)

// workspace is where an agent's copy of the repository sits, which a reviewer may put in front of a path.
const workspace = "/work/repo/"

// otherRules is the row of the protocol's table for every Coach rule that has no row of its own.
const otherRules = "every other rule"

func (r Rules) categoryOf(coachRule string) string {
	if category, listed := r.CoachRuleCategory[coachRule]; listed {
		return category
	}
	return r.CoachRuleCategory[otherRules]
}

// ParseReviewLine reads one line of a reviewer's findings list.
func ParseReviewLine(line string) (Finding, error) {
	var written struct {
		Finding
		Line any `json:"line"`
	}
	if err := json.Unmarshal([]byte(line), &written); err != nil {
		return Finding{}, fmt.Errorf("not a finding: %w", err)
	}
	finding := written.Finding
	if written.Line != nil {
		number, err := strconv.Atoi(fmt.Sprint(written.Line))
		if err != nil {
			return Finding{}, fmt.Errorf("not a finding: its line is %v", written.Line)
		}
		finding.Line = number
	}
	if finding.File == "" || finding.Line < 0 {
		return Finding{}, errors.New("not a finding: it names no file, or a line below 0")
	}
	finding.File = path.Clean(strings.TrimPrefix(finding.File, workspace))
	return finding, nil
}

// hookFinding is one listed finding of the documented hook script: "- rule (severity) path:line, subject: evidence".
var hookFinding = regexp.MustCompile(`(?m)^- ([a-z_]+\.[a-z_]+) \([a-z]+\) ([^\n]+?)(?::(\d+))?(?:, ([^\n]+?))?: ([^\n]+)$`)

// ParseHookMessage reads the findings that Coach's documented hook listed in the message it showed the agent.
func ParseHookMessage(rules Rules, message string) []Finding {
	findings := []Finding{}
	for _, found := range hookFinding.FindAllStringSubmatch(message, -1) {
		line, _ := strconv.Atoi(found[3])
		findings = append(findings, Finding{File: found[2], Line: line, Category: rules.categoryOf(found[1]), Sentence: withSubject(found[4], found[5])})
	}
	return findings
}

func withSubject(subject, text string) string {
	if subject == "" {
		return text
	}
	return subject + ": " + text
}

// ParseCoachSignals reads the findings of a codesignal JSON report. As in the hook's message, a signal whose location is
// empty is about the whole file and has no line.
func ParseCoachSignals(rules Rules, report []byte) ([]Finding, error) {
	var parsed struct {
		Signals *[]struct {
			RuleID   string `json:"rule_id"`
			Path     string `json:"path"`
			Subject  string `json:"subject"`
			Evidence string `json:"evidence"`
			Location struct {
				EndByte  int `json:"end_byte"`
				StartRow int `json:"start_row"`
			} `json:"location"`
		} `json:"signals"`
	}
	if err := json.Unmarshal(report, &parsed); err != nil {
		return nil, fmt.Errorf("not a codesignal report: %w", err)
	}
	if parsed.Signals == nil {
		return nil, errors.New("not a codesignal report: it has no signals")
	}
	findings := []Finding{}
	for _, signal := range *parsed.Signals {
		line := 0
		if signal.Location.EndByte > 0 || signal.Location.StartRow > 0 {
			line = signal.Location.StartRow + 1
		}
		findings = append(findings, Finding{File: signal.Path, Line: line, Category: rules.categoryOf(signal.RuleID), Sentence: withSubject(signal.Subject, signal.Evidence)})
	}
	return findings, nil
}
