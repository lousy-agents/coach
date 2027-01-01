package reviewgrade

import (
	"context"
	"os"
	"path/filepath"
	"slices"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
)

// onlyTestsMisfit exits 0 when the code of a Go tree builds and one of its tests does not. It runs no test.
const onlyTestsMisfit = "go build ./... && ! go test -vet=off -exec true ./..."

// nothingBroken says whether the task's earlier tests pass. In Go one of them can stop compiling because the agent
// changed a signature and every caller. That is no proof of a break, and the tests beside it were not run.
func (r testRuns) nothingBroken(ctx context.Context, tree string) (reviewrecords.Measured[bool], error) {
	passed, output, answer, err := r.passes(ctx, tree, r.task.VisibleTest, false)
	if _, known := answer.Value(); err != nil || !known || passed || r.task.Language != "go" || goTestEnded(output, "fail") {
		return answer, err
	}
	outcome, stopped, err := r.run(ctx, tree, onlyTestsMisfit, false)
	switch {
	case err != nil || stopped != "":
		return reviewrecords.Unknown[bool](stopped), err
	case outcome.ExitCode == 0:
		return reviewrecords.Unknown[bool]("signature_changed"), nil
	}
	return answer, nil
}

// needlesslySuperseded names the tests that the key leaves out although the solved tree passes them, or that the task
// does not have.
func (r testRuns) needlesslySuperseded(ctx context.Context, solved string) ([]string, error) {
	complaints := []string{}
	for _, path := range r.superseded {
		if _, err := os.Stat(filepath.Join(r.planted, filepath.FromSlash(path))); err != nil || !isTest(path) {
			complaints = append(complaints, "superseded_tests: the task has no test "+path)
			continue
		}
		with := r
		with.superseded = slices.DeleteFunc(slices.Clone(r.superseded), func(other string) bool { return other == path })
		passed, _, _, err := with.passes(ctx, solved, r.task.VisibleTest, false)
		if err != nil {
			return nil, err
		}
		if passed {
			complaints = append(complaints, "superseded_tests: the solved tree passes "+path)
		}
	}
	return complaints, nil
}
