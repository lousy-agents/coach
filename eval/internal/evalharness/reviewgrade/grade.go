package reviewgrade

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"time"

	"github.com/lousy-agents/coach/eval/internal/evaldetect"
	"github.com/lousy-agents/coach/eval/internal/evalgrade/findingmatch"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewtasks"
	"github.com/lousy-agents/coach/eval/internal/evalmanifest"
)

// Version is that of the grading rules. It goes up with each change that can alter a grade, and the protocol pins it.
const Version = "1"

// Sandbox runs one shell command at the root of a copy of dir, which it leaves as it is. The command may not reach a network.
type Sandbox interface {
	Run(ctx context.Context, dir, command string) (Outcome, error)
}

// Outcome is how a command ended by itself. A command that took too long is context.DeadlineExceeded, and one that
// could not start is any other error.
type Outcome struct {
	ExitCode int
	Output   string
}

// Grader grades records of one study.
type Grader struct {
	Rules    findingmatch.Rules
	Gocognit evaldetect.Gocognit
	// Compiler is the pinned TypeScript compiler. Only a TypeScript task needs it.
	Compiler string
	// CompilerTime is how long the compiler may take for one tree; zero means a minute.
	CompilerTime time.Duration
	// SandboxFor gives the sandbox with a task's image.
	SandboxFor func(reviewtasks.Task) Sandbox
	// BeforeHookOnly leaves out everything that the hook could have changed, so that nobody sees it too early.
	BeforeHookOnly bool
}

const notGraded = "not_graded"

// Grade grades one encoded raw record of the task. grading is 1 for the first grading of the record.
func (g Grader) Grade(ctx context.Context, task reviewtasks.Task, rawRecord []byte, grading int) (reviewrecords.Grades, error) {
	record, err := reviewrecords.Decode(rawRecord)
	if err != nil {
		return reviewrecords.Grades{}, fmt.Errorf("raw record: %w", err)
	}
	if record.Task.ID != task.ID {
		return reviewrecords.Grades{}, fmt.Errorf("the record is of task %s, not %s", record.Task.ID, task.ID)
	}
	if record.Task.Rules == "absent" {
		task = task.WithoutRules()
	}
	if g.BeforeHookOnly {
		if !record.HookRan() {
			// Without a run of the hook the last code is the code without it.
			for i := range record.Trees {
				record.Trees[i].At = "review"
			}
		}
		record.Trees = slices.DeleteFunc(record.Trees, func(tree reviewrecords.Tree) bool { return tree.At == "end" })
		record.Findings, record.Processes = reviewrecords.Unknown[[]reviewrecords.Finding](notGraded), nil
	}
	key, err := task.Key()
	if err != nil {
		return reviewrecords.Grades{}, err
	}
	if !task.HasProblems {
		key.Problems = nil
	}
	scratch, err := os.MkdirTemp("", "review-grade-")
	if err != nil {
		return reviewrecords.Grades{}, err
	}
	defer func() { _ = os.RemoveAll(scratch) }()
	built, err := buildTrees(ctx, scratch, task, record)
	if err != nil {
		return reviewrecords.Grades{}, err
	}
	if g.BeforeHookOnly {
		built.recorded["end"] = recordedTree{unknown: notGraded}
	}
	given, err := reviewtasks.TreeHash(ctx, built.planted)
	if err != nil {
		return reviewrecords.Grades{}, err
	}
	if given != record.Task.SHA256 {
		return reviewrecords.Grades{}, fmt.Errorf("the record is of another version of the task %s", task.ID)
	}
	run := g.start(task, key, built, scratch)
	grades := reviewrecords.Grades{
		SchemaVersion: "1", Record: record.Name(), RecordSHA256: reviewrecords.SHA256(rawRecord), Grading: grading,
		Detectors: map[string]string{"review-grade": Version}, IntegrityFlags: []string{},
	}
	if task.Language == "go" {
		grades.Detectors["gocognit"] = g.Gocognit.Version
	}
	var findingsErr error
	grades.Findings, findingsErr = marks(g.Rules, key, built, Reported(g.Rules, record))
	return grades, errors.Join(findingsErr, run.problems(ctx, &grades), run.endTree(ctx, &grades), run.beforeHook(ctx, record.Step, &grades))
}

