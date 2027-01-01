package evalfreshclone

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"time"
)

const runTimeout = 5 * time.Minute

// ExecRunner runs a coach binary the way a first-time user's shell would: the
// caller's PATH, but a throwaway HOME and none of the CI, mise or Node
// variables an engineer's shell has accumulated.
type ExecRunner struct {
	Coach string
	Home  string
}

// Run implements Runner.
func (r ExecRunner) Run(ctx context.Context, dir string, args []string) Result {
	ctx, cancel := context.WithTimeout(ctx, runTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, r.Coach, args...)
	cmd.Dir = dir
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + r.Home, "LANG=C.UTF-8"}
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	result := Result{Stdout: stdout.String(), Stderr: stderr.String()}
	var exit *exec.ExitError
	switch {
	case err == nil:
	case errors.As(err, &exit):
		result.ExitCode = exit.ExitCode()
	default:
		result.StartErr = err
	}
	return result
}
