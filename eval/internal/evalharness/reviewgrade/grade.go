package reviewgrade

import (
	"context"
	"errors"

	"github.com/lousy-agents/coach/eval/internal/evaldetect"
	"github.com/lousy-agents/coach/eval/internal/evalgrade/findingmatch"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewtasks"
)

// Sandbox runs one shell command at the root of a repository. The command may write to dir and may not reach a network.
type Sandbox interface {
	Run(ctx context.Context, dir, command string) (Outcome, error)
}

// Outcome is how a command ended by itself. A command that was stopped or could not start is an error.
type Outcome struct {
	ExitCode int
	Output   string
}

// Grader grades records of one study.
type Grader struct {
	// Version names the build of coach-eval that grades.
	Version  string
	Rules    findingmatch.Rules
	Gocognit evaldetect.Gocognit
	// SandboxFor gives the sandbox with a task's image.
	SandboxFor func(reviewtasks.Task) Sandbox
}

// Grade grades one encoded raw record of the task. grading is 1 for the first grading of the record.
func (g Grader) Grade(ctx context.Context, task reviewtasks.Task, rawRecord []byte, grading int) (reviewrecords.Grades, error) {
	return reviewrecords.Grades{}, errors.New("not implemented")
}
