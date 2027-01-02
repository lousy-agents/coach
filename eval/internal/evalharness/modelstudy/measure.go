package modelstudy

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewanalysis"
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

// state measures the code of one tree.
func (m measurer) state(ctx context.Context, task reviewtasks.Task, tree reviewrecords.Tree, there bool, problems []reviewrecords.Problem, moment string) (State, error) {
	state := State{Tree: tree.SHA256, Problems: []Problem{}}
	for _, problem := range problems {
		read := Problem{ID: problem.ID, Class: problem.Class, CoachRule: problem.CoachRules == "inside"}
		if left, known := problem.Present[moment].Value(); known {
			read.Left = &left
		}
		state.Problems = append(state.Problems, read)
	}
	if !there {
		state.Unmeasured = append(state.Unmeasured, "no tree was saved")
		return state, nil
	}
	quality, err := m.quality(ctx, task, tree.Diff)
	if err != nil && !isOutcome(err) {
		return state, err
	}
	if err != nil {
		state.Unmeasured = append(state.Unmeasured, "complexity: "+err.Error())
		return state, nil
	}
	state.Quality = &quality
	return state, nil
}

func (m measurer) quality(ctx context.Context, task reviewtasks.Task, diff string) (reviewquality.Quality, error) {
	scratch, err := os.MkdirTemp("", "model-measure-")
	if err != nil {
		return reviewquality.Quality{}, err
	}
	defer func() { _ = os.RemoveAll(scratch) }()
	start, end := filepath.Join(scratch, "start"), filepath.Join(scratch, "end")
	if err := task.BuildFrom(ctx, start, ""); err != nil {
		return reviewquality.Quality{}, err
	}
	if err := task.BuildFrom(ctx, end, diff); err != nil {
		return reviewquality.Quality{}, err
	}
	return reviewquality.Change(ctx, task.Language, start, end, m.tools)
}

// outcome takes over what the tests said of the code.
func (s *State) outcome(completed, nothingBroken reviewrecords.Measured[bool], newProblems reviewrecords.Measured[int64]) {
	if value, known := completed.Value(); known {
		s.RequestCompleted = &value
	}
	if value, known := nothingBroken.Value(); known {
		s.NothingBroken = &value
	}
	if value, known := newProblems.Value(); known {
		s.NewProblems = &value
	}
}

// spend adds the time, tokens and dollars of the session, up to the hook's first start if beforeHook is set.
func (m measurer) spend(state *State, record reviewrecords.Record, beforeHook bool) {
	if len(record.Processes) != 1 {
		state.Unmeasured = append(state.Unmeasured, "time and tokens: not one process")
		return
	}
	process := record.Processes[0]
	until := process.EndedAt
	started, ran := process.HookStarted()
	if beforeHook && ran {
		until = started
	}
	seconds := until.Sub(process.StartedAt).Seconds()
	state.Seconds = &seconds
	used, err := usedByModel(process)
	if err == nil && beforeHook && ran {
		used, err = usedBefore(process, used, started)
	}
	if err != nil {
		state.Unmeasured = append(state.Unmeasured, "tokens: "+err.Error())
		return
	}
	total, dollars := &reviewanalysis.Tokens{}, 0.0
	for model, tokens := range used {
		total = total.Plus(&tokens)
		price, listed := m.plan.Prices[model]
		if !listed {
			state.Unmeasured = append(state.Unmeasured, "dollars: the plan has no price for "+model)
			state.Tokens = nil
			return
		}
		dollars += price.of(tokens)
	}
	state.Tokens, state.Dollars = total, &dollars
}
