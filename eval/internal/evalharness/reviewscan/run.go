package reviewscan

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewtasks"
)

// longest is far above any scan seen, so that a hang ends the command with a message.
const longest = 5 * time.Minute

type report struct {
	json         []byte
	milliseconds int64
}

func (s scanner) reportOn(ctx context.Context, task reviewtasks.Task, variant reviewtasks.Variant, dir, home string) (report, error) {
	if err := task.Build(ctx, dir, variant); err != nil {
		return report{}, err
	}
	// Coach follows no link out of the repository, so the packages are copied.
	if task.Language == "typescript" && s.nodeModules != "" {
		if err := os.CopyFS(filepath.Join(dir, "node_modules"), os.DirFS(s.nodeModules)); err != nil {
			return report{}, err
		}
	}
	return s.run(ctx, dir, home)
}

// run gives coach only a path and a home of its own, so that neither the caller's caches nor settings change a result.
func (s scanner) run(ctx context.Context, dir, home string) (report, error) {
	if err := os.MkdirAll(home, 0o755); err != nil {
		return report{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, longest)
	defer cancel()
	command := exec.CommandContext(ctx, s.coach, "codesignal", "--worktree", "--no-interactive", "--fail-on-incomplete-coverage", "--format", "json")
	var stdout, stderr bytes.Buffer
	command.Dir, command.Stdout, command.Stderr = dir, &stdout, &stderr
	command.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + home, "GOTOOLCHAIN=local", "GOPROXY=off"}
	// Without this, a process that coach left behind could hold its output open past the limit.
	command.WaitDelay = 5 * time.Second
	started := time.Now()
	if err := command.Run(); err != nil {
		return report{}, fmt.Errorf("coach: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	return report{json: stdout.Bytes(), milliseconds: time.Since(started).Milliseconds()}, nil
}

func (s scanner) keep(name string, report []byte) error {
	if s.reports == "" {
		return nil
	}
	if err := os.MkdirAll(s.reports, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(s.reports, name), report, 0o644)
}
