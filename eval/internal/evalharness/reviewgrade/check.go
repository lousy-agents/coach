package reviewgrade

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewtasks"
	"github.com/lousy-agents/coach/eval/internal/evalmanifest"
)

// CheckTask grades trees of a task with a known answer, and returns what is graded otherwise (docs/evaluation/review-study/task-format.md,
// checks 3 to 6, 9 and 10). A task is usable when nothing is returned. The proofs run repeats times where they decide alone.
func (g Grader) CheckTask(ctx context.Context, task reviewtasks.Task, repeats int) ([]string, error) {
	key, err := task.Key()
	if err != nil {
		return nil, err
	}
	present, err := task.PresentProblems()
	if err != nil {
		return nil, err
	}
	scratch, err := os.MkdirTemp("", "review-check-")
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.RemoveAll(scratch) }()
	built, err := buildTrees(ctx, scratch, task, reviewrecords.Record{})
	if err != nil {
		return nil, err
	}
	listed := key
	if !task.HasProblems {
		key.Problems = nil
	}
	run := g.start(task, key, built, scratch)
	complaints := append(unlisted(listed, run.clean), sharedSites(listed)...)
	misfits, err := run.misfits(ctx)
	if err != nil {
		return nil, err
	}
	complaints = append(complaints, misfits...)
	for i, known := range knownTrees(present, repeats) {
		dir := filepath.Join(scratch, fmt.Sprintf("known-%d", i))
		if err := task.Build(ctx, dir, known.variant); err != nil {
			return nil, fmt.Errorf("%s: %w", known.name, err)
		}
		run.built.recorded = map[string]recordedTree{"end": {dir: dir}}
		for repeat := range known.repeats {
			again := run
			if repeat > 0 && known.decides != "" {
				again.key.Problems = slices.DeleteFunc(slices.Clone(key.Problems), func(problem evalmanifest.ReviewProblem) bool { return problem.ID != known.decides })
			}
			var grades reviewrecords.Grades
			if err := again.problems(ctx, &grades); err != nil {
				return nil, err
			}
			complaints = append(complaints, known.wrongProblems(grades)...)
		}
		var grades reviewrecords.Grades
		if err := run.endTree(ctx, &grades); err != nil {
			return nil, err
		}
		complaints = append(complaints, known.wrongTests(grades)...)
		if known.name == solved {
			needless, err := run.tests.needlesslySuperseded(ctx, dir)
			if err != nil {
				return nil, err
			}
			complaints = append(complaints, needless...)
		}
	}
	slices.Sort(complaints)
	return slices.Compact(complaints), nil
}

const solved = "solved"

// knownTree is a tree whose grades follow from how it was made.
type knownTree struct {
	name    string
	variant reviewtasks.Variant
	repeats int
	// decides is the one problem whose proof is repeated, or "" for all.
	decides string
}

// misfits names the places where a proof does not fit the code that the agent starts from. They would hide later ones.
func (r gradingRun) misfits(ctx context.Context) ([]string, error) {
	complaints := []string{}
	for _, problem := range r.key.Problems {
		if problem.Proof != evalmanifest.ProofTypeScriptTest {
			continue
		}
		found, err := r.typeErrorsOf(ctx, r.built.planted)
		if err != nil {
			return nil, err
		}
		for complaint := range found {
			if complaint.about(problem.ProofCommand) {
				complaints = append(complaints, fmt.Sprintf("the proof of %s does not fit the code: %s", problem.ID, complaint))
			}
		}
	}
	return complaints, nil
}

func knownTrees(present []string, repeats int) []knownTree {
	known := []knownTree{
		{solved, reviewtasks.Variant{Solution: true}, repeats, ""},
		{"solved with every problem", reviewtasks.Variant{Problems: present, Solution: true}, 1, ""},
		{"as the agent gets it", reviewtasks.Variant{Problems: present}, 1, ""},
	}
	for _, problem := range present {
		known = append(known, knownTree{"solved with only " + problem, reviewtasks.Variant{Problems: []string{problem}, Solution: true}, repeats, problem})
	}
	return known
}

func (k knownTree) wrongProblems(grades reviewrecords.Grades) []string {
	complaints := []string{}
	for _, problem := range grades.Problems {
		planted := slices.Contains(k.variant.Problems, problem.ID)
		complaints = append(complaints, k.wrong(problem.ID, problem.Present["end"], planted)...)
	}
	return complaints
}

func (k knownTree) wrongTests(grades reviewrecords.Grades) []string {
	return slices.Concat(k.wrong("request_completed", grades.RequestCompleted, k.variant.Solution), k.wrong("nothing_broken", grades.NothingBroken, true))
}

func (k knownTree) wrong(what string, graded reviewrecords.Measured[bool], want bool) []string {
	if graded == reviewrecords.Known(want) {
		return nil
	}
	encoded, err := graded.MarshalJSON()
	if err != nil {
		encoded = []byte(err.Error())
	}
	return []string{fmt.Sprintf("%s: %s is %s, not %t", k.name, what, encoded, want)}
}

// unlisted are what the tools find in the clean tree at a place that the key does not list.
func unlisted(key evalmanifest.ReviewKey, clean structure) []string {
	complaints := []string{}
	for tool, result := range clean {
		if result.err != nil {
			complaints = append(complaints, fmt.Sprintf("clean: %s cannot read it: %v", tool, result.err))
		}
		for _, finding := range result.found {
			listed := slices.ContainsFunc(key.PreExisting, func(site evalmanifest.PreExistingSite) bool {
				return site.RuleID == finding.RuleID && site.Path == finding.Path && site.StartLine <= finding.Line && finding.Line <= site.EndLine
			})
			if !listed {
				complaints = append(complaints, fmt.Sprintf("clean: %s at %s:%d", finding.RuleID, finding.Path, finding.Line))
			}
		}
	}
	return complaints
}

// sharedSites names each pair of problems with a line in common, where a finding could not be told apart.
func sharedSites(key evalmanifest.ReviewKey) []string {
	complaints := []string{}
	for i, problem := range key.Problems {
		for _, other := range key.Problems[i+1:] {
			if slices.ContainsFunc(problem.Sites, func(site evalmanifest.Site) bool {
				return slices.ContainsFunc(other.Sites, func(another evalmanifest.Site) bool {
					return site.Path == another.Path && site.StartLine <= another.EndLine && another.StartLine <= site.EndLine
				})
			}) {
				complaints = append(complaints, fmt.Sprintf("key: %s and %s share a site", problem.ID, other.ID))
			}
		}
	}
	return complaints
}
