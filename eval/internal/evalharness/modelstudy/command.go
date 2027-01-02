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
	var found []graded
	if err == nil {
		found, err = readGraded(*records, plan, *cell == "")
	}
	if err != nil {
		fmt.Fprintf(stderr, "coach-eval model-measure: %v\n", err)
		return CommandInput
	}
	m := measurer{plan: plan, tools: reviewquality.TypeScriptTools{Dir: *tools}, beforeHookOnly: *beforeOnly, cell: *cell}
	sessions := []Session{}
	for _, one := range found {
		i := slices.IndexFunc(tasks, func(task reviewtasks.Task) bool { return task.ID == one.record.Task.ID })
		if i < 0 {
			fmt.Fprintf(stderr, "%s: its task is not among the tasks\n", one.record.Name())
			return CommandFailed
		}
		task := tasks[i]
		if one.record.Task.Rules == "absent" {
			task = task.WithoutRules()
		}
		session, err := m.session(context.Background(), task, one.record, one.grades)
		if err != nil {
			fmt.Fprintf(stderr, "%s: %v\n", one.record.Name(), err)
			return CommandFailed
		}
		sessions = append(sessions, session)
	}
	return save(*out, sessions, fmt.Sprintf("%d sessions", len(sessions)), stdout, stderr)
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