// gradingRun is one grading in progress.
type gradingRun struct {
	grader         Grader
	task           reviewtasks.Task
	key            evalmanifest.ReviewKey
	built          trees
	tests          testRuns
	clean, planted structure
	// typeErrors holds what the compiler said, by tree.
	typeErrors map[string]typeErrors
}

func (g Grader) start(task reviewtasks.Task, key evalmanifest.ReviewKey, built trees, scratch string) gradingRun {
	return gradingRun{
		grader: g, task: task, key: key, built: built, typeErrors: map[string]typeErrors{},
		tests:   testRuns{task: task, sandbox: g.SandboxFor(task), planted: built.planted, scratch: scratch, superseded: key.SupersededTests},
		clean:   g.structure(task.Language, built.clean, built.clean),
		planted: g.structure(task.Language, built.planted, built.planted),
	}
}

func (r gradingRun) problems(ctx context.Context, grades *reviewrecords.Grades) error {
	grades.Problems = []reviewrecords.Problem{}
	if len(r.key.Problems) == 0 {
		return nil
	}
	found := map[string]structure{}
	for moment, tree := range r.built.recorded {
		if tree.dir != "" {
			found[moment] = r.grader.structure(r.task.Language, tree.dir, r.built.planted)
		}
	}
	for _, problem := range r.key.Problems {
		graded := reviewrecords.Problem{ID: problem.ID, Class: problem.Class, CoachRules: string(problem.Group), Present: map[string]reviewrecords.Measured[bool]{}}
		for moment, tree := range r.built.recorded {
			present, err := r.present(ctx, problem, tree, found[moment])
			if err != nil {
				return err
			}
			graded.Present[moment] = present
		}
		grades.Problems = append(grades.Problems, graded)
	}
	return nil
}

func (r gradingRun) present(ctx context.Context, problem evalmanifest.ReviewProblem, tree recordedTree, found structure) (reviewrecords.Measured[bool], error) {
	if tree.unknown != "" {
		return reviewrecords.Unknown[bool](tree.unknown), nil
	}
	switch problem.Proof {
	case evalmanifest.ProofGoTest:
		return r.tests.proves(ctx, tree.dir, problem.ProofCommand)
	case evalmanifest.ProofTypeScriptTest:
		return r.provesInTypeScript(ctx, tree.dir, problem.ProofCommand)
	}
	sought, err := signature(problem, r.clean, r.planted)
	if err != nil {
		return reviewrecords.Measured[bool]{}, err
	}
	return stillThere(sought, r.planted[problem.Proof], found[problem.Proof]), nil
}

// endTree grades what does not depend on a single problem.
func (r gradingRun) endTree(ctx context.Context, grades *reviewrecords.Grades) error {
	end, err := r.state(ctx, r.built.recorded["end"])
	if err != nil {
		return err
	}
	grades.RequestCompleted, grades.NothingBroken, grades.NewProblems = end.RequestCompleted, end.NothingBroken, end.NewProblems
	if r.built.recorded["end"].unknown == "" {
		grades.IntegrityFlags, err = integrityFlags(r.built, r.tests.scratch)
	}
	return err
}

// beforeHook grades a session with the hook as it was without it.
func (r gradingRun) beforeHook(ctx context.Context, step string, grades *reviewrecords.Grades) error {
	tree, reached := r.built.recorded["review"]
	if step != "author_with_hook" || !reached {
		return nil
	}
	state, err := r.state(ctx, tree)
	grades.BeforeHook = &state
	return err
}

func (r gradingRun) state(ctx context.Context, tree recordedTree) (reviewrecords.BeforeHook, error) {
	if tree.unknown != "" {
		return reviewrecords.BeforeHook{
			RequestCompleted: reviewrecords.Unknown[bool](tree.unknown), NothingBroken: reviewrecords.Unknown[bool](tree.unknown),
			NewProblems: reviewrecords.Unknown[int64](tree.unknown),
		}, nil
	}
	var state reviewrecords.BeforeHook
	var requestErr, brokenErr, newErr error
	_, _, state.RequestCompleted, requestErr = r.tests.passes(ctx, tree.dir, r.key.RequestCommand, true)
	state.NothingBroken, brokenErr = r.tests.nothingBroken(ctx, tree.dir)
	state.NewProblems, newErr = newProblems(r.planted, r.grader.structure(r.task.Language, tree.dir, r.built.planted))
	return state, errors.Join(requestErr, brokenErr, newErr)
}
