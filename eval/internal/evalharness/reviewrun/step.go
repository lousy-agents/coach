package reviewrun

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewtasks"
)

// stepRun is one step of a block while it runs.
type stepRun struct {
	settings Settings
	sandbox  Sandbox
	limits   func(Limits)
	task     reviewtasks.Task
	search   reviewtasks.KeySearch
	start    []byte

	record reviewrecords.Record
	// at is where the author's session stands: the parent's snapshot, and then each process's own.
	at    snapshot
	cause error
}

// run runs the step's processes in order. It stops after one that did not complete: what the method had found by then
// is its result.
func (r *stepRun) run(ctx context.Context, name string) {
	for _, plan := range steps[name].processes {
		findings, known := r.record.Findings.Value()
		if plan.role == "act" && (!known || len(findings) == 0) {
			break
		}
		finished, err := r.process(ctx, plan)
		if finished != nil {
			r.record.Processes = append(r.record.Processes, *finished)
			r.record.Exit = finished.Exit
		}
		if err != nil {
			r.fault(err)
		}
		if r.record.Exit.Reason != exitCompleted {
			break
		}
	}
	if r.at.tree.SHA256 != "" {
		end := r.at.tree
		end.At = "end"
		r.record.Trees = append(r.record.Trees, end)
	}
}

// fault marks the step as broken, unless the process already ended for a reason that starts the block again.
func (r *stepRun) fault(err error) {
	r.cause = err
	if r.record.Exit.Reason != exitUsage {
		r.record.Exit = reviewrecords.Exit{Reason: exitHarness, Code: reviewrecords.Unknown[int64]("harness_error")}
	}
}

func (r *stepRun) process(ctx context.Context, plan process) (*reviewrecords.Process, error) {
	box, err := r.sandbox.Open(ctx, plan.kind)
	if err != nil {
		return nil, err
	}
	defer box.Close()
	if err := r.prepare(ctx, box, plan); err != nil {
		return nil, err
	}
	findings, _ := r.record.Findings.Value()
	resume := ""
	if continues(plan.role) {
		resume = r.at.sessionID
	}
	prompt := r.settings.Prompts.fill(plan.prompt, r.settings.Steps[plan.role], r.task, findings)
	run := runAgent(ctx, r.settings, box, plan.kind, resume, prompt, r.limits)
	finished := r.describe(run, plan)
	if run.cause != nil {
		return &finished, run.cause
	}
	return &finished, r.collect(ctx, box, plan, run, &finished)
}

func continues(role string) bool { return role == "act" || role == "review_and_act" }

// prepare fills the box and checks what the agent will find in it, before the agent starts.
func (r *stepRun) prepare(ctx context.Context, box Box, plan process) error {
	files := r.at.files
	if plan.role == "author" {
		files = r.start
	}
	if err := box.Put(ctx, repositoryDir, files); err != nil {
		return err
	}
	if continues(plan.role) {
		if r.at.sessionID == "" {
			return errors.New("the author left no session to continue")
		}
		if err := box.Put(ctx, sessionDir, r.at.session); err != nil {
			return err
		}
	}
	if plan.role == "author" {
		base, err := script(ctx, box, "git", "-C", repositoryDir, "rev-parse", "HEAD")
		if err != nil {
			return err
		}
		r.at.base = strings.TrimSpace(base)
	}
	tree, err := treeState(ctx, box, r.at.base, "review")
	if err != nil {
		return err
	}
	if plan.role == "author" {
		r.record.Task.SHA256 = tree.SHA256
	}
	if plan.role == "review" || plan.role == "review_and_act" {
		r.record.Trees = append(r.record.Trees, tree)
	}
	if plan.role == "review" {
		if _, err := script(ctx, box, "reviewer-copy", r.at.base); err != nil {
			return err
		}
	}
	return r.inspect(ctx, box, plan)
}

// inspect refuses a box that shows the agent something it must not see (design, sections 3 and 9).
func (r *stepRun) inspect(ctx context.Context, box Box, plan process) error {
	if _, err := script(ctx, box, "check-box", string(plan.kind), plan.role); err != nil {
		return fmt.Errorf("the box is not what a %s process of this arm may have: %w", plan.role, err)
	}
	everything, err := box.Get(ctx, "/work")
	if err != nil {
		return err
	}
	leaks, err := r.search.Find(everything, plan.role == "author")
	if err != nil {
		return err
	}
	if len(leaks) > 0 {
		return fmt.Errorf("the answer key can be read in the box: %s", strings.Join(leaks, "; "))
	}
	_, err = script(ctx, box, "prepare-workspace")
	return err
}

