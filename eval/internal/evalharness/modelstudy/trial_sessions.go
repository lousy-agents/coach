package modelstudy

import (
	"fmt"
	"slices"
)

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
