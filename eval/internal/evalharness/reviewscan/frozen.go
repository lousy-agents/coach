package reviewscan

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"

	"github.com/lousy-agents/coach/eval/internal/evalgrade/findingmatch"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrun"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewtasks"
)

type protocol struct {
	Status string `json:"status"`
	Pins   struct {
		Coach struct {
			Version      string             `json:"version"`
			Commit       string             `json:"commit"`
			BinarySHA256 map[string]*string `json:"binary_sha256"`
		} `json:"coach"`
		TypeScript string `json:"typescript"`
	} `json:"pins"`
	Matching findingmatch.Rules `json:"matching"`
	Seeds    struct {
		KeysSHA256  *string                       `json:"keys_sha256"`
		TasksSHA256 map[string]map[string]*string `json:"tasks_sha256"`
	} `json:"seeds"`
}

func readProtocol(path string, draft bool) (protocol, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return protocol{}, err
	}
	var plan protocol
	if err := json.Unmarshal(data, &plan); err != nil {
		return protocol{}, fmt.Errorf("%s: %w", path, err)
	}
	// A scan before the freeze could shape the protocol, so it takes a flag that the output repeats.
	if plan.Status != "frozen" && !draft {
		return protocol{}, fmt.Errorf("%s is not frozen; --draft scans all the same", path)
	}
	if len(plan.Matching.CoachRuleCategory) == 0 || len(plan.Matching.AcceptedCategories) == 0 {
		return protocol{}, fmt.Errorf("%s has no matching rules", path)
	}
	return plan, nil
}

// chosen gives the confirmatory tasks to scan: those of a frozen protocol, unchanged, or all of them for a draft.
func (p protocol) chosen(ctx context.Context, all []reviewtasks.Task) ([]reviewtasks.Task, error) {
	var tasks []reviewtasks.Task
	if p.Status != "frozen" {
		for _, task := range all {
			if task.Phase == "confirmatory" {
				tasks = append(tasks, task)
			}
		}
		return tasks, nil
	}
	keys, err := reviewtasks.HashSet(all)
	if err != nil {
		return nil, err
	}
	if p.Seeds.KeysSHA256 == nil || *p.Seeds.KeysSHA256 != keys.Keys {
		return nil, errors.New("the answer keys are not those of the frozen protocol")
	}
	for _, language := range slices.Sorted(maps.Keys(p.Seeds.TasksSHA256)) {
		for _, id := range slices.Sorted(maps.Keys(p.Seeds.TasksSHA256[language])) {
			task, err := unchanged(ctx, all, language, id, p.Seeds.TasksSHA256[language][id])
			if err != nil {
				return nil, err
			}
			tasks = append(tasks, task)
		}
	}
	return tasks, nil
}

func unchanged(ctx context.Context, all []reviewtasks.Task, language, id string, pin *string) (reviewtasks.Task, error) {
	at := slices.IndexFunc(all, func(task reviewtasks.Task) bool { return task.ID == id && task.Language == language })
	if at < 0 {
		return reviewtasks.Task{}, fmt.Errorf("%s: this task of the frozen protocol is missing", id)
	}
	tree, err := reviewrun.StartTree(ctx, all[at])
	if err != nil {
		return reviewtasks.Task{}, err
	}
	if pin == nil || *pin != tree {
		return reviewtasks.Task{}, fmt.Errorf("%s: this task is not the one in the frozen protocol", id)
	}
	return all[at], nil
}

// pinned gives the hash of the binary, which has to be one that the protocol states.
func (p protocol) pinned(coach string) (string, error) {
	data, err := os.ReadFile(coach)
	if err != nil {
		return "", err
	}
	hash := reviewrecords.SHA256(data)
	for _, pin := range p.Pins.Coach.BinarySHA256 {
		if pin != nil && *pin == hash {
			return hash, nil
		}
	}
	return "", fmt.Errorf("%s is not the binary that the protocol pins", coach)
}

func (p protocol) compiler(nodeModules string, tasks []reviewtasks.Task) error {
	typeScript := slices.ContainsFunc(tasks, func(task reviewtasks.Task) bool { return task.Language == "typescript" })
	if nodeModules == "" {
		if typeScript {
			return errors.New("--node-modules is required for the TypeScript tasks")
		}
		return nil
	}
	data, err := os.ReadFile(filepath.Join(nodeModules, "typescript", "package.json"))
	if err != nil {
		return err
	}
	var found struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal(data, &found); err != nil {
		return err
	}
	if found.Version != p.Pins.TypeScript {
		return fmt.Errorf("%s has TypeScript %s, and the protocol pins %s", nodeModules, found.Version, p.Pins.TypeScript)
	}
	return nil
}
