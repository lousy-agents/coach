package modelstudy

import (
	"fmt"
	"math"
	"slices"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewanalysis"
)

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

func (p Plan) spreads(decision *Decision, byCell map[string]map[string]Session, tasks []string) error {
	counts := p.counts(decision.Cells[0])
	most := func(margin float64) float64 {
		degrees := float64(p.Main.Tasks - 1)
		return margin * math.Sqrt(float64(p.Main.Tasks)) / (reviewanalysis.CriticalT(p.Judging.Level, degrees) + reviewanalysis.CriticalT(2*power-1, degrees))
	}
	var shares, logs []float64
	for _, task := range tasks {
		cheaper, stronger := byCell[decision.Cells[0]][task].Before, byCell[decision.Cells[1]][task].Before
		shares = append(shares, *cheaper.left(counts)-*stronger.left(counts))
		if *cheaper.cognitive() == 0 || *stronger.cognitive() == 0 {
			return fmt.Errorf("a change to %s has no cognitive complexity, so there is no ratio", task)
		}
		logs = append(logs, math.Log(*cheaper.cognitive() / *stronger.cognitive()))
	}
	for question, spread := range map[string]Spread{
		problemsLeft: {SD: deviation(shares), Most: most(p.Judging.ProblemsMargin)},
		complexity:   {SD: deviation(logs), Most: most(math.Log(p.Judging.ComplexityMargin))},
	} {
		spread.Least = spread.SD / math.Sqrt(float64(p.Main.Repeats))
		decision.Spread[question] = spread
		if spread.Least > spread.Most {
			decision.Questions[question] = dropped
		}
	}
	return nil
}

// trialSessions gives the sessions by cell and task, and the tasks that are complete in every cell of the plan.
func (p Plan) trialSessions(sessions []Session, leftOut *[]string) (map[string]map[string]Session, []string, error) {
	every := map[string]map[string]Session{}
	for _, session := range sessions {
		if session.End.measured() {
			return nil, nil, fmt.Errorf("%s was measured after the hook too, and the plan allows that only later", session.Record)
		}
		if every[session.Cell] == nil {
			every[session.Cell] = map[string]Session{}
		}
		every[session.Cell][session.Task] = session
	}
	byCell, tasks := map[string]map[string]Session{}, []string{}
	*leftOut = []string{}
	for _, cell := range p.Cells {
		byCell[cell.ID] = map[string]Session{}
	}
	for _, task := range p.Trial.Tasks {
		if i := slices.IndexFunc(p.Cells, func(cell Cell) bool { return !every[cell.ID][task].complete() }); i >= 0 {
			*leftOut = append(*leftOut, fmt.Sprintf("%s in %s", task, p.Cells[i].ID))
			continue
		}
		tasks = append(tasks, task)
		for _, cell := range p.Cells {
			byCell[cell.ID][task] = every[cell.ID][task]
		}
	}
	if len(tasks) < p.Trial.FewestTasks {
		return nil, nil, fmt.Errorf("only %d tasks have every problem and the complexity measured in every cell, and the plan asks for %d: missing are %v", len(tasks), p.Trial.FewestTasks, *leftOut)
	}
	return byCell, tasks, nil
}

func (s Session) complete() bool {
	for _, problem := range s.Before.Problems {
		if problem.Left == nil {
			return false
		}
	}
	return len(s.Before.Problems) > 0 && s.Before.Quality != nil
}

func deviation(values []float64) float64 {
	mean, squares := 0.0, 0.0
	for _, value := range values {
		mean += value / float64(len(values))
	}
	for _, value := range values {
		squares += (value - mean) * (value - mean)
	}
	return math.Sqrt(squares / float64(len(values)-1))
}
