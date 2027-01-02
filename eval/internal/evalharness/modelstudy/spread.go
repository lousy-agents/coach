package modelstudy

import (
	"fmt"
	"math"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewanalysis"
)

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
