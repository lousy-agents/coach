package reviewhost

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrun"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewsandbox"
)

const (
	rehearsalToken = "stand-in-token-for-the-rehearsal"
	rehearsalCap   = 5 * time.Minute
)

// rehearse runs every pilot task through every arm on the real images, with the scripted stand-in for the model, and
// looks at the records as the privacy scan and the analysis will. It says nothing about what Coach reported.
func (s *study) rehearse(ctx context.Context, draft Protocol, known []string) (string, error) {
	dir, err := os.MkdirTemp("", "review-rehearsal-")
	if err != nil {
		return "", err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	store := reviewrecords.Store{
		Dir: filepath.Join(dir, "records"), HeldDir: filepath.Join(dir, "held"),
		Known: append([]string{rehearsalToken}, known...), TermsFile: s.home.TermsFile(),
	}
	started, count := time.Now(), 0
	permission := Permission{Model: "claude-opus-5-6", Effort: "high"}
	settings := reviewrun.Settings{
		RunID: "rehearsal", Phase: phasePilot, Protocol: reviewrecords.Protocol{ID: draft.ProtocolID, SHA256: draft.SHA256},
		Versions: versions(draft, permission, s.images, s.prompts), Arms: draft.Arms, Seed: draft.Seeds.Order,
		Marker: draft.Publication.MarkerString, Prompts: s.prompts, Token: reviewrun.NewSecret(rehearsalToken), Now: time.Now,
		Steps: draft.Budget.Steps, Caps: reviewrun.Caps{Tokens: 5_000_000, Turns: draft.Budget.TurnsPerRun, Timeout: rehearsalCap},
	}
	sandbox, err := reviewsandbox.Start(ctx, s.recipe.Docker, s.images, &reviewsandbox.StandIn{PlanUsed: "0.10"})
	if err != nil {
		return "", err
	}
	defer func() { _ = sandbox.Close() }()
	units := draft.rehearsed(pilotTasks(s.recipe.Tasks))
	problems := make([]error, len(units))
	counts := make([]int, len(units))
	var each sync.WaitGroup
	side := make(chan struct{}, max(1, draft.ParallelRuns))
	for i, unit := range units {
		each.Go(func() {
			side <- struct{}{}
			defer func() { <-side }()
			counts[i], problems[i] = rehearseBlock(ctx, settings.As(unit.cell.Model, unit.cell.Effort), sandbox, store, unit.block(1))
		})
	}
	each.Wait()
	for _, kept := range counts {
		count += kept
	}
	if err := errors.Join(problems...); err != nil {
		return "", err
	}
	if draft.hasCells() {
		return fmt.Sprintf("%d blocks, every task in every cell, in %s, %d valid records, none with private data, no model used",
			len(units), time.Since(started).Round(time.Second), count), nil
	}
	if _, err := reviewrun.Label(ctx, settings, sandbox, "A question of the rehearsal.", func(reviewrun.Limits) {}); err != nil {
		return "", fmt.Errorf("the labelling agent: %w", err)
	}
	return fmt.Sprintf("%d tasks through every arm and one labelling call in %s, %d valid records, none with private data, no model used",
		len(units), time.Since(started).Round(time.Second), count), nil
}

func rehearseBlock(ctx context.Context, settings reviewrun.Settings, sandbox reviewrun.Sandbox, store reviewrecords.Store, block reviewrun.Block) (int, error) {
	order, err := reviewrun.StepOrder(settings.Arms, settings.Seed, block.ID())
	if err != nil {
		return 0, err
	}
	tree, err := reviewrun.StartTree(ctx, block.Task)
	if err != nil {
		return 0, err
	}
	var steps []string
	err = reviewrun.Run(ctx, settings, sandbox, block, func(reviewrun.Limits) {}, func(record Record) error {
		steps = append(steps, record.Step)
		if record.Task.SHA256 != tree {
			return errors.New("the task in the container is not the one that the protocol names")
		}
		if err := rehearsed(record); err != nil {
			return err
		}
		receipt, err := store.Write(record)
		if err == nil && len(receipt.HeldBack) > 0 {
			err = fmt.Errorf("the privacy scan would hold this record back: %s at %s", receipt.HeldBack[0].Kind, receipt.HeldBack[0].Path)
		}
		return err
	})
	if err == nil && !slices.Equal(steps, order) {
		err = errors.New("a step left no record")
	}
	if err != nil {
		return 0, fmt.Errorf("%s: %w", block.ID(), err)
	}
	return len(steps), nil
}

// rehearsed checks what only the real programs can get wrong: the agent's end, its counted tokens, and Coach's runs.
func rehearsed(record Record) error {
	if record.Exit.Reason != "completed" {
		return fmt.Errorf("it ended with %s", record.Exit.Reason)
	}
	for _, process := range record.Processes {
		if len(process.Usage) == 0 {
			return errors.New("the agent did not report its tokens")
		}
		for _, usage := range process.Usage {
			if _, known := sum(usage.SessionTotal); !known {
				return errors.New("the agent's tokens are not all known")
			}
		}
		if err := rehearsedCoach(process); err != nil {
			return err
		}
	}
	return nil
}

func rehearsedCoach(process reviewrecords.Process) error {
	hooks, tools := 0, 0
	for _, run := range process.CoachRuns {
		code, known := run.ExitCode.Value()
		if run.Trigger == "hook" {
			// The hook ends with 2 when it hands its findings to the agent.
			if hooks++; !known || code != 0 && code != 2 {
				return errors.New("Coach's hook did not complete")
			}
			continue
		}
		if tools++; !known || code != 0 {
			return errors.New("a scan by Coach did not complete")
		}
	}
	switch {
	case process.ExpectedHookRuns == nil || hooks != *process.ExpectedHookRuns:
		return fmt.Errorf("Coach's hook ran %d times, which is not as often as it should have", hooks)
	case process.Role == "review_and_act" && tools == 0:
		return errors.New("the author with Coach as a tool left no scan")
	}
	return nil
}
