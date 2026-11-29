package evalharness

import (
	"fmt"
	"strings"
)

// markdown is the table of rules in the form the readiness page takes it: the coach and the configuration it was run
// with, a count line, and one line for each rule of the CLI contract in the docs' order. It holds nothing that changes
// between two runs of the same fixtures, so that two pastes differ in nothing.
func (t detectionTable) markdown() string {
	var b strings.Builder
	fmt.Fprintf(&b, "coach: %s\nscan: %s\npolicy: %s\n", t.Coach.Version, t.Coach.Configuration.Scan, t.Coach.Configuration.Policy)
	fmt.Fprintf(&b, "fixtures: %d pass, %d fail; rules covered: %d of %d\n\n", t.Summary.Pass, t.Summary.Fail, t.Summary.RulesCovered, len(t.Rules))
	b.WriteString("| rule | status | fire | must_not_fire | known_miss | contested | result | reason |\n")
	b.WriteString("| --- | --- | --- | --- | --- | --- | --- | --- |\n")
	for _, rule := range t.Rules {
		fmt.Fprintf(&b, "| `%s` | %s | %d | %d | %d | %d | %s | %s |\n",
			rule.RuleID, rule.Status, rule.Fire, rule.MustNotFire, rule.KnownMiss, rule.Contested, orDash(rule.Result), orDash(rule.Reason))
	}
	return b.String()
}

func orDash(value string) string {
	if value == "" {
		return "-"
	}
	return value
}
