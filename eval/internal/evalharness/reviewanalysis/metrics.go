package reviewanalysis

func milliseconds(_ string, result Result) (*float64, bool)   { return result.Milliseconds, true }
func uncachedTokens(_ string, result Result) (*float64, bool) { return result.UncachedTokens, true }
func totalTokens(_ string, result Result) (*float64, bool)    { return result.TotalTokens, true }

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

// group averages over the problems inside, or outside, coach's rules. It applies to tasks that have any.
func group(inside bool, read problemMetric) metric {
	return func(arm string, result Result) (*float64, bool) {
		total, count, unknown := 0.0, 0, false
		for _, problem := range result.Problems {
			if problem.Inside != inside {
				continue
			}
			count++
			value := read(arm, problem)
			if value == nil {
				unknown = true
				continue
			}
			total += *value
		}
		if unknown {
			return nil, true
		}
		if count == 0 {
			return nil, false
		}
		mean := total / float64(count)
		return &mean, true
	}
}

// equalWeights counts problems inside and outside coach's rules half each, however many of each a task has.
func equalWeights(read problemMetric) metric {
	return func(arm string, result Result) (*float64, bool) {
		inside, hasInside := group(true, read)(arm, result)
		outside, hasOutside := group(false, read)(arm, result)
		if !hasInside || !hasOutside {
			return nil, false
		}
		if inside == nil || outside == nil {
			return nil, true
		}
		mean := (*inside + *outside) / 2
		return &mean, true
	}
}

func asNumber(value bool) float64 {
	if value {
		return 1
	}
	return 0
}
