package reviewhost

import (
	"errors"
	"fmt"
	"slices"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewtasks"
)

// ModelEffort is a model and the effort it works at.
type ModelEffort struct {
	Model  string `json:"model"`
	Effort string `json:"effort"`
}

// Cell is what a study of cells compares: a model with its effort, in a project with or without written rules.
type Cell struct {
	ID string `json:"id"`
	ModelEffort
	Rules bool `json:"rules"`
}

// trial is the small first round of a study of cells. Each cell runs once on each task.
type trial struct {
	Tasks []string `json:"tasks"`
	Cells []string `json:"cells"`
}

// mainRuns are the runs that count. The trial decides their two cells and the questions they answer.
type mainRuns struct {
	Cells []string `json:"cells"`
	// Tasks is how many tasks with planted problems there are, which are all that the main runs use.
	Tasks   int `json:"tasks"`
	Repeats int `json:"repeats"`
	// Questions says of each whether it is "asked" or "dropped". A draft says "undecided".
	Questions map[string]string `json:"questions"`
}

func (p Protocol) hasCells() bool { return len(p.Cells) > 0 }

func (p Protocol) cell(id string) (Cell, bool) {
	i := slices.IndexFunc(p.Cells, func(cell Cell) bool { return cell.ID == id })
	if i < 0 {
		return Cell{}, false
	}
	return p.Cells[i], true
}

// permits says which model of the protocol the owner has not allowed.
func (p Permission) permits(protocol Protocol) error {
	var missing []error
	for _, cell := range protocol.Cells {
		if !slices.Contains(p.Models, cell.ModelEffort) {
			missing = append(missing, fmt.Errorf("decision 15.15 does not allow %s at %s effort", cell.Model, cell.Effort))
		}
	}
	return errors.Join(missing...)
}

// mostBlocks is how many blocks the trial and the main runs have together.
func (p Protocol) mostBlocks() int {
	return len(p.Trial.Tasks)*len(p.Trial.Cells) + p.Main.Tasks*len(p.Main.Cells)*p.Main.Repeats
}

// pilotOf are the tasks of the first phase. A study of cells tries out tasks of the main runs, whose records it then
// leaves out.
func (p Protocol) pilotOf(tasks []reviewtasks.Task) []reviewtasks.Task {
	if p.hasCells() {
		return tasks
	}
	return pilotTasks(tasks)
}

// labelReserve is what has to be left for the labelling, which a study of cells does not have: its agents give no findings.
func (p Protocol) labelReserve() (trials int, tokens int64) {
	if p.hasCells() {
		return 0, 0
	}
	return labelCalls, labelCalls * labelTokens
}
