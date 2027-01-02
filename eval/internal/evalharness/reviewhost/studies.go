package reviewhost

import "fmt"

// Study is where one study has its plan, its prompts and its records. These are fixed in the program, so that nothing
// it reads can send it to another branch.
type Study struct {
	Name string
	// Start is the owner's command that runs it.
	Start string
	// Draft is the plan that a run starts from, and Frozen the one that releases the main runs.
	Draft, Frozen string
	Prompts       string
	// Branch is the one the plan is read from, and Results the one that the records are pushed to, under Records.
	Branch, Results, Records string
}

// FirstStudy compares Coach with a blind review, and ModelStudy a cheaper model that has Coach's hook with a stronger one.
var (
	FirstStudy = Study{
		Name: "coach-vs-blind-review", Start: "mise run eval-review-start", Draft: "docs/evaluation/review-study/protocol.draft.json", Frozen: "eval/protocol/coach-vs-blind-review.json",
		Prompts: "docs/evaluation/review-study/prompts", Branch: "claude/project-thread-06apl8", Results: "review-study-results", Records: "eval/review-study/records",
	}
	ModelStudy = Study{
		Name: "hook-and-model", Start: "mise run eval-model-start", Draft: "docs/evaluation/model-study/protocol.draft.json", Frozen: "eval/protocol/hook-and-model.json",
		Prompts: "docs/evaluation/model-study/prompts", Branch: "claude/project-thread-06apl8-analysis", Results: "model-study-results", Records: "eval/model-study/records",
	}
)

func (s Study) orFirst() Study {
	if s.Name == "" {
		return FirstStudy
	}
	return s
}

// ofOther says whether a saved run is one of another study. It has nothing that this study could go on from.
func (s Study) ofOther(run state) bool {
	name := run.Study
	if name == "" {
		name = FirstStudy.Name
	}
	return name != s.Name
}

func (r *Runner) study() Study { return r.Study.orFirst() }
func (h *Host) study() Study   { return h.Study.orFirst() }

func studyNamed(name string) (Study, error) {
	for _, study := range []Study{FirstStudy, ModelStudy} {
		if study.Name == name {
			return study, nil
		}
	}
	return Study{}, fmt.Errorf("there is no study %q", name)
}
