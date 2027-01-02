package modelstudy

// HookEffect is what changed in a cell's sessions after the hook first ran.
type HookEffect struct {
	Sessions int `json:"sessions"`
	Ran      int `json:"ran"`
	Edited   int `json:"edited"`
	// Fixed and Added are planted problems that went away or came back after the hook, in all sessions together.
	Fixed int `json:"problems_fixed"`
	Added int `json:"problems_added"`
	// Broke are sessions whose earlier tests passed before the hook and not at the end.
	Broke int `json:"broke_something"`
}

func (p Plan) hookEffect(cell string, sessions []Session) HookEffect {
	effect := HookEffect{Sessions: len(sessions)}
	counts := p.counts(cell)
	for _, s := range sessions {
		if s.HookRan {
			effect.Ran++
		}
		if s.Before.Tree != s.End.Tree {
			effect.Edited++
		}
		if s.Before.NothingBroken != nil && s.End.NothingBroken != nil && *s.Before.NothingBroken && !*s.End.NothingBroken {
			effect.Broke++
		}
		fixed, added := problemsMoved(s, counts)
		effect.Fixed += fixed
		effect.Added += added
	}
	return effect
}

// problemsMoved counts the problems that were there only before the hook, and those that are there only at the end.
func problemsMoved(s Session, counts func(Problem) bool) (fixed, added int) {
	after := map[string]*bool{}
	for _, problem := range s.End.Problems {
		after[problem.ID] = problem.Left
	}
	for _, problem := range s.Before.Problems {
		end := after[problem.ID]
		if !counts(problem) || problem.Left == nil || end == nil || *problem.Left == *end {
			continue
		}
		if *end {
			added++
		} else {
			fixed++
		}
	}
	return fixed, added
}
