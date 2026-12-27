package doctor

import (
	"strings"

	"github.com/lousy-agents/coach/pkg/doctor/internal/claudefront"
	"github.com/lousy-agents/coach/pkg/doctor/internal/yamlblock"
)

// patternProblems are the patterns of a rule that match none of the files they are meant for, the first maxPatterns of them,
// one for each part of paths that commas set apart, and how many came after them.
type patternProblems struct {
	found   []patternProblem
	leftOut int
	// rest is for how many files the rule still loads.
	rest patternReach
}

// patternProblem is one of them, as small as can be: a run holds those of every rule before it knows which the report keeps.
type patternProblem struct {
	status  keyStatus
	subject RepositoryText
	place   *writtenPlace
	// reach says how many of its files the pattern still matches.
	reach patternReach
}

// writtenPlace is where a pattern is written, and in which words.
type writtenPlace struct {
	at       Range
	evidence RepositoryText
}

// keyProblems returns the first count of the problems as those of the key.
func (p patternProblems) keyProblems(count int) []keyProblem {
	problems := make([]keyProblem, 0, count+1)
	for _, one := range p.found[:count] {
		problems = append(problems, keyProblem{
			status: one.status, key: rulePathsKey, subject: one.subject, at: one.place.at, evidence: one.place.evidence, reach: one.reach, rest: p.rest,
		})
	}
	return problems
}

// patternChecks looks at each pattern of a rule, in the order they are written.
type patternChecks struct {
	// text holds the rule, and start is where its frontmatter starts in it.
	text  []byte
	start int
	place lineCursor
	// part is the number of the part at hand, isNoted says that it has a problem already, and inComment that it stands in a
	// comment that Claude Code took for text.
	part               int
	isNoted, inComment bool
	// commentGoesOn says that such a comment goes on after the part, and lastPlace is where the last problem is written.
	commentGoesOn bool
	lastPlace     yamlblock.Span
	problems      patternProblems
}

func newPatternChecks(text []byte, start int) patternChecks {
	return patternChecks{text: text, start: start, place: newLineCursor(text)}
}

// look notes pattern when it matches none, or hardly any, of the files it is meant for. One that starts with ! only leaves
// files out.
func (c *patternChecks) look(pattern claudefront.Pattern) {
	c.startPart(pattern.Part)
	switch status := c.statusOf(pattern); {
	case status != "" && !c.isNoted:
		c.isNoted = true
		c.note(pattern, status)
	case status == "" && !strings.HasPrefix(pattern.Whole, "!"):
		c.problems.rest = max(c.problems.rest, c.reach())
	}
}

// startPart says of part, when it is a new one, whether it stands in a comment: one that a # before it on its line opened,
// in the same text.
func (c *patternChecks) startPart(part claudefront.Part) {
	if part.Number == c.part {
		return
	}
	c.part, c.isNoted = part.Number, false
	line := part.Text[strings.LastIndexAny(part.Text, "\r\n")+1:]
	c.inComment = c.commentGoesOn && !part.StartsText && len(line) == len(part.Text)
	c.commentGoesOn = c.inComment || part.MayHoldComment && holdsComment(line)
}

func (c *patternChecks) statusOf(pattern claudefront.Pattern) keyStatus {
	if c.inComment {
		return ""
	}
	return patternStatus(pattern)
}

func (c *patternChecks) reach() patternReach {
	if c.inComment {
		return reachesFew
	}
	return reachesAll
}

func (c *patternChecks) note(pattern claudefront.Pattern, status keyStatus) {
	if len(c.problems.found) == maxPatterns {
		c.problems.leftOut++
		return
	}
	problem := patternProblem{status: status, subject: copyPattern(pattern.Text), place: c.placeOf(pattern.Part)}
	if status == keyListBracket && pattern.Part.OpensList {
		problem.reach = openBracketReach(pattern.Text)
	}
	c.problems.rest = max(c.problems.rest, problem.reach)
	c.problems.found = append(c.problems.found, problem)
}

// placeOf returns where part is written and in which words. The parts of a text that is not written as it reads share its
// place, and one copy of its words.
func (c *patternChecks) placeOf(part claudefront.Part) *writtenPlace {
	if last := len(c.problems.found) - 1; last >= 0 && part.At == c.lastPlace {
		return c.problems.found[last].place
	}
	c.lastPlace = part.At
	start, end := c.start+part.At.Start, c.start+part.At.End
	if start < c.place.countedTo { // an alias stands for a text above it
		c.place = newLineCursor(c.text)
	}
	return &writtenPlace{at: c.place.rangeOf(start, end), evidence: cutRepositoryText(c.text[start:end])}
}
