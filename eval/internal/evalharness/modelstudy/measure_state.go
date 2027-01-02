package modelstudy

import (
	"context"
	"os"
	"path/filepath"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewquality"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewtasks"
)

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
