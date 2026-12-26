package doctor_test

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
)

// entryHeadings are the fixed headings of a rule's reference entry, in order (AC-8.3). An entry may add others.
var entryHeadings = []string{"What it checks", "Why it matters", "How to fix", "Source and date checked"}

// entrySections maps each "## " heading of an entry to the text below it.
func entrySections(entry string) map[string]string {
	sections := map[string]string{}
	for _, part := range strings.Split(entry, "\n## ")[1:] {
		heading, text, _ := strings.Cut(part, "\n")
		sections[heading] = strings.TrimSpace(text)
	}
	return sections
}

func headingProblems(entry string) []string {
	var fixed []string
	for _, line := range strings.Split(entry, "\n") {
		if heading, found := strings.CutPrefix(line, "## "); found && slices.Contains(entryHeadings, heading) {
			fixed = append(fixed, heading)
		}
	}
	if !slices.Equal(fixed, entryHeadings) {
		return []string{fmt.Sprintf("the fixed headings are %q, want %q", fixed, entryHeadings)}
	}
	var problems []string
	sections := entrySections(entry)
	for _, heading := range entryHeadings {
		if sections[heading] == "" {
			problems = append(problems, heading+" is empty")
		}
	}
	return problems
}

var confidenceAndBasis = regexp.MustCompile("`([a-z]+)`, with basis `([a-z]+)`")

// entryConfidences are the pairs of confidence and basis in an entry's Confidence row.
func entryConfidences(entry string) []string {
	var pairs []string
	for _, match := range confidenceAndBasis.FindAllStringSubmatch(entryRow(entry, "Confidence"), -1) {
		pairs = append(pairs, match[1]+" "+match[2])
	}
	return pairs
}

// entryRow is what an entry's table says of name.
func entryRow(entry, name string) string {
	_, row, _ := strings.Cut(entry, "\n| "+name+" | ")
	row, _, _ = strings.Cut(row, "\n")
	return row
}

func confidencesOf(report doctor.Report, id string) []string {
	var pairs []string
	for _, finding := range report.Findings {
		if finding.RuleID == id {
			pairs = append(pairs, string(finding.Confidence)+" "+string(finding.Basis))
		}
	}
	return pairs
}

// docsTree is a tree whose CLAUDE.md holds content, beside a folder docs.
func docsTree(content string) fstest.MapFS {
	return claudeTree(content, fstest.MapFS{"docs/a.md": file("x")})
}
