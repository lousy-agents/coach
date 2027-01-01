package studyreport

import (
	"encoding/json"
	"fmt"
	"slices"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewanalysis"
)

var knownNeeds = []string{"one_function", "another_place", "time_or_design"}

// needs says, per language, what it takes to find each planted problem, and how the labels were made.
type needs map[string]struct {
	LabeledBy       string                       `json:"labeled_by"`
	LabeledOn       string                       `json:"labeled_on"`
	KnewCoachResult bool                         `json:"knew_coach_result"`
	AfterTheScan    bool                         `json:"after_the_scan"`
	Unsure          []string                     `json:"unsure,omitempty"`
	Tasks           map[string]map[string]string `json:"tasks"`
}

func (n needs) of(language, task, problem string) (string, error) {
	need := n[language].Tasks[task][problem]
	if need == "" {
		return "", fmt.Errorf("--needs: %s %s has no label", task, problem)
	}
	if !slices.Contains(knownNeeds, need) {
		return "", fmt.Errorf("--needs: %s %s has the label %q, which is not one of %v", task, problem, need, knownNeeds)
	}
	return need, nil
}

// label puts the labels of the file at path on the problems. Without a path they stay unlabeled.
func label(blocks []reviewanalysis.Block, path string) error {
	read, err := optional[needs](path)
	if err != nil || read == nil {
		return err
	}
	for _, block := range blocks {
		for _, result := range block.Arms {
			for i, problem := range result.Problems {
				if result.Problems[i].Needs, err = read.of(block.Language, block.Task, problem.ID); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// readNeeds checks the labels against the problems of a scan, when there is one.
func readNeeds(path string, scan *json.RawMessage) (*needs, error) {
	read, err := optional[needs](path)
	if err != nil || read == nil || scan == nil {
		return read, err
	}
	var scanned struct {
		Languages map[string]struct {
			Tasks []struct {
				Task     string `json:"task"`
				Problems []struct {
					ID string `json:"id"`
				} `json:"problems"`
			} `json:"tasks"`
		} `json:"languages"`
	}
	if err := json.Unmarshal(*scan, &scanned); err != nil {
		return nil, err
	}
	for name, language := range scanned.Languages {
		for _, task := range language.Tasks {
			for _, problem := range task.Problems {
				if _, err := read.of(name, task.Task, problem.ID); err != nil {
					return nil, err
				}
			}
		}
	}
	return read, nil
}
