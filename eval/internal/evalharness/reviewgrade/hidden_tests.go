package reviewgrade

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewtasks"
)

// brokenTest are the words with which Go and Node say that a test did not run because the code under it does not
// build or import. Such a test has not seen the problem.
var brokenTest = []string{
	"[build failed]", "[setup failed]", "ERR_MODULE_NOT_FOUND", "does not provide an export named", "ERR_INVALID_TYPESCRIPT_SYNTAX", "ERR_UNSUPPORTED_TYPESCRIPT_SYNTAX", endedByCode,
}

// killedTest are the words with which Go and Node say that the test's process was killed, as it is without memory.
var killedTest = []string{"signal: killed", "SIGKILL"}

// fullDisk is how Go and Node say that they could not write.
var fullDisk = []string{"no space left on device", "ENOSPC"}

// testRuns runs a task's tests on trees of one record.
type testRuns struct {
	task    reviewtasks.Task
	sandbox Sandbox
	planted string
	scratch string
	// superseded are the paths of the task's tests that the request makes out of date.
	superseded []string
}

// passes says whether a command exits 0 at the root of a copy of the tree, and what it printed.
func (r testRuns) passes(ctx context.Context, tree, command string, hidden bool) (bool, string, reviewrecords.Measured[bool], error) {
	outcome, reason, err := r.run(ctx, tree, command, hidden)
	switch {
	case err != nil || reason != "":
	case outcome.ExitCode != 0 && outcome.ExitCode != 1:
		reason = "unexpected_exit"
	case outcome.ExitCode == 0 && r.task.Language == "go" && !goTestEnded(outcome.Output, "pass"):
		reason = "no_test_ran"
	default:
		return outcome.ExitCode == 0, outcome.Output, reviewrecords.Known(outcome.ExitCode == 0), nil
	}
	return false, "", reviewrecords.Unknown[bool](reason), err
}

// run runs a command at the root of a copy of the tree, or says why it was stopped. Each command gets its own copy, so
// that what one test writes cannot change what the next one sees.
func (r testRuns) run(ctx context.Context, tree, command string, hidden bool) (outcome Outcome, stopped string, err error) {
	dir, err := os.MkdirTemp(r.scratch, "run-")
	if err != nil {
		return Outcome{}, "", err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	if err := r.prepare(tree, dir, hidden); err != nil {
		return Outcome{}, "", err
	}
	command = map[string]string{"go": `export GOFLAGS="$GOFLAGS -json"; `, "typescript": guardNode}[r.task.Language] + command
	outcome, err = r.sandbox.Run(ctx, dir, command)
	switch {
	case ctx.Err() != nil:
		return Outcome{}, "", ctx.Err()
	case errors.Is(err, context.DeadlineExceeded):
		return Outcome{}, "timed_out", nil
	case errors.Is(err, ErrTooMuchOutput):
		return Outcome{}, "too_much_output", nil
	case err != nil:
		return Outcome{}, "", fmt.Errorf("%s: %w", command, err)
	case outcome.ExitCode != 0 && says(outcome.Output, killedTest):
		return Outcome{}, "killed", nil
	case outcome.ExitCode != 0 && says(outcome.Output, fullDisk):
		return Outcome{}, "no_space", nil
	}
	return outcome, "", nil
}

// proves runs a hidden test that exits 1 when its problem is present.
func (r testRuns) proves(ctx context.Context, tree, command string) (reviewrecords.Measured[bool], error) {
	passed, output, answer, err := r.passes(ctx, tree, command, true)
	if _, known := answer.Value(); err != nil || !known {
		return answer, err
	}
	if !passed && (says(output, brokenTest) || r.task.Language == "go" && !goTestEnded(output, "fail")) {
		return reviewrecords.Unknown[bool]("proof_broken"), nil
	}
	return reviewrecords.Known(!passed), nil
}

func says(output string, signs []string) bool {
	return slices.ContainsFunc(signs, func(sign string) bool { return strings.Contains(output, sign) })
}

// goTestEnded says whether `go test -json` reports that a single test ended this way. What a test prints cannot pass
// for such a report, because go test reports it as output. The exit code alone says less: it is also 0 when the code
// under test ends the process, and 1 when Go refuses the module.
func goTestEnded(output, action string) bool {
	for line := range strings.Lines(output) {
		var event struct{ Action, Test string }
		if json.Unmarshal([]byte(line), &event) == nil && event.Action == action && event.Test != "" {
			return true
		}
	}
	return false
}

// prepare copies a tree and gives it the task's own tests: a test that the agent changed is put back, and one that it
// added is left out. The hidden tests are added only when asked for. In Go they then stand without the earlier tests,
// because one earlier test that no longer compiles would stop every hidden test in its package.
func (r testRuns) prepare(tree, dir string, hidden bool) error {
	if err := copyFiles(tree, dir, func(path string) bool { return !isTest(path) }); err != nil {
		return err
	}
	if !hidden {
		return copyFiles(r.planted, dir, func(path string) bool { return isTest(path) && !slices.Contains(r.superseded, path) })
	}
	if err := copyFiles(r.planted, dir, func(path string) bool {
		return isTest(path) && (!strings.HasSuffix(path, "_test.go") || strings.HasPrefix(path, "tests/"))
	}); err != nil {
		return err
	}
	return r.task.AddHiddenTests(dir)
}

func isTest(path string) bool {
	name := filepath.Base(path)
	return strings.HasPrefix(path, "tests/") || strings.HasSuffix(name, "_test.go") || strings.Contains(name, ".test.") || strings.Contains(name, ".spec.")
}

// copyFiles copies the regular files that are wanted, by their path from the root, without Git's data. A symbolic link
// is left out, because it could point outside the tree.
func copyFiles(from, to string, wanted func(path string) bool) error {
	return filepath.WalkDir(from, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(from, path)
		if err != nil {
			return err
		}
		if entry.IsDir() && entry.Name() == ".git" {
			return filepath.SkipDir
		}
		if !entry.Type().IsRegular() || !wanted(filepath.ToSlash(relative)) {
			return nil
		}
		target := filepath.Join(to, relative)
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
}
