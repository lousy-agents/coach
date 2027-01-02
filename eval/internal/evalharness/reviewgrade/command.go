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
	"slices"
	"strings"
	"sync"

	"github.com/lousy-agents/coach/eval/internal/evaldetect"
	"github.com/lousy-agents/coach/eval/internal/evalgen"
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
	// protocol is the SHA-256 of the protocol that the matching rules are from.
	protocol string
}

// CheckCommand is `coach-eval review-check`: it grades known trees of every task and prints "ok <task>", or
// "FAIL <task> <complaint>" on stderr.
func CheckCommand(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("coach-eval review-check", flag.ContinueOnError)
	repeats := flags.Int("repeats", 20, "how often a proof that decides alone runs")
	only := flags.String("only", "", "the one task to check")
	image := flags.String("image", "", "the image for every task, in place of the one that the task names")
	made, err := parse(flags, args, stderr)
	if *image != "" {
		for i := range made.tasks {
			made.tasks[i].Image = *image
		}
	} else if err == nil {
		err = pinnedImages(made.tasks)
	}
	if err == nil && *only != "" {
		made.tasks = slices.DeleteFunc(made.tasks, func(task reviewtasks.Task) bool { return task.ID != *only })
		if len(made.tasks) == 0 {
			err = fmt.Errorf("there is no task %s", *only)
		}
	}
	if err == nil {
		err = made.useDocker(context.Background())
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
	beforeHook := flags.Bool("before-hook-only", false, "grade only the code from before the hook first ran, for a decision that may not see what the hook did")
	made, err := parse(flags, args, stderr)
	made.grader.BeforeHookOnly = *beforeHook
	if err == nil {
		err = pinnedImages(made.tasks)
	}
	records := []string{}
	if err == nil {
		records, err = rawRecords(store)
	}
	if err == nil {
		store.Known, err = hostValues()
	}
	if err == nil {
		err = made.useDocker(context.Background())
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

// useDocker runs the tests of each task in the task's image, those in Go with a warm cache.
func (s *setup) useDocker(ctx context.Context) error {
	goCaches := map[string]string{}
	for _, task := range s.tasks {
		if task.Language != "go" || goCaches[task.Image] != "" {
			continue
		}
		cache, err := WarmGoCache(ctx, task.Image)
		if err != nil {
			return err
		}
		goCaches[task.Image] = cache
	}
	s.grader.SandboxFor = func(task reviewtasks.Task) Sandbox { return Docker{Image: task.Image, GoCache: goCaches[task.Image]} }
	return nil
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
	if record.Protocol.SHA256 != s.protocol {
		return "", errors.New("the record was made under another protocol")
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
	atOnce := flags.Int("parallel", 2, "how many containers at once, each with up to 3 GB of memory")
	if err := flags.Parse(args); err != nil {
		return setup{}, err
	}
	rules, keys, hash, err := readProtocol(*protocol)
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
	hashes, err := reviewtasks.HashSet(loaded)
	if err != nil {
		return setup{}, err
	}
	if keys != "" && keys != hashes.Keys {
		return setup{}, fmt.Errorf("the answer keys are not those of the protocol's keys_sha256")
	}
	gocognit, err := evaldetect.ResolveGocognit(*module, nil)
	if err != nil {
		return setup{}, err
	}
	var typeScript evalgen.TypeScriptTools
	if slices.ContainsFunc(loaded, func(task reviewtasks.Task) bool { return task.Language == "typescript" }) {
		if typeScript, err = evalgen.ResolveTypeScriptTools(*module); err != nil {
			return setup{}, err
		}
	}
	grader := Grader{Rules: rules, Gocognit: gocognit, Compiler: typeScript.TSC}
	return setup{tasks: loaded, grader: grader, atOnce: max(1, *atOnce), protocol: hash}, nil
}

// readProtocol gives the matching rules, the hash of the answer keys, which a draft does not have, and the file's own hash.
func readProtocol(protocol string) (rules findingmatch.Rules, keys, hash string, err error) {
	data, err := os.ReadFile(protocol)
	if err != nil {
		return rules, "", "", fmt.Errorf("the protocol: %w", err)
	}
	var file struct {
		Matching findingmatch.Rules `json:"matching"`
		Seeds    struct {
			Keys string `json:"keys_sha256"`
		} `json:"seeds"`
	}
	if err := json.Unmarshal(data, &file); err != nil {
		return rules, "", "", fmt.Errorf("the protocol: %w", err)
	}
	if len(file.Matching.AcceptedCategories) == 0 || len(file.Matching.CoachRuleCategory) == 0 {
		return rules, "", "", fmt.Errorf("%s has no matching rules", protocol)
	}
	return file.Matching, file.Seeds.Keys, reviewrecords.SHA256(data), nil
}

var namedByContent = regexp.MustCompile(`^(\S+@)?sha256:[0-9a-f]{64}$`)

func pinnedImages(tasks []reviewtasks.Task) error {
	for _, task := range tasks {
		if !namedByContent.MatchString(task.Image) {
			return fmt.Errorf("the image %s of task %s has to be named by its content, as in <name>@sha256:<hash>", task.Image, task.ID)
		}
	}
	return nil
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
