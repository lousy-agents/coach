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
	fmt.Fprintf(&b, "fixtures: %d pass, %d fail; rules covered: %d of %d\n", t.Summary.Pass, t.Summary.Fail, t.Summary.RulesCovered, len(t.Rules))
	if t.SkippedCacheEntries > 0 {
		fmt.Fprintf(&b, "skipped %d cache entries of other kinds\n", t.SkippedCacheEntries)
	}
	b.WriteString(sourceLegend)
	b.WriteString("\n| rule | status | source | fire | must_not_fire | known_miss | contested | result | reason |\n")
	b.WriteString("| --- | --- | --- | --- | --- | --- | --- | --- | --- |\n")
	for _, rule := range t.Rules {
		fmt.Fprintf(&b, "| `%s` | %s | %s | %d | %d | %d | %d | %s | %s |\n",
			rule.RuleID, rule.Status, rule.Source, rule.Fire, rule.MustNotFire, rule.KnownMiss, rule.Contested, orDash(rule.Result), orDash(rule.Reason))
	}
	b.WriteString(t.withoutRuleMarkdown())
	return b.String()
}

// withoutRuleMarkdown is the section for the anti-patterns that no rule claims, or the line that says there is none.
func (t detectionTable) withoutRuleMarkdown() string {
	if len(t.WithoutRule) == 0 {
		return "\nanti-patterns with no rule: none\n"
	}
	var b strings.Builder
	b.WriteString("\nanti-patterns with no rule:\n\n| fixture | reason |\n| --- | --- |\n")
	for _, entry := range t.WithoutRule {
		fmt.Fprintf(&b, "| `%s` | %s |\n", entry.ID, entry.Reason)
	}
	return b.String()
}

// sourceLegend says what a row of each source claims, so that a reader of the pasted table does not read a pack row as a
// base and mutated comparison.
const sourceLegend = "source `seeded`: a base tree and a mutated tree, committed and scanned; a finding the base already has is coach_base_fp.\n" +
	"source `pack`: one variant scanned as a whole tree; it claims no base and mutated comparison and no coach_base_fp.\n"

func orDash(value string) string {
	if value == "" {
		return "-"
	}
	return value
}
