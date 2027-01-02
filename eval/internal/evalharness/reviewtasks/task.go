package reviewtasks

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/lousy-agents/coach/eval/internal/evalmanifest"
)

// Task is task.json, with the request and where the task is on disk. The answer key is not part of it.
type Task struct {
	SchemaVersion string    `json:"schema_version"`
	ID            string    `json:"id"`
	Language      string    `json:"language"`
	Phase         string    `json:"phase"`
	Source        string    `json:"source"`
	InspiredBy    any       `json:"inspired_by,omitempty"`
	Upstream      *Upstream `json:"upstream,omitempty"`
	Image         string    `json:"image,omitempty"`
	VisibleTest   string    `json:"visible_test"`
	HasProblems   bool      `json:"has_problems"`

	Dir     string `json:"-"`
	Request string `json:"-"`
	// NoRules builds the task without the project's written rules. Only WithoutRules sets it.
	NoRules bool `json:"-"`
}

type Upstream struct {
	Repository string `json:"repository"`
	Commit     string `json:"commit"`
	License    string `json:"license"`
}

// Load reads one task directory.
func Load(dir string) (Task, error) {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return Task{}, err
	}
	var task Task
	if err := readJSON(filepath.Join(dir, "task.json"), &task); err != nil {
		return Task{}, err
	}
	request, err := os.ReadFile(filepath.Join(dir, "request.md"))
	if err != nil {
		return Task{}, err
	}
	task.Dir, task.Request = dir, strings.TrimSpace(string(request))
	if err := task.check(); err != nil {
		return Task{}, fmt.Errorf("%s: %w", dir, err)
	}
	return task, nil
}

// LoadAll reads every task under root/<language>/, in the order of their IDs.
func LoadAll(root string) ([]Task, error) {
	paths, err := filepath.Glob(filepath.Join(root, "*", "*", "task.json"))
	if err != nil {
		return nil, err
	}
	var tasks []Task
	for _, path := range paths {
		task, err := Load(filepath.Dir(path))
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}
	slices.SortFunc(tasks, func(a, b Task) int { return strings.Compare(a.ID, b.ID) })
	return tasks, nil
}

func (t Task) check() error {
	var problems []error
	if t.ID != filepath.Base(t.Dir) {
		problems = append(problems, fmt.Errorf("the id %q is not the directory's name", t.ID))
	}
	allowed := map[string][]string{
		"language": {"go", "typescript"}, "phase": {"pilot", "confirmatory"}, "source": {"synthetic", "real_commit"},
	}
	for field, value := range map[string]string{"language": t.Language, "phase": t.Phase, "source": t.Source} {
		if !slices.Contains(allowed[field], value) {
			problems = append(problems, fmt.Errorf("%s is %q, not one of %v", field, value, allowed[field]))
		}
	}
	if t.Request == "" || t.VisibleTest == "" {
		problems = append(problems, errors.New("the request or the visible test is empty"))
	}
	if _, err := os.Stat(filepath.Join(t.Dir, "tree", ".claude")); !errors.Is(err, fs.ErrNotExist) {
		problems = append(problems, errors.New("tree/.claude would change the agent's settings"))
	}
	return errors.Join(problems...)
}

// Key reads the answer key.
func (t Task) Key() (evalmanifest.ReviewKey, error) {
	data, err := os.ReadFile(filepath.Join(t.Dir, "key", "key.json"))
	if err != nil {
		return evalmanifest.ReviewKey{}, err
	}
	key, err := evalmanifest.ParseReviewKey(data)
	if err != nil {
		return evalmanifest.ReviewKey{}, fmt.Errorf("task %s: %w", t.ID, err)
	}
	return key, nil
}

// PresentProblems are the IDs of the problems an agent's tree carries: all of them, or none in a task without any.
func (t Task) PresentProblems() ([]string, error) {
	key, err := t.Key()
	ids := []string{}
	for _, problem := range key.Problems {
		if t.HasProblems {
			ids = append(ids, problem.ID)
		}
	}
	return ids, err
}

func readJSON(path string, into any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, into); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}
