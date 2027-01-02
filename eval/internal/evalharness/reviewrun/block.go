package reviewrun

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewtasks"
)

// Block is one task run once through every arm. In a study of cells it also has the cell, a model with its effort and
// with or without the project's rules, and the repeat.
type Block struct {
	Task    reviewtasks.Task
	Attempt int
	Cell    string
	// Repeat counts from 1, and zero means the only run.
	Repeat int
}

// ID names the block in its records, where the repeat has a field of its own.
func (b Block) ID() string {
	if b.Cell == "" {
		return b.Task.ID
	}
	return b.Task.ID + "_" + b.Cell
}

// Broken means that a fault outside the methods stopped a block. The block starts again whole.
type Broken struct {
	Step   string
	Reason string
	Cause  error
}

func (b *Broken) Error() string {
	return fmt.Sprintf("step %s stopped with %s: %v", b.Step, b.Reason, b.Cause)
}
func (b *Broken) Unwrap() error { return b.Cause }

// Run runs a block and hands each step's record to keep as soon as the step ends, a broken step's too. It returns a
// *Broken error when the block has to start again.
func Run(ctx context.Context, settings Settings, sandbox Sandbox, block Block, limits func(Limits), keep func(reviewrecords.Record) error) error {
	if err := settings.check(block.Task.NoRules); err != nil {
		return err
	}
	settings = settings.inUTC()
	order, err := StepOrder(settings.Arms, settings.Seed, block.ID())
	if err != nil {
		return err
	}
	start, search, err := built(ctx, block.Task, settings.Marker)
	if err != nil {
		return err
	}
	done := map[string]snapshot{}
	taskSHA := ""
	for _, name := range order {
		run := &stepRun{
			settings: settings, sandbox: sandbox, limits: limits, task: block.Task, search: search, start: start,
			record: newRecord(settings, block, name, taskSHA), at: done[steps[name].parent],
		}
		run.run(ctx, name)
		run.record.EndedAt = settings.Now()
		taskSHA = run.record.Task.SHA256
		if taskSHA == "" {
			return &Broken{Step: name, Reason: exitHarness, Cause: run.cause}
		}
		if err := keep(run.record); err != nil {
			return fmt.Errorf("step %s: %w", name, err)
		}
		if run.cause != nil {
			return &Broken{Step: name, Reason: run.record.Exit.Reason, Cause: run.cause}
		}
		done[name] = run.at
	}
	return nil
}

// IsBroken says whether a block that returned err starts again.
func IsBroken(err error) (*Broken, bool) {
	var broken *Broken
	return broken, errors.As(err, &broken)
}

// IsOutage says whether Anthropic, the network or the plan's limit broke a run, and not something in its block.
func IsOutage(err error) bool {
	broken, is := IsBroken(err)
	return is && broken.Reason == exitUsage || errors.Is(err, ErrLogin) || errors.Is(err, ErrAPI)
}

func newRecord(settings Settings, block Block, name, taskSHA string) reviewrecords.Record {
	record := reviewrecords.Record{
		SchemaVersion: "1", RunID: settings.RunID, Phase: settings.Phase, Protocol: settings.Protocol, BlockID: block.ID(),
		Step: name, Repeat: max(1, block.Repeat), Attempt: block.Attempt, Versions: settings.Versions, StartedAt: settings.Now(),
		Task: reviewrecords.Task{
			ID: block.Task.ID, Language: block.Task.Language, Origin: block.Task.Source, Source: sourceOf(block.Task), SHA256: taskSHA,
		},
		Exit:      reviewrecords.Exit{Reason: exitCompleted, Code: reviewrecords.Known[int64](0)},
		Processes: []reviewrecords.Process{}, Trees: []reviewrecords.Tree{},
		Findings: reviewrecords.Unknown[[]reviewrecords.Finding]("no_review_in_this_step"),
	}
	if block.Task.NoRules {
		record.Task.Rules = "absent"
	}
	if strings.HasSuffix(name, "blind") {
		reviewer := "study_prompt"
		record.Reviewer = &reviewer
	}
	return record
}

// sourceOf is never empty, because the schema refuses a record without a source.
func sourceOf(task reviewtasks.Task) string {
	if task.Upstream != nil {
		return task.Upstream.Repository
	}
	return cmp.Or(strings.Trim(fmt.Sprint(task.InspiredBy), "[]"), "none stated")
}
