package reviewsandbox

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// Docker is the docker command. Program is its path, or empty for "docker".
type Docker struct {
	Program string
	// Limit is the longest that a short call may take. Zero means three minutes.
	Limit time.Duration
}

func (d Docker) command(ctx context.Context, args ...string) *exec.Cmd {
	program := d.Program
	if program == "" {
		program = "docker"
	}
	return exec.CommandContext(ctx, program, args...)
}

func (d Docker) output(ctx context.Context, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, cmp.Or(d.Limit, 3*time.Minute))
	defer cancel()
	command := d.command(ctx, args...)
	command.WaitDelay = 5 * time.Second
	var problems bytes.Buffer
	command.Stderr = &problems
	output, err := command.Output()
	if err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			return "", errors.New("the docker command was not found")
		}
		if ctx.Err() != nil {
			return "", fmt.Errorf("docker %s did not answer: %w", args[0], ctx.Err())
		}
		return "", fmt.Errorf("docker %s: %w: %s", args[0], err, strings.TrimSpace(problems.String()))
	}
	return string(output), nil
}

// Server is what the check reads about Docker.
type Server struct {
	Version    string
	Processors int
	MemoryMiB  int64
}

func (d Docker) Server(ctx context.Context) (Server, error) {
	text, err := d.output(ctx, "info", "--format", "{{.ServerVersion}} {{.NCPU}} {{.MemTotal}}")
	if err != nil {
		return Server{}, err
	}
	var server Server
	var bytes int64
	if _, err := fmt.Sscan(text, &server.Version, &server.Processors, &bytes); err != nil {
		return Server{}, fmt.Errorf("docker info printed %q: %w", strings.TrimSpace(text), err)
	}
	server.MemoryMiB = bytes >> 20
	return server, nil
}

// FreeDiskGiB is the space that containers have, which on a Mac is not the computer's own.
func (d Docker) FreeDiskGiB(ctx context.Context, image string) (int, error) {
	text, err := d.output(ctx, "run", "--rm", "--network", "none", "--label", label, image, "df", "--output=avail", "--block-size=1G", "/")
	if err != nil {
		return 0, err
	}
	fields := strings.Fields(text)
	return strconv.Atoi(fields[len(fields)-1])
}
