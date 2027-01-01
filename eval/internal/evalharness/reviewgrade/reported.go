package reviewgrade

import (
	"github.com/lousy-agents/coach/eval/internal/evalgrade/findingmatch"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
	"github.com/lousy-agents/coach/eval/internal/evalmanifest"
)

// Reported gives the findings of a record in the order they were reported. A line that is not a finding keeps its place
// and is about no file, so it matches nothing. The runner lets only the first hook run of a process report, and the
// record's "review" tree is the one that this run saw.
func Reported(rules findingmatch.Rules, record reviewrecords.Record) []findingmatch.Finding {
	findings := []findingmatch.Finding{}
	if record.Step == "author_with_hook" {
		for _, process := range record.Processes {
			for _, run := range process.CoachRuns {
				if run.Trigger == "hook" {
					findings = append(findings, findingmatch.ParseHookMessage(rules, run.Output)...)
				}
			}
		}
		return findings
	}
	lines, _ := record.Findings.Value()
	for _, line := range lines {
		finding, err := findingmatch.ParseReviewLine(line.Text)
		if err != nil {
			finding = findingmatch.Finding{}
		}
		findings = append(findings, finding)
	}
	return findings
}

// marks matches the findings in the tree that the review saw. Without that tree they are matched in the end tree, and
// without either in the planted one.
func marks(rules findingmatch.Rules, key evalmanifest.ReviewKey, built trees, findings []findingmatch.Finding) ([]reviewrecords.FindingMark, error) {
	located := findingmatch.Located(findingmatch.Unchanged)
	for _, moment := range []string{"review", "end"} {
		dir := built.recorded[moment].dir
		if dir == "" {
			continue
		}
		planted, err := siteFiles(built.planted, key)
		if err != nil {
			return nil, err
		}
		reviewed, err := siteFiles(dir, key)
		if err != nil {
			return nil, err
		}
		located = findingmatch.AfterEdits(planted, reviewed)
		break
	}
	marked := []reviewrecords.FindingMark{}
	for i, mark := range findingmatch.Match(rules, key, located, findings) {
		made := reviewrecords.FindingMark{Position: i + 1, Mark: string(mark.Kind)}
		if mark.Kind == findingmatch.Matched {
			made.Problem, made.CategoryAgrees = &mark.Problem, &mark.CategoryAgrees
		}
		marked = append(marked, made)
	}
	return marked, nil
}
