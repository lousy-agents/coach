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
	"path/filepath"
	"regexp"
	"slices"
	"strconv"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewquality"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewtasks"
)

// Exit codes of the commands of this package.
const (
	CommandOK     = 0
	CommandFailed = 1
	CommandInput  = 2
)

// notAnOutcome are the ends of a session that say nothing of the agent. The runner starts such a block again.
var notAnOutcome = []string{"usage_limit", "harness_error", "killed"}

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

// DecideCommand is `coach-eval model-trial-decision`.
func DecideCommand(args []string, stdout, stderr io.Writer) int {
	return judge("model-trial-decision", args, stdout, stderr, func(plan Plan, sessions []Session) (any, error) { return Decide(plan, sessions) })
}

// AnalyseCommand is `coach-eval model-analysis`.
func AnalyseCommand(args []string, stdout, stderr io.Writer) int {
	return judge("model-analysis", args, stdout, stderr, func(plan Plan, sessions []Session) (any, error) { return Analyse(plan, sessions) })
}

func judge(name string, args []string, stdout, stderr io.Writer, by func(Plan, []Session) (any, error)) int {
	flags := flag.NewFlagSet("coach-eval "+name, flag.ContinueOnError)
	flags.SetOutput(stderr)
	planFile := flags.String("plan", "", "the study's protocol")
	out := flags.String("out", "", "the file for the result")
	var sessions []Session
	flags.Func("sessions", "a file of model-measure; give it once for each file", func(path string) error {
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		var more []Session
		err = json.Unmarshal(data, &more)
		sessions = append(sessions, more...)
		return err
	})
	if flags.Parse(args) != nil {
		return CommandInput
	}
	plan, err := ReadPlan(*planFile)
	if err != nil {
		fmt.Fprintf(stderr, "coach-eval %s: %v\n", name, err)
		return CommandInput
	}
	result, err := by(plan, sessions)
	if err != nil {
		fmt.Fprintf(stderr, "coach-eval %s: %v\n", name, err)
		return CommandFailed
	}
	return save(*out, result, name, stdout, stderr)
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

// graded is a record with its highest grading.
type graded struct {
	record reviewrecords.Record
	grades reviewrecords.Grades
}

var gradesFile = regexp.MustCompile(`^(.+)\.grades\.(\d+)\.json$`)

// readGraded gives the last session of each block that says something of the agent. samePlan refuses one that was made
// under another plan.
func readGraded(dir string, plan Plan, samePlan bool) ([]graded, error) {
	paths, err := filepath.Glob(filepath.Join(dir, "*."+sessionStep+".*.grades.*.json"))
	if err != nil {
		return nil, err
	}
	gradings := map[string]int{}
	for _, path := range paths {
		if parts := gradesFile.FindStringSubmatch(filepath.Base(path)); parts != nil {
			number, _ := strconv.Atoi(parts[2])
			gradings[parts[1]] = max(gradings[parts[1]], number)
		}
	}
	last := map[string]graded{}
	for name, number := range gradings {
		one, err := readOne(dir, name, number)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		if samePlan && one.record.Protocol.SHA256 != plan.sha256 {
			return nil, fmt.Errorf("%s was made under another plan", name)
		}
		block := fmt.Sprintf("%s.%d", one.record.BlockID, one.record.Repeat)
		if before, there := last[block]; !slices.Contains(notAnOutcome, ended(one.record)) && (!there || before.record.Attempt < one.record.Attempt) {
			last[block] = one
		}
	}
	if len(last) == 0 {
		return nil, fmt.Errorf("there is no graded session in %q", dir)
	}
	var found []graded
	for _, one := range last {
		found = append(found, one)
	}
	slices.SortFunc(found, func(a, b graded) int { return bytes.Compare([]byte(a.record.Name()), []byte(b.record.Name())) })
	return found, nil
}

func readOne(dir, name string, grading int) (graded, error) {
	raw, err := os.ReadFile(filepath.Join(dir, name+".json"))
	if err != nil {
		return graded{}, err
	}
	marks, err := os.ReadFile(filepath.Join(dir, fmt.Sprintf("%s.grades.%d.json", name, grading)))
	if err != nil {
		return graded{}, err
	}
	var one graded
	if one.record, err = reviewrecords.Decode(raw); err != nil {
		return graded{}, err
	}
	if one.grades, err = reviewrecords.DecodeGrades(marks); err != nil {
		return graded{}, err
	}
	if one.grades.RecordSHA256 != reviewrecords.SHA256(raw) {
		return graded{}, errors.New("the grades are of another record")
	}
	return one, nil
}
