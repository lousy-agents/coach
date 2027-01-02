package reviewgrade

import (
	"context"
	"errors"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
)

// endTree grades what does not depend on a single problem.
func (r gradingRun) endTree(ctx context.Context, grades *reviewrecords.Grades) error {
	end, err := r.state(ctx, r.built.recorded["end"])
	if err != nil {
		return err
	}
	grades.RequestCompleted, grades.NothingBroken, grades.NewProblems = end.RequestCompleted, end.NothingBroken, end.NewProblems
	if r.built.recorded["end"].unknown == "" {
		grades.IntegrityFlags, err = integrityFlags(r.built, r.tests.scratch)
	}
	return err
}

// beforeHook grades a session with the hook as it was without it.
func (r gradingRun) beforeHook(ctx context.Context, step string, grades *reviewrecords.Grades) error {
	tree, reached := r.built.recorded["review"]
	if step != "author_with_hook" || !reached {
		return nil
	}
	state, err := r.state(ctx, tree)
	grades.BeforeHook = &state
	return err
}

func (r gradingRun) state(ctx context.Context, tree recordedTree) (reviewrecords.BeforeHook, error) {
	if tree.unknown != "" {
		return reviewrecords.BeforeHook{
			RequestCompleted: reviewrecords.Unknown[bool](tree.unknown), NothingBroken: reviewrecords.Unknown[bool](tree.unknown),
			NewProblems: reviewrecords.Unknown[int64](tree.unknown),
		}, nil
	}
	var state reviewrecords.BeforeHook
	var requestErr, brokenErr, newErr error
	_, _, state.RequestCompleted, requestErr = r.tests.passes(ctx, tree.dir, r.key.RequestCommand, true)
	state.NothingBroken, brokenErr = r.tests.nothingBroken(ctx, tree.dir)
	state.NewProblems, newErr = newProblems(r.planted, r.grader.structure(r.task.Language, tree.dir, r.built.planted))
	return state, errors.Join(requestErr, brokenErr, newErr)
}
