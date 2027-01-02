package reviewhost

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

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
	ParallelRuns int    `json:"parallel_runs"`
	Budget       Budget `json:"budget"`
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
		// TasksWithoutRulesSHA256 is the same for the tasks in a project without written rules.
		TasksWithoutRulesSHA256 map[string]map[string]string `json:"tasks_without_rules_sha256"`
	} `json:"seeds"`
	// Cells, Trial and Main are only in a study that compares models.
	Cells []Cell   `json:"cells"`
	Trial trial    `json:"trial"`
	Main  mainRuns `json:"main"`
	// Judging names the two models by their part in the comparison, which decides the order of main.cells.
	Judging struct {
		Cheaper  string `json:"cheaper"`
		Stronger string `json:"stronger"`
	} `json:"judging"`
	Clock struct {
		// LastStart is when the last confirmatory block may start, and StopOpenRuns when the open ones are stopped.
		LastStart    time.Time `json:"last_start"`
		StopOpenRuns time.Time `json:"stop_open_runs"`
	} `json:"clock"`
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
	if err := protocol.Budget.check(); err != nil {
		return Protocol{}, err
	}
	if _, err := reviewrun.ModelRuns(protocol.Arms); err != nil || len(protocol.Arms) == 0 {
		return Protocol{}, fmt.Errorf("the protocol's arms cannot be run: %v", err)
	}
	return protocol, protocol.checkCells()
}

// mayChange are the parts of the protocol that the pilot sets. Everything else is as it was when the runner started.
var mayChange = []string{
	"status", "parallel_runs", "pilot.records_sha256",
	"sample.tasks_per_language", "sample.tasks_with_problems_per_language", "sample.sources", "problem_classes.counts",
	"main.cells", "main.questions",
}

// tasksPath may lose entries, for a smaller sample. The hashes that stay are as they were.
const tasksPath = "seeds.tasks_sha256."

// holds says whether what other runs left of the owner's totals is enough for the pilot, every task once and the labels.
func (p Permission) holds(draft Protocol, tasks map[string]map[string]string, used spent) error {
	runs, err := reviewrun.ModelRuns(draft.Arms)
	if err != nil || !p.given() {
		return err
	}
	blocks := len(tasks)
	for _, named := range tasks {
		blocks += len(named)
	}
	if draft.hasCells() {
		blocks = draft.mostBlocks()
	}
	labels, tokensForLabels := draft.labelReserve()
	if need, left := blocks*runs+labels, p.Caps.Trials-used.trials; left < need {
		return fmt.Errorf("decision 15.15 leaves %d trials, and the plan needs %d", left, need)
	}
	if need, left := int64(2*runs)*min(p.Caps.TokensPerRun, draft.Budget.TokensPerRun)+tokensForLabels, p.Caps.TokensTotal-used.tokens; left < need {
		return fmt.Errorf("decision 15.15 leaves %d tokens in all, and a block and the labels can need %d", left, need)
	}
	return nil
}

// seededOrder is the order in which the blocks of all confirmatory tasks run: each language has its own, and they take
// turns, so that an early end leaves whole blocks of both. A shorter sample keeps it. The tasks without problems come
// last in a language, because they say nothing about missed problems, and a small sample needs all it can get of those.
func (p Protocol) seededOrder(tasks []reviewtasks.Task) []string {
	queues := [][]string{p.seededTasks(tasks, "go"), p.seededTasks(tasks, "typescript")}
	var order []string
	for len(queues[0])+len(queues[1]) > 0 {
		for i, queue := range queues {
			if len(queue) > 0 {
				order, queues[i] = append(order, queue[0]), queue[1:]
			}
		}
	}
	return order
}

func (p Protocol) seededTasks(tasks []reviewtasks.Task, language string) []string {
	ids := map[bool][]string{}
	for _, task := range tasks {
		if task.Phase == phaseConfirmatory && task.Language == language {
			ids[task.HasProblems] = append(ids[task.HasProblems], task.ID)
		}
	}
	return append(reviewrun.BlockOrder(ids[true], p.Seeds.Order), reviewrun.BlockOrder(ids[false], p.Seeds.Order)...)
}

// cutFromTheEnd says whether the named tasks of a language are the first ones of its seeded order.
func (p Protocol) cutFromTheEnd(tasks []reviewtasks.Task, language string, named map[string]string) bool {
	order := p.seededTasks(tasks, language)
	return len(named) <= len(order) && !slices.ContainsFunc(order[:len(named)], func(id string) bool { _, in := named[id]; return !in })
}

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
		if !p.cutFromTheEnd(tasks, language, named) {
			return nil, fmt.Errorf("the %s tasks left out are not the end of the seeded order", language)
		}
		if !maps.Equal(counted, p.Sample.Sources[language]) {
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
