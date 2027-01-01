package reviewlabels

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
)

// MatcherErrors is the file that the analysis reads. An arm is left out when a share was not measured.
type MatcherErrors struct {
	// Labelled counts the findings that both labellers answered, and Disagreed those of them on which they differ.
	Labelled  int                 `json:"labelled"`
	Disagreed int                 `json:"disagreed"`
	Arms      map[string]ArmError `json:"arms"`
}

// ArmError is the matcher's error in one arm. WrongMatch is the share of the matched findings that name no problem or
// another one. MissedMatch is the share of the problems counted as missed that a finding names after all, scaled up
// from the labelled findings to all unmatched ones.
type ArmError struct {
	WrongMatch  float64 `json:"wrong_match"`
	MissedMatch float64 `json:"missed_match"`
}

// armCounts are what the shares of one arm are made of. The labelled ones are findings on which both labellers agree.
type armCounts struct {
	labelledMatched, wrong      int
	labelledUnmatched, recalled int
	matched, unmatched          int
	missedProblems              int
}

// Compare compares the two labellers' answers with the grades. answers holds the text of all batches of each labeller.
func Compare(key SampleKey, records []reviewrecords.Record, grades []reviewrecords.Grades, answers [2]string) (MatcherErrors, error) {
	byRecord := map[string]reviewrecords.Grades{}
	for _, graded := range grades {
		if graded.Grading > byRecord[graded.Record].Grading {
			byRecord[graded.Record] = graded
		}
	}
	byName := map[string]reviewrecords.Record{}
	for _, record := range records {
		byName[record.Name()] = record
	}
	counts := map[string]*armCounts{}
	for _, name := range key.Records {
		record, there := byName[name]
		graded, hasGrades := byRecord[name]
		if !there || !hasGrades {
			return MatcherErrors{}, fmt.Errorf("record %s, which could be drawn from, is not there or has no grades", name)
		}
		arm := arms[record.Step]
		if counts[arm] == nil {
			counts[arm] = &armCounts{}
		}
		counts[arm].addAll(record, graded)
	}
	result := MatcherErrors{Arms: map[string]ArmError{}}
	first, second := readAnswers(answers[0]), readAnswers(answers[1])
	for _, drawn := range key.Findings {
		graded, there := byRecord[drawn.Record]
		i := slices.IndexFunc(graded.Findings, func(mark reviewrecords.FindingMark) bool { return mark.Position == drawn.Position })
		count := counts[arms[byName[drawn.Record].Step]]
		if !there || i < 0 || count == nil {
			return MatcherErrors{}, fmt.Errorf("finding %d of record %s has no grade", drawn.Position, drawn.Record)
		}
		one, answeredOne := first.on(drawn.ID, graded)
		two, answeredTwo := second.on(drawn.ID, graded)
		if !answeredOne || !answeredTwo {
			continue
		}
		result.Labelled++
		if one != two {
			result.Disagreed++
			continue
		}
		count.addLabel(graded, graded.Findings[i], one)
	}
	for arm, count := range counts {
		if shares, measured := count.shares(); measured {
			result.Arms[arm] = shares
		}
	}
	return result, nil
}

// addAll counts a whole record.
func (c *armCounts) addAll(record reviewrecords.Record, graded reviewrecords.Grades) {
	for _, problem := range graded.Problems {
		if !matched(graded, problem.ID) {
			c.missedProblems++
		}
	}
	for _, mark := range graded.Findings {
		switch {
		case repeats(record, mark.Position-1):
		case mark.Problem == nil:
			c.unmatched++
		default:
			c.matched++
		}
	}
}

func (c *armCounts) addLabel(graded reviewrecords.Grades, mark reviewrecords.FindingMark, label string) {
	if mark.Problem != nil {
		c.labelledMatched++
		if label != *mark.Problem {
			c.wrong++
		}
		return
	}
	c.labelledUnmatched++
	if label != "" && !matched(graded, label) {
		c.recalled++
	}
}

// shares is false when findings that could be wrong exist and none of them was labelled. Where there are none, the
// matcher made no such error.
func (c *armCounts) shares() (ArmError, bool) {
	canMiss := c.unmatched > 0 && c.missedProblems > 0
	if c.matched > 0 && c.labelledMatched == 0 || canMiss && c.labelledUnmatched == 0 {
		return ArmError{}, false
	}
	var shares ArmError
	if c.matched > 0 {
		shares.WrongMatch = float64(c.wrong) / float64(c.labelledMatched)
	}
	if canMiss {
		scaled := float64(c.recalled) * float64(c.unmatched) / float64(c.labelledUnmatched)
		shares.MissedMatch = min(1, scaled/float64(c.missedProblems))
	}
	return shares, true
}

func matched(graded reviewrecords.Grades, problem string) bool {
	return slices.ContainsFunc(graded.Findings, func(mark reviewrecords.FindingMark) bool { return mark.Problem != nil && *mark.Problem == problem })
}

// labels are one labeller's answers by the finding's ID: a problem's ID, or "" for none.
type labels map[string]string

// readAnswers reads the lines that are answers and skips everything else a labeller wrote. The last answer counts.
func readAnswers(text string) labels {
	read := labels{}
	for line := range strings.Lines(text) {
		var answer struct {
			Finding string          `json:"finding"`
			Problem json.RawMessage `json:"problem"`
		}
		problem := ""
		if json.Unmarshal([]byte(strings.TrimSpace(line)), &answer) != nil || answer.Problem == nil || json.Unmarshal(answer.Problem, &problem) != nil {
			continue
		}
		read[answer.Finding] = problem
	}
	return read
}

// on gives the answer about a finding, and false for none or for a problem that the record's task does not have.
func (l labels) on(finding string, graded reviewrecords.Grades) (string, bool) {
	problem, answered := l[finding]
	known := problem == "" || slices.ContainsFunc(graded.Problems, func(planted reviewrecords.Problem) bool { return planted.ID == problem })
	return problem, answered && known
}
