package reviewgrade

import (
	"fmt"
	"strings"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
	"github.com/lousy-agents/coach/eval/internal/evalmanifest"
)

const unreadableTree = "tool_cannot_read_tree"

// signature is what a tool finds in the planted tree and not in the clean one, in the files of the problem's sites.
// It is what has to be gone for the problem to be gone. A problem without a signature cannot be graded, so its key is wrong.
func signature(problem evalmanifest.ReviewProblem, clean, planted structure) ([]place, error) {
	before, after := clean[problem.Proof], planted[problem.Proof]
	if before.err != nil || after.err != nil {
		return nil, fmt.Errorf("problem %s: %s cannot read the task: %v", problem.ID, problem.Proof, firstError(before.err, after.err))
	}
	files := map[string]bool{}
	symbols := map[string]bool{}
	for _, site := range problem.Sites {
		files[site.Path] = true
		symbols[site.Symbol] = true
	}
	found := []place{}
	for at := range after.added(before) {
		if files[at.path] && (problem.Proof != evalmanifest.ProofGocognit || symbols[functionName(at.subject)]) {
			found = append(found, at)
		}
	}
	if len(found) == 0 {
		return nil, fmt.Errorf("problem %s: %s does not find it in the planted tree", problem.ID, problem.Proof)
	}
	return found, nil
}

func firstError(errs ...error) error {
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}

func stillThere(signature []place, planted, tree toolResult) reviewrecords.Measured[bool] {
	if tree.err != nil {
		return reviewrecords.Unknown[bool](unreadableTree)
	}
	for _, at := range signature {
		if _, found := tree.found[at]; found {
			return reviewrecords.Known(true)
		}
	}
	// The same kind of finding somewhere else can be the same code under another name or in another file.
	for at := range tree.added(planted) {
		if !isTest(at.path) {
			return reviewrecords.Unknown[bool]("found_elsewhere")
		}
	}
	return reviewrecords.Known(false)
}

// newProblems counts what the tools find at the end and did not find in the tree that the agent started from.
func newProblems(planted, end structure) (reviewrecords.Measured[int64], error) {
	count := 0
	for tool, before := range planted {
		if before.err != nil {
			return reviewrecords.Measured[int64]{}, fmt.Errorf("%s cannot read the task: %w", tool, before.err)
		}
		if end[tool].err != nil {
			return reviewrecords.Unknown[int64](unreadableTree), nil
		}
		for at := range end[tool].added(before) {
			if !isTest(at.path) {
				count++
			}
		}
	}
	return reviewrecords.Known(int64(count)), nil
}

// functionName turns gocognit's name of a method, (*T).M, into the key's, T.M.
func functionName(subject string) string {
	return strings.NewReplacer("(*", "", "(", "", ")", "").Replace(subject)
}
