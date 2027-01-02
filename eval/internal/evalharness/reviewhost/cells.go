package reviewhost

import (
	"errors"
	"fmt"
	"slices"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrun"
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

// unit is one block: a task, and in a study of cells the cell and the repeat too.
type unit struct {
	task   reviewtasks.Task
	cell   Cell
	repeat int
}

func (c Cell) unit(task reviewtasks.Task, repeat int) unit {
	if !c.Rules {
		task = task.WithoutRules()
	}
	return unit{task: task, cell: c, repeat: repeat}
}

func (u unit) block(attempt int) reviewrun.Block {
	return reviewrun.Block{Task: u.task, Cell: u.cell.ID, Repeat: u.repeat, Attempt: attempt}
}

func (p Protocol) hasCells() bool { return len(p.Cells) > 0 }

func (p Protocol) cell(id string) (Cell, bool) {
	i := slices.IndexFunc(p.Cells, func(cell Cell) bool { return cell.ID == id })
	if i < 0 {
		return Cell{}, false
	}
	return p.Cells[i], true
}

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

// units are the blocks of a phase by their ID, and the order in which they run.
func (p Protocol) units(phase string, all, chosen []reviewtasks.Task) (map[string]unit, []string) {
	units := map[string]unit{}
	if p.hasCells() {
		p.cellUnits(phase, chosen, units)
		return units, reviewrun.BlockOrder(sortedKeys(units), p.Seeds.Order)
	}
	for _, task := range chosen {
		units[task.ID] = unit{task: task}
	}
	if phase == phasePilot {
		return units, reviewrun.BlockOrder(sortedKeys(units), p.Seeds.Order)
	}
	return units, slices.DeleteFunc(p.seededOrder(all), func(id string) bool { _, in := units[id]; return !in })
}

func (p Protocol) cellUnits(phase string, tasks []reviewtasks.Task, into map[string]unit) {
	cells, repeats := p.Trial.Cells, 1
	if phase == phaseConfirmatory {
		cells, repeats = p.Main.Cells, p.Main.Repeats
	}
	for _, task := range p.cellTasks(phase, tasks) {
		for _, id := range cells {
			cell, _ := p.cell(id)
			for repeat := 1; repeat <= repeats; repeat++ {
				u := cell.unit(task, repeat)
				into[fmt.Sprintf("%s.%d", u.block(1).ID(), repeat)] = u
			}
		}
	}
}

// mostBlocks is how many blocks the trial and the main runs have together.
func (p Protocol) mostBlocks() int {
	return len(p.Trial.Tasks)*len(p.Trial.Cells) + p.Main.Tasks*len(p.Main.Cells)*p.Main.Repeats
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

// cellTasks are the trial's own tasks, and then all with planted problems: the others cannot show a problem left.
func (p Protocol) cellTasks(phase string, tasks []reviewtasks.Task) []reviewtasks.Task {
	return slices.DeleteFunc(slices.Clone(tasks), func(task reviewtasks.Task) bool {
		if phase == phasePilot {
			return !slices.Contains(p.Trial.Tasks, task.ID)
		}
		return !task.HasProblems
	})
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

// rehearsed are the blocks of the rehearsal: each pilot task, in every cell if there are cells.
func (p Protocol) rehearsed(tasks []reviewtasks.Task) []unit {
	var units []unit
	for _, task := range tasks {
		if !p.hasCells() {
			units = append(units, unit{task: task})
		}
		for _, cell := range p.Cells {
			units = append(units, cell.unit(task, 1))
		}
	}
	return units
}
