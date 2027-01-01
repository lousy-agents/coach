package reviewgrade

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
)

// buildEarlierTests exits 1 when the code of a Go tree builds and one of its tests does not, and with something else
// when the code itself does not build. It runs no test.
const buildEarlierTests = "go build -o /dev/null ./... || exit 3; go test -vet=off -exec true ./..."

// nothingBroken says whether the task's earlier tests pass. In Go one of them can stop compiling because the agent
// changed a signature and every caller. That is no proof of a break, and the tests beside it were not run.
func (r testRuns) nothingBroken(ctx context.Context, tree string) (reviewrecords.Measured[bool], error) {
	passed, output, answer, err := r.passes(ctx, tree, r.task.VisibleTest, false)
	if _, known := answer.Value(); err != nil || !known || passed || r.task.Language != "go" {
		return answer, err
	}
	built, stopped, err := r.run(ctx, tree, buildEarlierTests, false)
	if err != nil || stopped != "" {
		return reviewrecords.Unknown[bool](stopped), err
	}
	misfits := failedPackages(built.Output)
	if built.ExitCode != 1 || len(misfits) == 0 {
		return answer, nil
	}
	for _, failed := range failedPackages(output) {
		if !slices.Contains(misfits, failed) {
			return answer, nil
		}
	}
	return reviewrecords.Unknown[bool]("signature_changed"), nil
}

// failedPackages are the packages that `go test -json` reports as failed.
func failedPackages(output string) []string {
	failed := []string{}
	for line := range strings.Lines(output) {
		var event struct{ Action, Package, Test string }
		if json.Unmarshal([]byte(line), &event) == nil && event.Action == "fail" && event.Test == "" && event.Package != "" {
			failed = append(failed, event.Package)
		}
	}
	return failed
}

// needlesslySuperseded names the tests that the key leaves out and that the solved tree does not clearly fail.
func (r testRuns) needlesslySuperseded(ctx context.Context, solved string) ([]string, error) {
	complaints := []string{}
	for _, path := range r.superseded {
		if _, err := os.Stat(filepath.Join(r.planted, filepath.FromSlash(path))); err != nil || !isTest(path) {
			complaints = append(complaints, "superseded_tests: the task has no test "+path)
			continue
		}
		with := r
		with.superseded = slices.DeleteFunc(slices.Clone(r.superseded), func(other string) bool { return other == path })
		passed, _, answer, err := with.passes(ctx, solved, r.task.VisibleTest, false)
		if err != nil {
			return nil, err
		}
		if passed {
			complaints = append(complaints, "superseded_tests: the solved tree passes "+path)
		}
		if _, known := answer.Value(); !known {
			reason, err := answer.MarshalJSON()
			if err != nil {
				return nil, err
			}
			complaints = append(complaints, fmt.Sprintf("superseded_tests: no answer about %s: %s", path, reason))
		}
	}
	return complaints, nil
}
