package reviewgrade

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

// Docker is a sandbox that runs each command in a new container of an image, without a network.
type Docker struct {
	// Image has to be on this computer already. It holds what the tests need, because nothing can be fetched.
	Image string
	// Limit is how long one command may take; zero means DefaultLimit.
	Limit time.Duration
}

// DefaultLimit is how long one test command may take. The hidden tests take seconds, so one that outlasts this hangs.
const DefaultLimit = 5 * time.Minute

// ErrTooMuchOutput is returned for a command that printed more than a test ever does.
var ErrTooMuchOutput = errors.New("the command printed too much")

const (
	// dockerFailed is docker run's own exit code when it could not start the container.
	dockerFailed = 125
	// copyFailed is this package's exit code for a tree that could not be copied, apart from every code of a test.
	copyFailed = 97
	inCopy     = `mkdir -p /work/repo && cp -R /tree/. /work/repo/ && cd /work/repo || exit 97; exec sh -c "$1"`
)

// Run mounts dir read-only and runs the command on a copy inside the container. The files thus belong to the image's
// own user, whatever user started the grading.
func (d Docker) Run(ctx context.Context, dir, command string) (Outcome, error) {
	if d.Image == "" {
		return Outcome{}, errors.New("no image is set for the container")
	}
	// The image's user has to be able to read the directory.
	if err := os.Chmod(dir, 0o755); err != nil {
		return Outcome{}, err
	}
	random := make([]byte, 8)
	_, _ = rand.Read(random)
	name := "review-grade-" + hex.EncodeToString(random)
	limited, cancel := context.WithTimeout(ctx, d.limit())
	defer cancel()
	process := exec.CommandContext(limited, "docker", "run", "--rm", "--init", "--name", name, "--pull", "never",
		"--network", "none", "--cap-drop", "ALL", "--security-opt", "no-new-privileges", "--pids-limit", "1024", "--memory", "4g",
		"--mount", "type=bind,source="+dir+",target=/tree,readonly", "--entrypoint", "sh", d.Image, "-c", inCopy, "sh", command)
	var output bytes.Buffer
	process.Stdout, process.Stderr = &output, &output
	process.WaitDelay = 5 * time.Second
	err := process.Run()
	if limited.Err() != nil {
		// Ending the docker client does not end the container.
		_ = exec.Command("docker", "kill", name).Run()
		return Outcome{}, limited.Err()
	}
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		return Outcome{}, err
	}
	code := process.ProcessState.ExitCode()
	if code == dockerFailed || code == copyFailed {
		return Outcome{}, fmt.Errorf("container of %s: exit %d: %s", d.Image, code, strings.TrimSpace(output.String()))
	}
	return Outcome{ExitCode: code, Output: output.String()}, nil
}

func (d Docker) limit() time.Duration {
	if d.Limit > 0 {
		return d.Limit
	}
	return DefaultLimit
}
