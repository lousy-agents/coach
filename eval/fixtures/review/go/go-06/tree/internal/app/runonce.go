package app

import (
	"context"
	"fmt"

	"example.com/switchyard/internal/domain"
)

// Converter turns the image at source into the image at target.
type Converter interface {
	Convert(ctx context.Context, source, target string) error
}

// Saver keeps a snapshot where the next command can find it.
type Saver interface {
	Save(domain.Snapshot) error
}

// RunOnce tries every waiting job one time, oldest first, and returns how many
// of them failed. The queue is saved after each job.
func RunOnce(ctx context.Context, q *Queue, conv Converter, saver Saver) (failed int, err error) {
	for _, job := range q.Snapshot().Jobs {
		if job.State != domain.Waiting {
			continue
		}
		if err := ctx.Err(); err != nil {
			return failed, err
		}
		cause := conv.Convert(ctx, job.Source, job.Target)
		if cause != nil {
			failed++
		}
		if err := q.Record(job.ID, cause); err != nil {
			return failed, err
		}
		if err := saver.Save(q.Snapshot()); err != nil {
			return failed, fmt.Errorf("save after job %d: %w", job.ID, err)
		}
	}
	return failed, nil
}
