package reviewgrade

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/user"
	"path/filepath"
	"regexp"
	"runtime/debug"
	"slices"
	"strings"
	"sync"

	"github.com/lousy-agents/coach/eval/internal/evaldetect"
	"github.com/lousy-agents/coach/eval/internal/evalgrade/findingmatch"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewtasks"
)

// Exit codes of `coach-eval review-check` and `coach-eval review-grade`.
const (
	CommandOK     = 0
	CommandFailed = 1
	CommandInput  = 2
)

// setup is what both commands need: the tasks and a grader for them.
type setup struct {
	tasks  []reviewtasks.Task
	grader Grader
	atOnce int
}

// CheckCommand is `coach-eval review-check`: it grades known trees of every task and prints "ok <task>", or
// "FAIL <task> <complaint>" on stderr.
func CheckCommand(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("coach-eval review-check", flag.ContinueOnError)
	repeats := flags.Int("repeats", 20, "how often a proof that decides alone runs")
	only := flags.String("only", "", "the one task to check")
	made, err := parse(flags, args, stderr)
	if err == nil && *only != "" {
		made.tasks = slices.DeleteFunc(made.tasks, func(task reviewtasks.Task) bool { return task.ID != *only })
		if len(made.tasks) == 0 {
			err = fmt.Errorf("there is no task %s", *only)
		}
	}
	if err != nil {
		fmt.Fprintf(stderr, "coach-eval review-check: %v\n", err)
		return CommandInput
	}
	return forEach(made.tasks, made.atOnce, stdout, stderr, func(task reviewtasks.Task) (string, error) {
		complaints, err := made.grader.CheckTask(context.Background(), task, *repeats)
		if err != nil {
			complaints = append(complaints, err.Error())
		}
		if len(complaints) > 0 {
			return "", errors.New("FAIL " + task.ID + " " + strings.Join(complaints, "\nFAIL "+task.ID+" "))
		}
		return "ok " + task.ID, nil
	})
}

// GradeCommand is `coach-eval review-grade`: it grades every raw record that has no grades yet, committed or held back.
func GradeCommand(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("coach-eval review-grade", flag.ContinueOnError)
	var store reviewrecords.Store
	flags.StringVar(&store.Dir, "records", "", "the directory of the raw records, where the grades go too")
	flags.StringVar(&store.HeldDir, "held", "", "the directory of the records that were held back")
	flags.StringVar(&store.TermsFile, "private-terms", "", "a file with private terms, one per line, outside any repository")
	again := flags.Bool("again", false, "grade the records that have grades as well")
	made, err := parse(flags, args, stderr)
	records := []string{}
	if err == nil {
		records, err = rawRecords(store)
	}
	if err == nil {
		store.Known, err = hostValues()
	}
	if err != nil {
		fmt.Fprintf(stderr, "coach-eval review-grade: %v\n", err)
		return CommandInput
	}
	return forEach(records, made.atOnce, stdout, stderr, func(path string) (string, error) {
		name := strings.TrimSuffix(filepath.Base(path), ".json")
		done, err := made.gradeFile(store, path, name, *again)
		if err != nil {
			return "", fmt.Errorf("FAIL %s: %w", name, err)
		}
		return done, nil
	})
}

