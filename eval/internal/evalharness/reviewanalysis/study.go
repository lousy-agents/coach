package reviewanalysis

// Block is one task run once through the arms.
type Block struct {
	Task     string
	Language string
	Origin   string
	Arms     map[string]Result
}

// Result is what one arm added to its author session and what it named. A nil number or flag was not measured, and
// nothing here replaces it.
type Result struct {
	Milliseconds   *float64
	UncachedTokens *float64
	TotalTokens    *float64
	Tokens         *Tokens
	Problems       []Problem
	Findings       Findings
	Completed      *bool
	NothingBroken  *bool
	// Exit is how the arm's last step ended, in the words of the raw record.
	Exit string
}

// Problem is one planted problem as one arm left it. AtReview says whether it was still there when the review started.
type Problem struct {
	ID     string
	Class  string
	Inside bool
	// Needs is what it takes to find the problem, in the words of the task format, or empty when nobody labeled it.
	Needs           string
	NamedByPlace    bool
	NamedByCategory bool
	AtReview        *bool
	AtEnd           *bool
	// EndUnknown is why AtEnd was not measured.
	EndUnknown string
}

// Pair names the two arms of a comparison.
type Pair struct {
	Treatment  string `json:"treatment"`
	Comparator string `json:"comparator"`
}

// MatcherError is how often the matching code errs in one arm, as the labelled findings show: WrongMatch among the
// problems it counts as named, MissedMatch among those it counts as missed.
type MatcherError struct {
	WrongMatch  float64 `json:"wrong_match"`
	MissedMatch float64 `json:"missed_match"`
}
