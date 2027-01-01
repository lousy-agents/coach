package reviewhost

import (
	"context"
	"errors"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewtasks"
)

// drawFindings is replaced by the grading thread's drawing once that is merged.
func drawFindings(context.Context, []Record, []reviewtasks.Task, string) (Sample, error) {
	return Sample{}, errors.New("the drawing of findings is not connected yet")
}
