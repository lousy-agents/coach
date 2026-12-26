package doctor_test

import (
	"strings"

	"github.com/lousy-agents/coach/pkg/doctor"
)

// newestRulesLine tells a reader who came from an older release where that release's entry is.
const newestRulesLine = "These pages describe the newest rules on `main`. A report's `spec_version` names the rules it was made with; " +
	"for those, open this page at that release's tag."

// entryProblems returns what is wrong with a rule's reference entry, or nothing.
func entryProblems(entry string, rule doctor.SpecCriterion) []string {
	if entry == "" {
		return []string{"there is no entry for " + rule.ID}
	}
	var problems []string
	if !strings.HasPrefix(entry, "# `"+rule.ID+"`\n") {
		problems = append(problems, "the title is not the rule's id")
	}
	if !strings.Contains(entry, "\n"+newestRulesLine+"\n") {
		problems = append(problems, "it does not say which version it describes")
	}
	problems = append(problems, headingProblems(entry)...)
	for _, row := range ruleFactRows(rule) {
		if !strings.Contains(entry, row+" |\n") && !strings.Contains(entry, row+"; ") {
			problems = append(problems, "the table has no row "+row)
		}
	}
	source := entrySections(entry)["Source and date checked"]
	if !strings.Contains(source, "]("+rule.Source.URL+")") {
		problems = append(problems, "the source section does not link "+rule.Source.URL)
	}
	if !strings.Contains(source, rule.Source.Checked) {
		problems = append(problems, "the source section does not give the date "+rule.Source.Checked)
	}
	return problems
}

// ruleFactRows are the rows of an entry's table that repeat the rule's spec data, without their end: a ; and when a
// finding has another value can follow.
func ruleFactRows(rule doctor.SpecCriterion) []string {
	blocking, runs := "no", "always"
	if *rule.Blocking {
		blocking = "yes"
	}
	if rule.AppliesToHarness != "all" {
		runs = "`" + rule.AppliesToHarness + "` is in use"
	}
	return []string{"| Severity | `" + string(rule.Severity) + "`", "| Blocking | " + blocking, "| Runs when | " + runs}
}

// plantedEntry is a minimal entry with nothing wrong for rule.
func plantedEntry(rule doctor.SpecCriterion) string {
	entry := "# `" + rule.ID + "`\n\n" + newestRulesLine + "\n\nOne line.\n\n| | |\n| --- | --- |\n" + strings.Join(ruleFactRows(rule), " |\n") + " |\n\n"
	for _, heading := range entryHeadings[:3] {
		entry += "## " + heading + "\n\nText.\n\n"
	}
	return entry + "## " + entryHeadings[3] + "\n\n[The page](" + rule.Source.URL + "), checked " + rule.Source.Checked + ".\n"
}
