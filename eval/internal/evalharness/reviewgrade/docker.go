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
	// GoCache is the volume with Go's compiled standard library, for a Go task. Each command works on a copy of it.
	GoCache string
	// Limit is how long one command may take; zero means DefaultLimit.
	Limit time.Duration
}

// DefaultLimit is how long one test command may take. The hidden tests take seconds, so one that outlasts this hangs.
const DefaultLimit = 5 * time.Minute

// ErrTooMuchOutput is returned for a command that printed more than a test ever does.
var ErrTooMuchOutput = errors.New("the command printed too much")

// maxOutput is far above what the tests of a task print.
const maxOutput = 32 << 20

// The wrapper's own exit codes. Docker's client ends with 1 when it cannot reach the daemon, and a container without
// memory ends with 137, so a test's own code is never passed on as it is.
const (
	testPassed = 10
	testFailed = 11
	testOther  = 12
	inCopy     = `export HOME=/tmp; if [ -d /go-cache ]; then cp -R /go-cache/go-build /tmp/ && export GOCACHE=/tmp/go-build || exit 97; fi; cp -R /tree/. /work/repo/ && cd /work/repo || exit 97; sh -c "$1"; case $? in 0) exit 10;; 1) exit 11;; *) exit 12;; esac`
)

// Run mounts dir read-only and runs the command on a copy that the container keeps in memory. The user is that of the
// study's image, and never root.
func (d Docker) Run(ctx context.Context, dir, command string) (Outcome, error) {
	if d.Image == "" {
		return Outcome{}, errors.New("no image is set for the container")
	}
	// The container's user has to be able to read the directory.
	if err := os.Chmod(dir, 0o755); err != nil {
		return Outcome{}, err
	}
	random := make([]byte, 8)
	_, _ = rand.Read(random)
	name := "review-grade-" + hex.EncodeToString(random)
	limited, cancel := context.WithTimeout(ctx, d.limit())
	defer cancel()
	arguments := []string{"run", "--rm", "--init", "--name", name, "--pull", "never",
		"--network", "none", "--cap-drop", "ALL", "--security-opt", "no-new-privileges", "--user", "1000:1000",
		"--pids-limit", "1024", "--memory", "3g", "--cpus", "2", "--tmpfs", "/work/repo:exec,mode=1777,size=512m",
		"--mount", "type=bind,source=" + dir + ",target=/tree,readonly"}
	if d.GoCache != "" {
		arguments = append(arguments, "--mount", "type=volume,source="+d.GoCache+",target=/go-cache,readonly")
	}
	process := exec.CommandContext(limited, "docker", append(arguments, "--entrypoint", "sh", d.Image, "-c", inCopy, "sh", command)...)
	output := limitedOutput{stop: cancel}
	process.Stdout, process.Stderr = &output, &output
	process.WaitDelay = 5 * time.Second
	err := process.Run()
	if limited.Err() != nil {
		// Ending the docker client does not end the container.
		_ = exec.Command("docker", "kill", name).Run()
		if output.full {
			return Outcome{}, ErrTooMuchOutput
		}
		return Outcome{}, limited.Err()
	}
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		return Outcome{}, err
	}
	switch code := process.ProcessState.ExitCode(); code {
	case testPassed, testFailed, testOther:
		return Outcome{ExitCode: code - testPassed, Output: output.String()}, nil
	default:
		return Outcome{}, fmt.Errorf("container of %s did not run the test: exit %d: %s", d.Image, code, strings.TrimSpace(output.String()))
	}
}

// limitedOutput stops a command that prints more than maxOutput.
type limitedOutput struct {
	kept bytes.Buffer
	stop func()
	full bool
}

func (o *limitedOutput) String() string { return o.kept.String() }

func (o *limitedOutput) Write(data []byte) (int, error) {
	if o.kept.Len()+len(data) > maxOutput {
		o.full = true
		o.stop()
		return 0, ErrTooMuchOutput
	}
	return o.kept.Write(data)
}

func (d Docker) limit() time.Duration {
	if d.Limit > 0 {
		return d.Limit
	}
	return DefaultLimit
}
