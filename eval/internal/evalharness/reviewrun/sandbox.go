package reviewrun

import (
	"context"
	"io"
)

// Kind says what a box has besides the coding agent.
type Kind string

const (
	// Plain has no Coach, no hook and nothing that names either.
	Plain Kind = "plain"
	// WithCoach has Coach on its PATH.
	WithCoach Kind = "coach"
	// WithHook has Coach on its PATH and the documented self-review hook in the agent's settings.
	WithHook Kind = "hook"
)

// Sandbox opens boxes that share nothing with each other or with the host.
type Sandbox interface {
	Open(ctx context.Context, kind Kind) (Box, error)
}

// Box is one isolated machine for one agent process. Get returns fs.ErrNotExist for a path that is not there.
type Box interface {
	Put(ctx context.Context, dir string, archive []byte) error
	Get(ctx context.Context, path string) ([]byte, error)
	Exec(ctx context.Context, command Command) (ExitCode, error)
	Close() error
}

// Command is a program of the box. An error from Exec means that the box failed, and not the program.
type Command struct {
	Args   []string
	Stdin  io.Reader
	Stdout io.Writer
}

// ExitCode is a program's exit code. It is not known when a signal ended the program.
type ExitCode struct {
	Code  int64
	Known bool
}

// Where things are in every box. None is under a home directory, because the privacy scan holds back such paths.
const (
	repositoryDir = "/work/repo"
	outputDir     = "/work/out"
	sessionDir    = "/work/session"
	findingsFile  = outputDir + "/findings.jsonl"
	lineTimesFile = outputDir + "/line-times.txt"
	coachRunsFile = outputDir + "/coach-runs.jsonl"
	hookTreeFile  = outputDir + "/hook-tree.txt"
)
