package reviewanalysis

// BugKinds counts how often each kind of planted problem was fixed as a bug in public projects, per language. Go: 126
// pull requests that maintainers labeled as bug fixes (docs/evaluation/review-study/tasks/go-mistakes.md). TypeScript:
// 633 reports, by the closest kind (docs/evaluation/review-study/tasks/typescript.md). A kind that is not here has no
// weight. The protocol states the same counts.
var BugKinds = map[string]map[string]int{
	"go": {
		"wrong_boundary_condition_or_argument": 31, "missing_validation_or_permission": 14, "shared_state_or_missing_await": 8,
		"dropped_error": 4, "unreleased_resource": 2, "check_then_act": 1,
	},
	"typescript": {
		"wrong_boundary_condition_or_argument": 59, "missing_validation_or_permission": 52, "shared_state_or_missing_await": 21,
		"dropped_error": 5,
	},
}

// bugWeightedGapRate gives each kind its share of the listed bugs, divided evenly over its planted problems. A task's
// value is its part of the sum, times the number of tasks with problems, so that the mean over the tasks is the rate.
// It has no value when none of the planted kinds is listed.
func bugWeightedGapRate(blocks []Block, arm string) metric {
	planted, tasks := map[string]int{}, 0
	for _, block := range blocks {
		problems := block.Arms[arm].Problems
		tasks += min(1, len(problems))
		for _, problem := range problems {
			planted[problem.Class]++
		}
	}
	listed := 0
	for class := range planted {
		listed += bugsLike(blocks, class)
	}
	weight := func(problem Problem) float64 {
		return float64(tasks*bugsLike(blocks, problem.Class)) / float64(listed*planted[problem.Class])
	}
	return metric{
		read: func(arm string, result Result) (*float64, bool) {
			if listed == 0 || len(result.Problems) == 0 {
				return nil, false
			}
			total := 0.0
			for _, problem := range result.Problems {
				total += weight(problem) * (1 - byPlace(arm, problem))
			}
			return &total, true
		},
		leastStep: func(result Result) float64 {
			most := 0.0
			for _, problem := range result.Problems {
				most = max(most, weight(problem))
			}
			return most
		},
	}
}

func bugsLike(blocks []Block, class string) int { return BugKinds[blocks[0].Language][class] }
