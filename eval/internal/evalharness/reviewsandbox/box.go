package reviewsandbox

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os/exec"
	"strings"
	"time"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrun"
)

type box struct {
	docker  Docker
	name    string
	gateway string
}

// Put unpacks an archive as the agent's own user, so that the agent owns its files.
func (b *box) Put(ctx context.Context, dir string, archive []byte) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()
	command := b.docker.command(ctx, "exec", "--interactive", b.name, "tar", "--extract", "--file=-", "--directory="+dir)
	command.Stdin, command.WaitDelay = bytes.NewReader(archive), 5*time.Second
	if output, err := command.CombinedOutput(); err != nil {
		return fmt.Errorf("copying into %s: %w: %s", dir, err, strings.TrimSpace(string(output)))
	}
	return nil
}

// Get packs a directory, without the installed packages, which every box has already.
func (b *box) Get(ctx context.Context, path string) ([]byte, error) {
	if there, err := b.docker.output(ctx, "exec", b.name, "sh", "-c", `[ -d "$1" ] && echo there || echo missing`, "sh", path); err != nil {
		return nil, err
	} else if strings.TrimSpace(there) != "there" {
		return nil, fmt.Errorf("%s: %w", path, fs.ErrNotExist)
	}
	archive, err := b.docker.output(ctx, "exec", b.name, "tar", "--create", "--file=-", "--exclude=node_modules", "--warning=no-file-changed", "--directory="+path, ".")
	return []byte(archive), err
}

// Exec runs a program in the box. Docker's own failures are errors, and the program's exit code is not. When ctx ends,
// everything the program started is killed, and the box stays usable.
func (b *box) Exec(ctx context.Context, command reviewrun.Command) (reviewrun.ExitCode, error) {
	started := b.docker.command(context.WithoutCancel(ctx), append([]string{"exec", "--interactive", b.name}, command.Args...)...)
	started.Stdin, started.Stdout = command.Stdin, command.Stdout
	var problems bytes.Buffer
	started.Stderr = &problems
	started.WaitDelay = 10 * time.Second
	if err := started.Start(); err != nil {
		return reviewrun.ExitCode{}, err
	}
	killed := make(chan struct{})
	stop := context.AfterFunc(ctx, func() { defer close(killed); b.kill(started) })
	err := started.Wait()
	if !stop() {
		// It kills whatever it finds in the box, so nothing else may start there before it has ended.
		<-killed
	}
	if ctx.Err() != nil {
		return reviewrun.ExitCode{}, context.Cause(ctx)
	}
	return b.exitCode(err, problems.String())
}

func (b *box) kill(started *exec.Cmd) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	_, _ = b.docker.output(ctx, "exec", b.name, "stop-everything")
	time.AfterFunc(5*time.Second, func() { _ = started.Process.Kill() })
}

func (b *box) exitCode(err error, problems string) (reviewrun.ExitCode, error) {
	if err == nil {
		return reviewrun.ExitCode{Known: true}, nil
	}
	var exit *exec.ExitError
	if !errors.As(err, &exit) {
		return reviewrun.ExitCode{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	running, inspectErr := b.docker.output(ctx, "inspect", "--format", "{{.State.Running}}", b.name)
	if inspectErr != nil || strings.TrimSpace(running) != "true" {
		return reviewrun.ExitCode{}, fmt.Errorf("the container stopped: %s", strings.TrimSpace(problems))
	}
	code := int64(exit.ExitCode())
	switch {
	case code >= 125 && code <= 127:
		return reviewrun.ExitCode{}, fmt.Errorf("docker could not run the program (exit %d): %s", code, strings.TrimSpace(problems))
	case code > 128 || code < 0:
		return reviewrun.ExitCode{}, nil
	}
	return reviewrun.ExitCode{Code: code, Known: true}, nil
}

// Close removes the container and its network.
func (b *box) Close() error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	_, containerErr := b.docker.output(ctx, "rm", "--force", "--volumes", b.name)
	_, _ = b.docker.output(ctx, "network", "disconnect", "--force", b.name, b.gateway)
	_, networkErr := b.docker.output(ctx, "network", "rm", b.name)
	return errors.Join(containerErr, networkErr)
}
