package reviewanalysis

// Rate is a share with the counts behind it.
type Rate struct {
	Count int `json:"count"`
	Of    int `json:"of"`
}

func (r *Rate) add(counts bool) {
	r.Of++
	if counts {
		r.Count++
	}
}

// addKnown leaves out what was not measured.
func (r *Rate) addKnown(value *bool) {
	if value != nil {
		r.add(*value)
	}
}

// Summary describes one arm over some tasks. Inside, Outside, ByClass and StillThere count the planted problems it did
// not name. StillThere takes only those that were there when the review started. GapRate weighs inside and outside
// equally in each task, as the primary claim does.
type Summary struct {
	Arm              string          `json:"arm"`
	Tasks            int             `json:"tasks"`
	GapRate          *float64        `json:"gap_rate"`
	Inside           Rate            `json:"inside_missed"`
	Outside          Rate            `json:"outside_missed"`
	ByClass          map[string]Rate `json:"missed_by_class"`
	StillThere       Rate            `json:"missed_of_those_still_there"`
	LeftAtEnd        Rate            `json:"left_at_end"`
	UnknownAtEnd     map[string]int  `json:"unknown_at_end"`
	Completed        Rate            `json:"completed"`
	NothingBroken    Rate            `json:"nothing_broken"`
	MeanMilliseconds *float64        `json:"mean_milliseconds"`
	MeanTokens       *Tokens         `json:"mean_tokens"`
	TokenTasks       int             `json:"token_tasks"`
	Findings         Findings        `json:"findings"`
	Exits            map[string]int  `json:"exits"`
}

// Summarize describes one arm of the given blocks.
func Summarize(blocks []Block, arm string) Summary {
	summary := Summary{Arm: arm, Tasks: len(blocks), ByClass: map[string]Rate{}, UnknownAtEnd: map[string]int{}, Exits: map[string]int{}}
	tokens := &Tokens{}
	var milliseconds, gapRates []float64
	for _, block := range blocks {
		result := block.Arms[arm]
		summary.addProblems(result.Problems)
		summary.Completed.addKnown(result.Completed)
		summary.NothingBroken.addKnown(result.NothingBroken)
		summary.Findings.add(result.Findings)
		summary.Exits[result.Exit]++
		if result.Milliseconds != nil {
			milliseconds = append(milliseconds, *result.Milliseconds)
		}
		if result.Tokens != nil {
			tokens = tokens.Plus(result.Tokens)
			summary.TokenTasks++
		}
		if rate, _ := gapRate(byPlace).read(arm, result); rate != nil {
			gapRates = append(gapRates, *rate)
		}
	}
	summary.MeanMilliseconds, summary.GapRate = mean(milliseconds), mean(gapRates)
	if summary.TokenTasks > 0 {
		summary.MeanTokens = tokens.Times(1 / float64(summary.TokenTasks))
	}
	return summary
}

func (s *Summary) addProblems(problems []Problem) {
	for _, problem := range problems {
		missed := !problem.NamedByPlace
		if problem.Inside {
			s.Inside.add(missed)
		} else {
			s.Outside.add(missed)
		}
		if problem.AtReview != nil && *problem.AtReview {
			s.StillThere.add(missed)
		}
		s.LeftAtEnd.addKnown(problem.AtEnd)
		if problem.AtEnd == nil {
			s.UnknownAtEnd[problem.EndUnknown]++
		}
		class := s.ByClass[problem.Class]
		class.add(missed)
		s.ByClass[problem.Class] = class
	}
}

func mean(values []float64) *float64 {
	if len(values) == 0 {
		return nil
	}
	average := sum(values) / float64(len(values))
	return &average
}
