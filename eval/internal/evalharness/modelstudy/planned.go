package modelstudy

import (
	"fmt"
	"maps"
	"slices"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewtasks"
)

// Measurements are the sessions of one phase, and the planned ones that could not be measured.
type Measurements struct {
	Sessions []Session `json:"sessions"`
	LeftOut  []LeftOut `json:"left_out"`
}

// LeftOut is a planned session without a measurement.
type LeftOut struct {
	Session string `json:"session"`
	Reason  string `json:"reason"`
}

func blockName(task, cell string, repeat int) string {
	return fmt.Sprintf("%s_%s.%d", task, cell, repeat)
}

// planned are the blocks of the trial while the plan has not decided on the main runs, and then those of the main runs.
func (p Plan) planned(tasks []reviewtasks.Task) []string {
	names, cells, repeats := p.Trial.Tasks, p.Trial.Cells, 1
	if p.decided() == nil {
		names, cells, repeats = nil, p.Main.Cells, p.Main.Repeats
		for _, task := range tasks {
			if task.Phase == "confirmatory" && task.HasProblems {
				names = append(names, task.ID)
			}
		}
	}
	var blocks []string
	for _, task := range names {
		for _, cell := range cells {
			for repeat := 1; repeat <= repeats; repeat++ {
				blocks = append(blocks, blockName(task, cell, repeat))
			}
		}
	}
	slices.Sort(blocks)
	return blocks
}

// blocksToMeasure are the planned ones. A record that is not planned is an error, because it could be of another study.
// Records of a study without cells have no such plan, and all that are there are taken.
func (m measurer) blocksToMeasure(files sessionFiles, tasks []reviewtasks.Task) ([]string, error) {
	found := slices.Sorted(maps.Keys(files.tries))
	if m.cell != "" {
		return found, nil
	}
	planned := m.plan.planned(tasks)
	for _, block := range found {
		if !slices.Contains(planned, block) {
			return nil, fmt.Errorf("%s is not a session of this plan", block)
		}
	}
	return planned, nil
}
