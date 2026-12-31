package reviewanalysis

var (
	milliseconds   = cost(func(result Result) *float64 { return result.Milliseconds })
	uncachedTokens = cost(func(result Result) *float64 { return result.UncachedTokens })
	totalTokens    = cost(func(result Result) *float64 { return result.TotalTokens })
)

// cost applies to every task, with problems or without.
func cost(read func(Result) *float64) metric {
	return metric{
		read:      func(_ string, result Result) (*float64, bool) { return read(result), true },
		leastStep: func(Result) float64 { return 0 },
	}
}

// naming is how far one problem counts as named by an arm: 0, 1, or between them after a correction.
type naming func(arm string, problem Problem) float64

func byPlace(_ string, problem Problem) float64    { return asNumber(problem.NamedByPlace) }
func byCategory(_ string, problem Problem) float64 { return asNumber(problem.NamedByCategory) }

func correctedFor(errors map[string]MatcherError) naming {
	return func(arm string, problem Problem) float64 {
		if problem.NamedByPlace {
			return 1 - errors[arm].WrongMatch
		}
		return errors[arm].MissedMatch
	}
}

// problemMetric reads one number of one problem, nil when it was not measured.
type problemMetric func(arm string, problem Problem) *float64

func missed(named naming) problemMetric {
	return func(arm string, problem Problem) *float64 {
		value := 1 - named(arm, problem)
		return &value
	}
}

func atEnd(_ string, problem Problem) *float64 {
	if problem.AtEnd == nil {
		return nil
	}
	value := asNumber(*problem.AtEnd)
	return &value
}

func gapRate(named naming) metric { return equalWeights(missed(named)) }

// group averages over the problems inside, or outside, coach's rules. It applies to tasks that have any.
func group(inside bool, read problemMetric) metric {
	return metric{
		read:      func(arm string, result Result) (*float64, bool) { return averageOf(inside, read, arm, result) },
		leastStep: func(result Result) float64 { return 1 / float64(max(1, result.count(inside))) },
	}
}

func averageOf(inside bool, read problemMetric, arm string, result Result) (*float64, bool) {
	total := 0.0
	for _, problem := range result.Problems {
		if problem.Inside != inside {
			continue
		}
		value := read(arm, problem)
		if value == nil {
			return nil, true
		}
		total += *value
	}
	count := result.count(inside)
	if count == 0 {
		return nil, false
	}
	average := total / float64(count)
	return &average, true
}

func (r Result) count(inside bool) int {
	count := 0
	for _, problem := range r.Problems {
		if problem.Inside == inside {
			count++
		}
	}
	return count
}

// equalWeights counts problems inside and outside coach's rules half each, however many of each a task has. A task with
// problems of only one kind has no such rate, and is not left out silently: its value is unknown.
func equalWeights(read problemMetric) metric {
	return metric{
		read: func(arm string, result Result) (*float64, bool) {
			inside, _ := averageOf(true, read, arm, result)
			outside, _ := averageOf(false, read, arm, result)
			if inside == nil || outside == nil {
				return nil, len(result.Problems) > 0
			}
			weighted := InsideWeight**inside + (1-InsideWeight)**outside
			return &weighted, true
		},
		leastStep: func(result Result) float64 {
			return 1 / float64(2*max(1, min(result.count(true), result.count(false))))
		},
	}
}

func asNumber(value bool) float64 {
	if value {
		return 1
	}
	return 0
}
