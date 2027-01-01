package process

import (
	"context"
	"errors"
	"os/exec"

	"example.com/nightshift/internal/domain"
)

// Launcher starts a program and waits for it.
type Launcher struct{}

// Launch collects what the program prints on both of its streams. A program
// that a signal ended has exit code -1.
func (Launcher) Launch(ctx context.Context, job domain.Job) (domain.Exit, error) {
	if err := job.Validate(); err != nil {
		return domain.Exit{}, err
	}
	output, err := exec.CommandContext(ctx, job.Command[0], job.Command[1:]...).CombinedOutput()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return domain.Exit{Code: exit.ExitCode(), Output: output}, nil
	}
	if err != nil {
		return domain.Exit{}, err
	}
	return domain.Exit{Output: output}, nil
}
