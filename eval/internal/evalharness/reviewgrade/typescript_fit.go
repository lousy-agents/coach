package reviewgrade

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
)

// compilerTime is far above what one tree takes, which is less than a second.
const compilerTime = time.Minute

// typeErrors are the compiler's complaints about a task's hidden tests.
type typeErrors map[complaint]bool

// complaint is "<file>(<line>,<column>) <code>". The words are left out, because they name types of the code under test.
type complaint string

// about says whether a command runs the file that the complaint is about.
func (c complaint) about(command string) bool {
	file, _, _ := strings.Cut(string(c), "(")
	return strings.Contains(command, file)
}

var (
	typeError = regexp.MustCompile(`(?m)^(tests/[^(\n]+\(\d+,\d+\)): error (TS\d+)`)
	// placedError is a complaint about a file. A failure without one is the compiler's own.
	placedError = regexp.MustCompile(`(?m)^[^(\n]+\(\d+,\d+\): error TS\d+`)
)

// typeErrors finds where the hidden tests no longer fit the code of a tree, as after a change of a signature. Node
// runs such a test all the same. Its call then fails inside the function, which can read as a problem or as its repair.
// Go's compiler refuses such a test. Only the pinned compiler reads the tree, and no code of it runs.
func (r testRuns) typeErrors(ctx context.Context, compiler string, limit time.Duration, tree string) (typeErrors, error) {
	dir, err := os.MkdirTemp(r.scratch, "types-")
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	settings, err := json.Marshal(map[string]any{
		"compilerOptions": map[string]any{
			"noEmit": true, "strict": true, "skipLibCheck": true, "allowImportingTsExtensions": true,
			"module": "nodenext", "target": "esnext", "lib": []string{"esnext"},
			"types": []string{"node"}, "typeRoots": []string{filepath.Join(filepath.Dir(filepath.Dir(compiler)), "@types")},
		},
		"include": []string{"tests/**/*.ts"},
	})
	if err := errors.Join(err, r.prepare(tree, dir, true), os.WriteFile(filepath.Join(dir, "tsconfig.json"), settings, 0o644)); err != nil {
		return nil, err
	}
	limited, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	command := exec.CommandContext(limited, compiler, "--project", "tsconfig.json", "--pretty", "false")
	command.Dir = dir
	command.WaitDelay = time.Second
	output, err := command.CombinedOutput()
	if limited.Err() != nil {
		return nil, limited.Err()
	}
	var exit *exec.ExitError
	if err != nil && (!errors.As(err, &exit) || !placedError.Match(output)) {
		return nil, fmt.Errorf("the TypeScript compiler: %w: %s", err, output)
	}
	found := typeErrors{}
	for _, match := range typeError.FindAllStringSubmatch(string(output), -1) {
		found[complaint(match[1]+" "+match[2])] = true
	}
	return found, nil
}

func (r gradingRun) typeErrorsOf(ctx context.Context, tree string) (typeErrors, error) {
	if found, asked := r.typeErrors[tree]; asked {
		return found, nil
	}
	found, err := r.tests.typeErrors(ctx, r.grader.Compiler, cmp.Or(r.grader.CompilerTime, compilerTime), tree)
	if err == nil {
		r.typeErrors[tree] = found
	}
	return found, err
}

// fits says whether the test that a command runs has no complaint that it did not have in the planted tree.
func (r gradingRun) fits(ctx context.Context, tree, command string) (bool, error) {
	known, err := r.typeErrorsOf(ctx, r.built.planted)
	if err != nil {
		return false, err
	}
	found, err := r.typeErrorsOf(ctx, tree)
	if err != nil {
		return false, err
	}
	for complaint := range found {
		if complaint.about(command) && !known[complaint] {
			return false, nil
		}
	}
	return true, nil
}

// provesInTypeScript is unknown when the proof no longer fits the code, whatever it answered.
func (r gradingRun) provesInTypeScript(ctx context.Context, tree, command string) (reviewrecords.Measured[bool], error) {
	present, err := r.tests.proves(ctx, tree, command)
	if _, known := present.Value(); err != nil || !known {
		return present, err
	}
	fits, err := r.fits(ctx, tree, command)
	switch {
	case ctx.Err() == nil && errors.Is(err, context.DeadlineExceeded):
		return reviewrecords.Unknown[bool]("timed_out"), nil
	case err != nil || !fits:
		return reviewrecords.Unknown[bool]("signature_changed"), err
	}
	return present, nil
}
