package reviewhost

import (
	"context"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewlabels"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewtasks"
)

func drawFindings(ctx context.Context, records []Record, tasks []reviewtasks.Task, seed string) (Sample, error) {
	sample, err := reviewlabels.Draw(ctx, records, tasks, seed)
	return Sample{Items: sample.Items, Key: sample.Key}, err
}