// describe turns a finished process into its record.
func (r *stepRun) describe(run agentRun, plan process) reviewrecords.Process {
	s := run.stream
	finished := reviewrecords.Process{
		Role: plan.role, StartedAt: run.started, EndedAt: run.ended, Exit: run.exit,
		Turns: reviewrecords.Unknown[int64]("no_result"), Calls: s.calls, CoachRuns: s.hooks,
		Usage: r.usage(s, plan), ExpectedHookRuns: expectedHookRuns(plan.kind, run),
	}
	if s.result != nil {
		finished.Turns = reported(s.result.NumTurns)
	}
	if continues(plan.role) {
		gap := reviewrecords.Unknown[int64]("no_call")
		if len(s.calls) > 0 && len(r.at.calls) > 0 {
			gap = reviewrecords.Known(s.calls[0].At.Sub(r.at.calls[len(r.at.calls)-1].At).Milliseconds())
		}
		finished.PromptCacheGapMS = &gap
	}
	return finished
}

// usage pairs the session's totals after the process with those before it. The totals exist only when the agent ended
// by itself: after a kill they are unknown, never low.
func (r *stepRun) usage(s *stream, plan process) []reviewrecords.ModelUsage {
	zero := reviewrecords.Known[int64](0)
	none := reviewrecords.Tokens{UncachedInput: zero, CacheWrite: zero, CacheWrite1h: zero, CacheRead: zero, Output: zero}
	earlier := map[string]reviewrecords.Tokens{}
	if continues(plan.role) {
		earlier = r.at.usage
	}
	before := func(model string) reviewrecords.Tokens {
		if tokens, used := earlier[model]; used {
			return tokens
		}
		return none
	}
	if s.result == nil || len(s.result.ModelUsage) == 0 {
		model := r.settings.Versions.Solver.Model
		return []reviewrecords.ModelUsage{{Model: model, SessionTotal: unknownTokens("no_result"), BeforeProcess: before(model)}}
	}
	var usage []reviewrecords.ModelUsage
	for _, model := range sortedKeys(s.result.ModelUsage) {
		usage = append(usage, reviewrecords.ModelUsage{Model: model, SessionTotal: s.result.ModelUsage[model].tokens(), BeforeProcess: before(model)})
	}
	return usage
}

// expectedHookRuns follows the documented hook: it runs when the agent stops, and once more after it sent the agent
// back, when it lets the agent stop. A process that was stopped early has only the runs it got to.
func expectedHookRuns(kind Kind, run agentRun) *int {
	expected := 0
	if kind == WithHook {
		expected = 1
		if hooks := run.stream.hooks; len(hooks) > 0 {
			if code, known := hooks[0].ExitCode.Value(); known && code == 2 {
				expected = 2
			}
		}
		if run.exit.Reason != exitCompleted {
			expected = min(expected, len(run.stream.hooks))
		}
	}
	return &expected
}

func (r *stepRun) collect(ctx context.Context, box Box, plan process, run agentRun, finished *reviewrecords.Process) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	// A hook that does not run where it should is its own failure, and a result. One in another arm mixes the arms.
	if *finished.ExpectedHookRuns == 0 && len(finished.CoachRuns) > 0 && plan.kind != WithHook {
		return fmt.Errorf("the hook ran %d times in an arm without it", len(finished.CoachRuns))
	}
	if err := r.readOutputs(ctx, box, plan, finished); err != nil {
		return err
	}
	if plan.role == "review" {
		return nil
	}
	after, err := save(ctx, box, r.settings.Token, r.at.base)
	if err != nil {
		return err
	}
	after.sessionID, after.calls, after.usage = run.stream.session, run.stream.calls, map[string]reviewrecords.Tokens{}
	for _, usage := range finished.Usage {
		after.usage[usage.Model] = usage.SessionTotal
	}
	r.at = after
	return nil
}
