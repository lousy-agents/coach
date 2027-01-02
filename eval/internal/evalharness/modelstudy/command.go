package modelstudy

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"slices"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewquality"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewtasks"
)

// Exit codes of the commands of this package.
const (
	CommandOK     = 0
	CommandFailed = 1
	CommandInput  = 2
)

func isOutcome(err error) bool {
	return errors.Is(err, reviewquality.ErrUnreadable) || errors.Is(err, reviewtasks.ErrDiffDoesNotApply)
}

// MeasureCommand is `coach-eval model-measure`: it puts what was measured of each graded session into one file.
func MeasureCommand(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("coach-eval model-measure", flag.ContinueOnError)
	flags.SetOutput(stderr)
	planFile := flags.String("plan", "", "the study's protocol")
	tasksDir := flags.String("tasks", "eval/fixtures/review", "the directory with one directory of tasks per language")
	records := flags.String("records", "", "the directory of the raw records and their grades")
	held := flags.String("held", "", "the directory of the records that were held back, on the computer that has it")
	tools := flags.String("quality-tools", "eval/model-study/quality", "the directory with measure.mjs, after npm ci in it")
	out := flags.String("out", "", "the file for the sessions")
	cell := flags.String("cell", "", "the cell of every record, for records of a study without cells")
	beforeOnly := flags.Bool("before-hook-only", false, "measure only the code from before the hook first ran")
	if flags.Parse(args) != nil {
		return CommandInput
	}
	plan, err := ReadPlan(*planFile)
	var tasks []reviewtasks.Task
	if err == nil {
		tasks, err = reviewtasks.LoadAll(*tasksDir)
	}
	var files sessionFiles
	if err == nil {
		files, err = listSessions(*records, *held)
	}
	m := measurer{plan: plan, tools: reviewquality.TypeScriptTools{Dir: *tools}, beforeHookOnly: *beforeOnly, cell: *cell}
	var blocks []string
	if err == nil {
		blocks, err = m.blocksToMeasure(files, tasks)
	}
	if err != nil {
		fmt.Fprintf(stderr, "coach-eval model-measure: %v\n", err)
		return CommandInput
	}
	measured, err := m.measure(context.Background(), files, blocks, tasks)
	if err != nil {
		fmt.Fprintf(stderr, "coach-eval model-measure: %v\n", err)
		return CommandFailed
	}
	return save(*out, measured, fmt.Sprintf("%d sessions, and %d left out", len(measured.Sessions), len(measured.LeftOut)), stdout, stderr)
}

func (m measurer) measure(ctx context.Context, files sessionFiles, blocks []string, tasks []reviewtasks.Task) (Measurements, error) {
	made := Measurements{Sessions: []Session{}, LeftOut: []LeftOut{}}
	for _, block := range blocks {
		one, reason, err := files.last(block)
		if err != nil {
			return made, err
		}
		if reason != "" {
			made.LeftOut = append(made.LeftOut, LeftOut{Session: block, Reason: reason})
			continue
		}
		session, err := m.measureOne(ctx, one, tasks)
		if err != nil {
			return made, fmt.Errorf("%s: %w", block, err)
		}
		made.Sessions = append(made.Sessions, session)
	}
	return made, nil
}

func (m measurer) measureOne(ctx context.Context, one graded, tasks []reviewtasks.Task) (Session, error) {
	if m.cell == "" && one.record.Protocol.SHA256 != m.plan.sha256 {
		return Session{}, errors.New("it was made under another plan")
	}
	i := slices.IndexFunc(tasks, func(task reviewtasks.Task) bool { return task.ID == one.record.Task.ID })
	if i < 0 {
		return Session{}, errors.New("its task is not among the tasks")
	}
	task := tasks[i]
	if one.record.Task.Rules == "absent" {
		task = task.WithoutRules()
	}
	return m.session(ctx, task, one.record, one.grades)
}

func save(path string, value any, what string, stdout, stderr io.Writer) int {
	var text bytes.Buffer
	encoder := json.NewEncoder(&text)
	encoder.SetIndent("", "  ")
	encoder.SetEscapeHTML(false)
	err := encoder.Encode(value)
	if err == nil {
		err = os.WriteFile(path, text.Bytes(), 0o644)
	}
	if err != nil {
		fmt.Fprintln(stderr, err)
		return CommandFailed
	}
	fmt.Fprintf(stdout, "%s: %s\n", path, what)
	return CommandOK
}