func (s setup) gradeFile(store reviewrecords.Store, path, name string, again bool) (string, error) {
	grading := lastGrading(store, name) + 1
	if grading > 1 && !again {
		return "", nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	record, err := reviewrecords.Decode(data)
	if err != nil {
		return "", err
	}
	i := slices.IndexFunc(s.tasks, func(task reviewtasks.Task) bool { return task.ID == record.Task.ID })
	if i < 0 {
		return "", fmt.Errorf("its task %s is not among the tasks", record.Task.ID)
	}
	grades, err := s.grader.Grade(context.Background(), s.tasks[i], data, grading)
	if err != nil {
		return "", err
	}
	receipt, err := store.WriteGrades(grades)
	if err != nil {
		return "", err
	}
	line := fmt.Sprintf("graded %s (grading %d)", name, grading)
	if len(receipt.HeldBack) > 0 {
		line += ", held back"
	}
	return line, nil
}

func parse(flags *flag.FlagSet, args []string, stderr io.Writer) (setup, error) {
	flags.SetOutput(stderr)
	tasks := flags.String("tasks", "", "the directory with one directory of tasks per language")
	protocol := flags.String("protocol", "", "the study's protocol, which has the matching rules")
	module := flags.String("eval-module", "eval", "the eval module, which pins gocognit")
	image := flags.String("image", "", "the image of a task that names none")
	atOnce := flags.Int("parallel", 4, "how many tasks or records at once")
	if err := flags.Parse(args); err != nil {
		return setup{}, err
	}
	rules, err := matchingRules(*protocol)
	if err != nil {
		return setup{}, err
	}
	loaded, err := reviewtasks.LoadAll(*tasks)
	if err != nil {
		return setup{}, err
	}
	if len(loaded) == 0 {
		return setup{}, fmt.Errorf("there is no task under %s/<language>/", *tasks)
	}
	gocognit, err := evaldetect.ResolveGocognit(*module, nil)
	if err != nil {
		return setup{}, err
	}
	grader := Grader{Version: buildVersion(), Rules: rules, Gocognit: gocognit, SandboxFor: func(task reviewtasks.Task) Sandbox {
		if task.Image == "" {
			return Docker{Image: *image}
		}
		return Docker{Image: task.Image}
	}}
	return setup{tasks: loaded, grader: grader, atOnce: max(1, *atOnce)}, nil
}

func matchingRules(protocol string) (findingmatch.Rules, error) {
	data, err := os.ReadFile(protocol)
	if err != nil {
		return findingmatch.Rules{}, fmt.Errorf("the protocol: %w", err)
	}
	var file struct {
		Matching findingmatch.Rules `json:"matching"`
	}
	if err := json.Unmarshal(data, &file); err != nil {
		return findingmatch.Rules{}, fmt.Errorf("the protocol: %w", err)
	}
	if len(file.Matching.AcceptedCategories) == 0 || len(file.Matching.CoachRuleCategory) == 0 {
		return findingmatch.Rules{}, fmt.Errorf("%s has no matching rules", protocol)
	}
	return file.Matching, nil
}

var notRawRecord = regexp.MustCompile(`\.(grades\.\d+(\.held)?|held)\.json$`)

func rawRecords(store reviewrecords.Store) ([]string, error) {
	records := []string{}
	for _, dir := range []string{store.Dir, store.HeldDir} {
		paths, err := filepath.Glob(filepath.Join(dir, "*.json"))
		if err != nil {
			return nil, err
		}
		records = append(records, slices.DeleteFunc(paths, notRawRecord.MatchString)...)
	}
	if store.Dir == "" || store.HeldDir == "" || len(records) == 0 {
		return nil, fmt.Errorf("there is no raw record in %q or %q", store.Dir, store.HeldDir)
	}
	return records, nil
}

func lastGrading(store reviewrecords.Store, name string) int {
	last := 0
	for {
		file := fmt.Sprintf("%s.grades.%d", name, last+1)
		_, clean := os.Lstat(filepath.Join(store.Dir, file+".json"))
		_, held := os.Lstat(filepath.Join(store.HeldDir, file+".json"))
		if clean != nil && held != nil {
			return last
		}
		last++
	}
}

// hostValues are the values that name this computer or its user. Grades are scanned for them before they are saved.
func hostValues() ([]string, error) {
	host, err := os.Hostname()
	if err != nil {
		return nil, err
	}
	account, err := user.Current()
	if err != nil {
		return nil, err
	}
	return []string{host, account.HomeDir}, nil
}

// buildVersion is the commit that this program was built from.
func buildVersion() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "unknown"
	}
	version := "unknown"
	for _, setting := range info.Settings {
		switch {
		case setting.Key == "vcs.revision":
			version = setting.Value + strings.TrimPrefix(version, "unknown")
		case setting.Key == "vcs.modified" && setting.Value == "true":
			version += "-modified"
		}
	}
	return version
}

// forEach works on several items at once and prints each result as it comes.
func forEach[T any](items []T, atOnce int, stdout, stderr io.Writer, work func(T) (string, error)) int {
	var printing sync.Mutex
	var working sync.WaitGroup
	code := CommandOK
	slots := make(chan struct{}, atOnce)
	for _, item := range items {
		slots <- struct{}{}
		working.Go(func() {
			defer func() { <-slots }()
			line, err := work(item)
			printing.Lock()
			defer printing.Unlock()
			if err != nil {
				code = CommandFailed
				fmt.Fprintln(stderr, err)
			} else if line != "" {
				fmt.Fprintln(stdout, line)
			}
		})
	}
	working.Wait()
	return code
}
