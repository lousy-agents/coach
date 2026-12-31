package reviewgrade

import (
	"context"
	"errors"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewtasks"
)

// CheckTask grades trees of a task with a known answer and returns what is graded otherwise.
func (g Grader) CheckTask(ctx context.Context, task reviewtasks.Task, repeats int) ([]string, error) {
	return nil, errors.New("not implemented")
}
