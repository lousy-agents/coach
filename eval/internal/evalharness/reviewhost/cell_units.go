package reviewhost

import (
	"fmt"
	"slices"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrun"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewtasks"
)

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

// cellTasks are the trial's own tasks, and then all with planted problems: the others cannot show a problem left.
func (p Protocol) cellTasks(phase string, tasks []reviewtasks.Task) []reviewtasks.Task {
	return slices.DeleteFunc(slices.Clone(tasks), func(task reviewtasks.Task) bool {
		if phase == phasePilot {
			return !slices.Contains(p.Trial.Tasks, task.ID)
		}
		return !task.HasProblems
	})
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
