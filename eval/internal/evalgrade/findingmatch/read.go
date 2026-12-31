package findingmatch

import "errors"

// ParseReviewLine reads one line of a reviewer's findings list.
func ParseReviewLine(line string) (Finding, error) { return Finding{}, errors.New("not implemented") }

// ParseHookMessage reads the findings that Coach's documented hook listed in the message it showed the agent.
func ParseHookMessage(rules Rules, message string) []Finding { return nil }

// ParseCoachSignals reads the findings of a codesignal JSON report.
func ParseCoachSignals(rules Rules, report []byte) ([]Finding, error) {
	return nil, errors.New("not implemented")
}
