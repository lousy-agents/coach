package modelstudy

import (
	"context"
	"slices"
	"strings"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewquality"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewtasks"
)

const sessionStep = "author_with_hook"

// measurer turns one record and its grades into a session.
type measurer struct {
	plan           Plan
	tools          reviewquality.TypeScriptTools
	beforeHookOnly bool
	// cell names the cell of records from a study that has none.
	cell string
}

func (m measurer) session(ctx context.Context, task reviewtasks.Task, record reviewrecords.Record, grades reviewrecords.Grades) (Session, error) {
	made := Session{Record: record.Name(), Task: record.Task.ID, Language: record.Task.Language, Cell: m.cell, Repeat: record.Repeat, Ended: ended(record)}
	if m.cell == "" {
		made.Cell = strings.TrimPrefix(record.BlockID, record.Task.ID+"_")
	}
	before, reached := treeAt(record, "review")
	moment := "review"
	if !reached && !record.HookRan() {
		before, reached = treeAt(record, "end")
		moment = "end"
	}
	if m.beforeHookOnly {
		// The grader says "review" of the last code when no hook ran, and nothing at all of the end.
		moment = "review"
	}
	var err error
	if made.Before, err = m.state(ctx, task, before, reached, grades.Problems, moment); err != nil {
		return made, err
	}
	m.spend(&made.Before, record, true)
	if state := grades.BeforeHook; state != nil {
		made.Before.outcome(state.RequestCompleted, state.NothingBroken, state.NewProblems)
	}
	if m.beforeHookOnly {
		return made, nil
	}
	made.HookRan = record.HookRan()
	if !made.HookRan {
		made.Before.outcome(grades.RequestCompleted, grades.NothingBroken, grades.NewProblems)
	}
	end, there := treeAt(record, "end")
	if made.End, err = m.state(ctx, task, end, there, grades.Problems, "end"); err != nil {
		return made, err
	}
	m.spend(&made.End, record, false)
	made.End.outcome(grades.RequestCompleted, grades.NothingBroken, grades.NewProblems)
	return made, nil
}

func ended(record reviewrecords.Record) string {
	if len(record.Processes) > 0 {
		return record.Processes[len(record.Processes)-1].Exit.Reason
	}
	return record.Exit.Reason
}

func treeAt(record reviewrecords.Record, moment string) (reviewrecords.Tree, bool) {
	i := slices.IndexFunc(record.Trees, func(tree reviewrecords.Tree) bool { return tree.At == moment })
	if i < 0 {
		return reviewrecords.Tree{}, false
	}
	return record.Trees[i], true
}
