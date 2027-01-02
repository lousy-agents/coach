package modelstudy

// power is the probability with which the main runs should show that there is no difference where there is none.
const power = 0.8

// Decision is what the trial settles for the main runs, with the numbers it rests on.
type Decision struct {
	PlanSHA256 string `json:"plan_sha256"`
	// Left is how many problems of Coach's kinds the cheaper model left, in each setting of the rules.
	Left      map[string]Count `json:"left"`
	LeastLeft int              `json:"least_left"`
	// LeftOut names each task without a measured session in every cell, and says which one is missing.
	LeftOut   []string          `json:"left_out"`
	Cells     []string          `json:"cells"`
	Questions map[string]string `json:"questions"`
	Spread    map[string]Spread `json:"spread"`
}

type Count struct {
	Left int `json:"left"`
	Of   int `json:"of"`
}

// Spread is the standard deviation of the tasks' differences between the models, from one session each. With repeats
// it falls between SD, if all of it is a difference between tasks, and Least, if all of it is chance.
type Spread struct {
	SD    float64 `json:"sd"`
	Least float64 `json:"least"`
	// Most is the largest with which the main runs can show the same level with a probability of 80%.
	Most float64 `json:"most"`
}

// Decide applies the plan's rules to the code from before the hook first ran. It refuses sessions that were measured
// after the hook, because then somebody could have seen what the hook does.
func Decide(plan Plan, sessions []Session) (Decision, error) {
	decision := Decision{PlanSHA256: plan.sha256, LeastLeft: plan.Trial.LeastLeft, Left: map[string]Count{}, Spread: map[string]Spread{}, Questions: map[string]string{problemsLeft: asked, complexity: asked}}
	byCell, tasks, err := plan.trialSessions(sessions, &decision.LeftOut)
	if err != nil {
		return decision, err
	}
	with, err := plan.pair(true)
	if err != nil {
		return decision, err
	}
	without, err := plan.pair(false)
	if err != nil {
		return decision, err
	}
	for _, cell := range []string{with[0], without[0]} {
		decision.Left[cell] = plan.leftOfCoachsKinds(cell, byCell[cell])
	}
	decision.Cells = with
	if decision.Left[with[0]].Left < plan.Trial.LeastLeft {
		if decision.Left[without[0]].Left >= plan.Trial.LeastLeft {
			decision.Cells = without
		} else {
			decision.Questions[problemsLeft] = dropped
		}
	}
	return decision, plan.spreads(&decision, byCell, tasks)
}

func (p Plan) leftOfCoachsKinds(cell string, sessions map[string]Session) Count {
	var count Count
	counts := p.counts(cell)
	for _, session := range sessions {
		for _, problem := range session.Before.Problems {
			if problem.CoachRule && counts(problem) {
				count.Of++
				if *problem.Left {
					count.Left++
				}
			}
		}
	}
	return count
}
