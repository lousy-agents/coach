package modelstudy

// Means are over tasks, each with the same weight. A measure that no task has is nil.
type Means struct {
	Sessions int `json:"sessions"`
	// ProblemsLeft has the problems that count in the cell. CoachKindsLeft and OtherKindsLeft divide them, and
	// NeedRulesLeft has those about layers and imports.
	ProblemsLeft     *float64 `json:"problems_left"`
	CoachKindsLeft   *float64 `json:"coach_kinds_left"`
	OtherKindsLeft   *float64 `json:"other_kinds_left"`
	NeedRulesLeft    *float64 `json:"need_rules_left"`
	RequestCompleted *float64 `json:"request_completed"`
	NothingBroken    *float64 `json:"nothing_broken"`
	NewProblems      *float64 `json:"new_problems"`
	Cognitive        *float64 `json:"cognitive"`
	HighestCognitive *float64 `json:"highest_cognitive"`
	FunctionsAbove15 *float64 `json:"functions_above_15"`
	Cyclomatic       *float64 `json:"cyclomatic"`
	Lines            *float64 `json:"lines"`
	Seconds          *float64 `json:"seconds"`
	UncachedTokens   *float64 `json:"uncached_tokens"`
	AllTokens        *float64 `json:"all_tokens"`
	OutputTokens     *float64 `json:"output_tokens"`
	Dollars          *float64 `json:"dollars"`
	// These are per line of the functions in Lines, which are whole functions and not only the lines that changed. They
	// are the cell's means divided, so that a small change does not decide them.
	SecondsPerLine *float64 `json:"seconds_per_function_line"`
	TokensPerLine  *float64 `json:"uncached_tokens_per_function_line"`
	DollarsPerLine *float64 `json:"dollars_per_function_line"`
}

func (p Plan) means(cell string, sessions []Session) map[string]Means {
	return map[string]Means{
		"before": p.meansOf(cell, sessions, func(s Session) State { return s.Before }),
		"end":    p.meansOf(cell, sessions, func(s Session) State { return s.End }),
	}
}

func (p Plan) meansOf(cell string, sessions []Session, in func(Session) State) Means {
	over := func(value func(State) *float64) *float64 {
		var values []float64
		for _, one := range taskMeans(sessions, func(s Session) *float64 { return value(in(s)) }, 1) {
			values = append(values, one)
		}
		if len(values) == 0 {
			return nil
		}
		total := mean(values)
		return &total
	}
	quality := func(value func(State) int) *float64 {
		return over(func(s State) *float64 {
			if s.Quality == nil {
				return nil
			}
			return number(value(s))
		})
	}
	counts := p.counts(cell)
	made := Means{
		Sessions:         len(sessions),
		ProblemsLeft:     over(func(s State) *float64 { return s.left(counts) }),
		CoachKindsLeft:   over(func(s State) *float64 { return s.left(func(x Problem) bool { return counts(x) && x.CoachRule }) }),
		OtherKindsLeft:   over(func(s State) *float64 { return s.left(func(x Problem) bool { return counts(x) && !x.CoachRule }) }),
		NeedRulesLeft:    over(func(s State) *float64 { return s.left(p.needsRules) }),
		RequestCompleted: over(func(s State) *float64 { return share(s.RequestCompleted) }),
		NothingBroken:    over(func(s State) *float64 { return share(s.NothingBroken) }),
		NewProblems: over(func(s State) *float64 {
			if s.NewProblems == nil {
				return nil
			}
			return number(int(*s.NewProblems))
		}),
		Cognitive:        quality(func(s State) int { return s.Quality.Cognitive }),
		HighestCognitive: quality(func(s State) int { return s.Quality.HighestCognitive }),
		FunctionsAbove15: quality(func(s State) int { return s.Quality.Above15 }),
		Cyclomatic:       quality(func(s State) int { return s.Quality.Cyclomatic }),
		Lines:            quality(func(s State) int { return s.Quality.Lines }),
		Seconds:          over(func(s State) *float64 { return s.Seconds }),
		UncachedTokens:   over(func(s State) *float64 { return s.Tokens.Uncached() }),
		AllTokens:        over(func(s State) *float64 { return s.Tokens.Total() }),
		OutputTokens: over(func(s State) *float64 {
			if s.Tokens == nil {
				return nil
			}
			return &s.Tokens.Output
		}),
		Dollars: over(func(s State) *float64 { return s.Dollars }),
	}
	made.SecondsPerLine = divided(made.Seconds, made.Lines)
	made.TokensPerLine, made.DollarsPerLine = divided(made.UncachedTokens, made.Lines), divided(made.Dollars, made.Lines)
	return made
}

func number(value int) *float64 {
	made := float64(value)
	return &made
}

func share(value *bool) *float64 {
	if value == nil {
		return nil
	}
	if *value {
		return number(1)
	}
	return number(0)
}

func divided(a, b *float64) *float64 {
	if a == nil || b == nil || *b == 0 {
		return nil
	}
	result := *a / *b
	return &result
}
