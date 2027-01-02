package reviewhost

import (
	"errors"
	"fmt"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewtasks"
)

// checkCells refuses a plan whose cells cannot be told apart or whose trial names what is not there.
func (p Protocol) checkCells() error {
	if !p.hasCells() {
		return nil
	}
	ids := map[string]bool{}
	for _, cell := range p.Cells {
		if cell.ID == "" || cell.Model == "" || cell.Effort == "" || ids[cell.ID] {
			return fmt.Errorf("the cell %q has no id, model or effort, or its id is not its own", cell.ID)
		}
		ids[cell.ID] = true
	}
	for _, id := range p.Trial.Cells {
		if !ids[id] {
			return fmt.Errorf("the trial names the cell %q, which the protocol does not have", id)
		}
	}
	if len(p.Trial.Cells) == 0 || len(p.Trial.Tasks) == 0 || p.Main.Repeats < 1 || p.Main.Tasks < 1 || len(p.Main.Cells) != 2 {
		return errors.New("a protocol with cells needs a trial, and main runs of two cells")
	}
	return nil
}

// mainChoice says why the main runs cannot be of the two cells that the frozen plan names. They have to be two models
// in the same kind of project, or the comparison would be of the rules too.
func (p Protocol) mainChoice() error {
	if !p.hasCells() {
		return nil
	}
	first, known := p.cell(p.Main.Cells[0])
	second, alsoKnown := p.cell(p.Main.Cells[1])
	if !known || !alsoKnown || first.ModelEffort == second.ModelEffort || first.Rules != second.Rules {
		return errors.New("main.cells does not name two models of the plan with the same setting of the rules")
	}
	asked := 0
	for name, state := range p.Main.Questions {
		if state != "asked" && state != "dropped" {
			return fmt.Errorf("main.questions.%s is not decided", name)
		}
		if state == "asked" {
			asked++
		}
	}
	if asked == 0 {
		return errors.New("main.questions asks nothing")
	}
	return nil
}

// checkTasks compares the numbers of tasks that a phase has with those that the plan states.
func (p Protocol) checkTasks(phase string, tasks []reviewtasks.Task) error {
	stated := p.Main.Tasks
	if phase == phasePilot {
		stated = len(p.Trial.Tasks)
	}
	if found := len(p.cellTasks(phase, tasks)); p.hasCells() && found != stated {
		return fmt.Errorf("the plan states %d tasks for this phase, and there are %d", stated, found)
	}
	return nil
}
