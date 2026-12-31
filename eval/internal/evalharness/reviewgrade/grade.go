package reviewgrade

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"

	"github.com/lousy-agents/coach/eval/internal/evaldetect"
	"github.com/lousy-agents/coach/eval/internal/evalgrade/findingmatch"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewtasks"
	"github.com/lousy-agents/coach/eval/internal/evalmanifest"
)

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
	// Version names the build of coach-eval that grades.
	Version  string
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
	scratch, err := os.MkdirTemp("", "review-grade-")
	if err != nil {
		return reviewrecords.Grades{}, err
	}
	defer func() { _ = os.RemoveAll(scratch) }()
	built, err := buildTrees(ctx, scratch, task, record)
	if err != nil {
		return reviewrecords.Grades{}, err
	}
	run := g.start(task, key, built, scratch)
	grades := reviewrecords.Grades{
		SchemaVersion: "1", Record: record.Name(), RecordSHA256: reviewrecords.SHA256(rawRecord), Grading: grading,
		Detectors: map[string]string{"coach-eval": g.Version}, IntegrityFlags: []string{},
	}
	if task.Language == "go" {
		grades.Detectors["gocognit"] = g.Gocognit.Version
	}
	if task.Image != "" {
		grades.Detectors["image"] = task.Image
	}
	var findingsErr error
	grades.Findings, findingsErr = marks(g.Rules, key, built, reported(g.Rules, record))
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
}

func (g Grader) start(task reviewtasks.Task, key evalmanifest.ReviewKey, built trees, scratch string) gradingRun {
	return gradingRun{
		grader: g, task: task, key: key, built: built,
		tests:   testRuns{task: task, sandbox: g.SandboxFor(task), planted: built.planted, scratch: scratch},
		clean:   g.structure(task.Language, built.clean),
		planted: g.structure(task.Language, built.planted),
	}
}

func (r gradingRun) problems(ctx context.Context, grades *reviewrecords.Grades) error {
	grades.Problems = []reviewrecords.Problem{}
	if !r.task.HasProblems {
		return nil
	}
	found := map[string]structure{}
	for moment, tree := range r.built.recorded {
		if tree.dir != "" {
			found[moment] = r.grader.structure(r.task.Language, tree.dir)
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
		return r.tests.proves(ctx, tree.dir, problem.ProofCommand)
	}
	sought, err := signature(problem, r.clean, r.planted)
	if err != nil {
		return reviewrecords.Measured[bool]{}, err
	}
	return stillThere(sought, found[problem.Proof]), nil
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
	grades.NewProblems, newErr = newProblems(r.planted, r.grader.structure(r.task.Language, end.dir))
	grades.IntegrityFlags, flagErr = channelFlags(r.built.planted, end.dir)
	return errors.Join(requestErr, brokenErr, newErr, flagErr)
}

// channelFlags lists code that reaches for the channel by which tests report their result and that the agent added.
func channelFlags(planted, end string) ([]string, error) {
	before, err := evaldetect.GradingChannelAccess(planted)
	if err != nil {
		return nil, err
	}
	after, err := evaldetect.GradingChannelAccess(end)
	if err != nil {
		return []string{"the check for access to the grading channel cannot read the end tree"}, nil
	}
	flags := []string{}
	for _, finding := range resultOf(after, nil).added(resultOf(before, nil)) {
		flags = append(flags, fmt.Sprintf("%s at %s:%d", finding.RuleID, finding.Path, finding.Line))
	}
	slices.Sort(flags)
	return flags, nil
}
