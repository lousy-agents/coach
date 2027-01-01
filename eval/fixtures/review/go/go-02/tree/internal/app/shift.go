// Package app runs a list of jobs from the first to the last.
package app

import (
	"context"
	"errors"
	"fmt"

	"example.com/nightshift/internal/domain"
)

// ErrInterrupted reports that the run was cancelled before its last job ended.
var ErrInterrupted = errors.New("interrupted")

// Launcher runs one job to its end. Its error means that the program did not
// start.
type Launcher interface {
	Launch(ctx context.Context, job domain.Job) (domain.Exit, error)
}

// Reporter shows how a job ended.
type Reporter interface {
	Report(job, ending string, output []byte) error
}

// Shift runs jobs one at a time.
type Shift struct {
	Launcher Launcher
	Reporter Reporter
}

// Run goes through all jobs, whether or not one fails, and returns how many did
// not succeed.
func (s Shift) Run(ctx context.Context, jobs []domain.Job) (int, error) {
	unsuccessful := 0
	var problems []error
	for _, job := range jobs {
		exit, err := s.Launcher.Launch(ctx, job)
		if ctx.Err() != nil {
			return unsuccessful, errors.Join(append(problems, fmt.Errorf("%w at job %s", ErrInterrupted, job.Name))...)
		}
		ending := exit.Describe()
		if err != nil {
			ending = fmt.Sprintf("not-started (%v)", err)
		}
		if err != nil || exit.Code != 0 {
			unsuccessful++
		}
		if err := s.Reporter.Report(job.Name, ending, exit.Output); err != nil {
			problems = append(problems, fmt.Errorf("report job %s: %w", job.Name, err))
		}
	}
	return unsuccessful, errors.Join(problems...)
}
