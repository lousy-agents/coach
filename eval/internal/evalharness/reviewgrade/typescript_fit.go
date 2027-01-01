package reviewgrade

import (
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

const compilerTime = time.Minute

// typeErrors are the compiler's complaints about a task's hidden tests, as "<file>(<line>,<column>) <code>". The words
// are left out, because they name types of the code under test.
type typeErrors map[string]bool

var typeError = regexp.MustCompile(`(?m)^(tests/[^(\n]+\(\d+,\d+\)): error (TS\d+)`)

// typeErrors finds where the hidden tests no longer fit the code of a tree, as after a change of a signature. Node
// runs such a test all the same. Its call then fails inside the function, which can read as a problem or as its repair.
// Go's compiler refuses such a test. Only the pinned compiler reads the tree, and no code of it runs.
func (r testRuns) typeErrors(ctx context.Context, compiler, tree string) (typeErrors, error) {
	dir, err := os.MkdirTemp(r.scratch, "types-")
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	settings, err := json.Marshal(map[string]any{
		"compilerOptions": map[string]any{
			"noEmit": true, "strict": true, "skipLibCheck": true, "allowImportingTsExtensions": true,
			"module": "nodenext", "target": "esnext", "lib": []string{"esnext"},
			"typeRoots": []string{filepath.Join(filepath.Dir(filepath.Dir(compiler)), "@types")},
		},
		"include": []string{"tests/**/*.ts"},
	})
	if err := errors.Join(err, r.prepare(tree, dir, true), os.WriteFile(filepath.Join(dir, "tsconfig.json"), settings, 0o644)); err != nil {
		return nil, err
	}
	limited, cancel := context.WithTimeout(ctx, compilerTime)
	defer cancel()
	command := exec.CommandContext(limited, compiler, "--project", "tsconfig.json", "--pretty", "false")
	command.Dir = dir
	output, err := command.CombinedOutput()
	var exit *exec.ExitError
	if err != nil && (!errors.As(err, &exit) || exit.ExitCode() != 1 && exit.ExitCode() != 2) {
		return nil, fmt.Errorf("the TypeScript compiler: %w: %s", err, output)
	}
	found := typeErrors{}
	for _, match := range typeError.FindAllStringSubmatch(string(output), -1) {
		found[match[1]+" "+match[2]] = true
	}
	return found, nil
}

// fits says whether the test that a command runs has no complaint that it did not have in the planted tree.
func (r gradingRun) fits(ctx context.Context, tree, command string) (bool, error) {
	for _, dir := range []string{r.built.planted, tree} {
		if r.typeErrors[dir] != nil {
			continue
		}
		found, err := r.tests.typeErrors(ctx, r.grader.Compiler, dir)
		if err != nil {
			return false, err
		}
		r.typeErrors[dir] = found
	}
	for complaint := range r.typeErrors[tree] {
		file, _, _ := strings.Cut(complaint, "(")
		if strings.Contains(command, file) && !r.typeErrors[r.built.planted][complaint] {
			return false, nil
		}
	}
	return true, nil
}

// provesInTypeScript is unknown when the proof no longer fits the code, whatever it says.
func (r gradingRun) provesInTypeScript(ctx context.Context, tree, command string) (reviewrecords.Measured[bool], error) {
	fits, err := r.fits(ctx, tree, command)
	if err != nil || !fits {
		return reviewrecords.Unknown[bool]("signature_changed"), err
	}
	return r.tests.proves(ctx, tree, command)
}
