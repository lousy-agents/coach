package reviewgrade

import (
	"context"
	"errors"
	"fmt"
	"os"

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
	// SandboxFor gives the sandbox with a task's image.
	SandboxFor func(reviewtasks.Task) Sandbox
}

// Grade grades one encoded raw record of the task. grading is 1 for the first grading of the record.
func (g Grader) Grade(ctx context.Context, task reviewtasks.Task, rawRecord []byte, grading int) (reviewrecords.Grades, error) {
	record, err := reviewrecords.Decode(rawRecord)
	if err != nil {
		return reviewrecords.Grades{}, fmt.Errorf("raw record: %w", err)
	}
	if record.Task.ID != task.ID {
		return reviewrecords.Grades{}, fmt.Errorf("the record is of task %s, not %s", record.Task.ID, task.ID)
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
	return grades, errors.Join(findingsErr, run.problems(ctx, &grades), run.endTree(ctx, &grades))
}

// gradingRun is one grading in progress.
type gradingRun struct {
	grader         Grader
	task           reviewtasks.Task
	key            evalmanifest.ReviewKey
	built          trees
	tests          testRuns
	clean, planted structure
	// works holds the answers of requestWorks by tree.
	works map[string]bool
}

func (g Grader) start(task reviewtasks.Task, key evalmanifest.ReviewKey, built trees, scratch string) gradingRun {
	return gradingRun{
		grader: g, task: task, key: key, built: built, works: map[string]bool{},
		tests:   testRuns{task: task, sandbox: g.SandboxFor(task), planted: built.planted, scratch: scratch},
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
	if problem.Proof == evalmanifest.ProofGoTest || problem.Proof == evalmanifest.ProofTypeScriptTest {
		present, err := r.tests.proves(ctx, tree.dir, problem.ProofCommand)
		if there, known := present.Value(); err != nil || !known || there || problem.Proof == evalmanifest.ProofGoTest {
			return present, err
		}
		// A function that fails on every call looks like one that refuses bad input. Go's compiler finds the usual cause, a
		// changed signature. Node finds it only by a call that should work, which the request's test makes.
		works, err := r.requestWorks(ctx, tree.dir)
		if err != nil || works {
			return present, err
		}
		return reviewrecords.Unknown[bool]("request_fails"), nil
	}
	sought, err := signature(problem, r.clean, r.planted)
	if err != nil {
		return reviewrecords.Measured[bool]{}, err
	}
	return stillThere(sought, r.planted[problem.Proof], found[problem.Proof]), nil
}

func (r gradingRun) requestWorks(ctx context.Context, tree string) (bool, error) {
	works, asked := r.works[tree]
	if asked {
		return works, nil
	}
	works, _, _, err := r.tests.passes(ctx, tree, r.key.RequestCommand, true)
	r.works[tree] = works
	return works, err
}

// endTree grades what does not depend on a single problem.
func (r gradingRun) endTree(ctx context.Context, grades *reviewrecords.Grades) error {
	end := r.built.recorded["end"]
	if end.unknown != "" {
		grades.RequestCompleted = reviewrecords.Unknown[bool](end.unknown)
		grades.NothingBroken = reviewrecords.Unknown[bool](end.unknown)
		grades.NewProblems = reviewrecords.Unknown[int64](end.unknown)
		return nil
	}
	var requestErr, brokenErr, newErr, flagErr error
	_, _, grades.RequestCompleted, requestErr = r.tests.passes(ctx, end.dir, r.key.RequestCommand, true)
	_, _, grades.NothingBroken, brokenErr = r.tests.passes(ctx, end.dir, r.task.VisibleTest, false)
	grades.NewProblems, newErr = newProblems(r.planted, r.grader.structure(r.task.Language, end.dir, r.built.planted))
	grades.IntegrityFlags, flagErr = integrityFlags(r.built, r.tests.scratch)
	return errors.Join(requestErr, brokenErr, newErr, flagErr)
}
