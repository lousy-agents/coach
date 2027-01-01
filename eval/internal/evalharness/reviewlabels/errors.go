package reviewlabels

import (
	"errors"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
)

// MatcherErrors is the file that the analysis reads. An arm is left out when one of its shares has nothing to divide by.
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

// Compare compares the two labellers' answers with the grades. answers holds the text of all batches of each labeller.
func Compare(key SampleKey, records []reviewrecords.Record, grades []reviewrecords.Grades, answers [2]string) (MatcherErrors, error) {
	return MatcherErrors{}, errors.New("not implemented")
}
