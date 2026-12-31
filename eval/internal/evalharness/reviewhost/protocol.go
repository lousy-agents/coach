package reviewhost

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrun"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewtasks"
)

// Protocol is what the runner reads of the study's protocol. The whole document is kept for the comparison.
type Protocol struct {
	Status     string   `json:"status"`
	ProtocolID string   `json:"protocol_id"`
	Arms       []string `json:"arms"`
	Sample     struct {
		TasksPerLanguage int                          `json:"tasks_per_language"`
		Sources          map[string]map[string]source `json:"sources"`
	} `json:"sample"`
	ParallelRuns int `json:"parallel_runs"`
	Pilot        struct {
		RecordsSHA256 string `json:"records_sha256"`
	} `json:"pilot"`
	Pins struct {
		Coach struct {
			Version      string            `json:"version"`
			Commit       string            `json:"commit"`
			BinarySHA256 map[string]string `json:"binary_sha256"`
		} `json:"coach"`
		HookScriptSHA256 string            `json:"hook_script_sha256"`
		TypeScript       string            `json:"typescript"`
		CLIVersion       string            `json:"cli_version"`
		Model            string            `json:"model"`
		Effort           string            `json:"effort"`
		Images           map[string]string `json:"images"`
		PromptsSHA256    map[string]string `json:"prompts_sha256"`
		GeneratorVersion string            `json:"generator_version"`
	} `json:"pins"`
	Seeds struct {
		Order string `json:"order"`
		// TasksSHA256 has the hash of each task's start tree, by language and task.
		TasksSHA256 map[string]map[string]string `json:"tasks_sha256"`
		KeysSHA256  string                       `json:"keys_sha256"`
	} `json:"seeds"`
	Publication struct {
		MarkerString string `json:"marker_string"`
	} `json:"publication"`

	SHA256   string `json:"-"`
	document map[string]any
}

type source struct {
	Tasks        int `json:"tasks"`
	WithProblems int `json:"with_problems"`
}

// ParseProtocol reads a protocol and hashes its bytes.
func ParseProtocol(data []byte) (Protocol, error) {
	var protocol Protocol
	if err := json.Unmarshal(data, &protocol); err != nil {
		return Protocol{}, err
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	if err := decoder.Decode(&protocol.document); err != nil {
		return Protocol{}, err
	}
	protocol.SHA256 = reviewrecords.SHA256(data)
	if _, err := reviewrun.ModelRuns(protocol.Arms); err != nil || len(protocol.Arms) == 0 {
		return Protocol{}, fmt.Errorf("the protocol's arms cannot be run: %v", err)
	}
	return protocol, nil
}

// mayChange are the parts of the protocol that the pilot sets. Everything else is as it was when the runner started.
var mayChange = []string{
	"status", "parallel_runs", "pilot.records_sha256",
	"sample.tasks_per_language", "sample.tasks_with_problems_per_language", "sample.sources", "problem_classes.counts",
}

// tasksPath may lose entries, for a smaller sample. The hashes that stay are as they were.
const tasksPath = "seeds.tasks_sha256."

// changesFrom lists the places where p differs from the draft and may not. A field that the draft does not have is
// never allowed, also not beside one that the pilot sets.
func (p Protocol) changesFrom(draft Protocol) []string {
	before, after := map[string]string{}, map[string]string{}
	flatten("", draft.document, before)
	flatten("", p.document, after)
	changed := map[string]bool{}
	for path, value := range after {
		if old, known := before[path]; !known || (old != value && !settledByPilot(path)) {
			changed[path] = true
		}
	}
	for path := range before {
		if _, kept := after[path]; !kept && !settledByPilot(path) && !strings.HasPrefix(path, tasksPath) {
			changed[path] = true
		}
	}
	return slices.Sorted(maps.Keys(changed))
}

func settledByPilot(path string) bool {
	return slices.ContainsFunc(mayChange, func(allowed string) bool {
		return path == allowed || strings.HasPrefix(path, allowed+".")
	})
}

func flatten(path string, value any, into map[string]string) {
	join := func(name string) string {
		return strings.TrimPrefix(path+"."+strings.ReplaceAll(name, ".", "\\."), ".")
	}
	switch value := value.(type) {
	case map[string]any:
		into[path] = "{}"
		for name, part := range value {
			flatten(join(name), part, into)
		}
	case []any:
		into[path] = "[]"
		for i, part := range value {
			flatten(join(fmt.Sprint(i)), part, into)
		}
	default:
		text, _ := json.Marshal(value)
		into[path] = string(text)
	}
}

// ChooseTasks returns the tasks that the protocol names. Their number has to be the one it states for each language
// and source, with and without problems.
func (p Protocol) ChooseTasks(tasks []reviewtasks.Task) ([]reviewtasks.Task, error) {
	var chosen []reviewtasks.Task
	for language, named := range p.Seeds.TasksSHA256 {
		counted := map[string]source{}
		for id := range named {
			at := slices.IndexFunc(tasks, func(task reviewtasks.Task) bool {
				return task.ID == id && task.Language == language && task.Phase == phaseConfirmatory
			})
			if at < 0 {
				return nil, fmt.Errorf("%s%s.%s is not a task of the confirmatory runs", tasksPath, language, id)
			}
			count := counted[tasks[at].Source]
			count.Tasks++
			if tasks[at].HasProblems {
				count.WithProblems++
			}
			counted[tasks[at].Source] = count
			chosen = append(chosen, tasks[at])
		}
		if len(named) != p.Sample.TasksPerLanguage || !maps.Equal(counted, p.Sample.Sources[language]) {
			return nil, fmt.Errorf("sample states other numbers of %s tasks than seeds.tasks_sha256 names", language)
		}
	}
	if len(chosen) == 0 {
		return nil, errors.New("the protocol names no tasks")
	}
	return chosen, nil
}

func pilotTasks(tasks []reviewtasks.Task) []reviewtasks.Task {
	return slices.DeleteFunc(slices.Clone(tasks), func(task reviewtasks.Task) bool { return task.Phase != "pilot" })
}
