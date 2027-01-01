package studyreport

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
)

type scanResult struct {
	Coach struct {
		Version string `json:"version"`
	} `json:"coach"`
	Languages map[string]struct {
		Tasks []scannedTask `json:"tasks"`
	} `json:"languages"`
}

type scannedTask struct {
	Problems []scannedProblem `json:"problems"`
	Clean    struct {
		Flags   []any `json:"flags"`
		Excused []any `json:"excused"`
	} `json:"clean"`
}

type scannedProblem struct {
	Class    string `json:"class"`
	Inside   bool   `json:"inside"`
	Reported bool   `json:"reported"`
	// SameKind is false when only findings of another kind were at the place.
	SameKind *bool `json:"same_kind"`
}

func readScan(path string) (scanResult, error) {
	var scan scanResult
	raw, err := optional[json.RawMessage](path)
	if err != nil {
		return scan, err
	}
	if raw == nil {
		return scan, errors.New("the scan is empty")
	}
	if err := checkScan(*raw); err != nil {
		return scan, err
	}
	if err := json.Unmarshal(*raw, &scan); err != nil {
		return scan, err
	}
	return scan, scan.checkClasses()
}

func (s scanResult) checkClasses() error {
	for _, language := range s.Languages {
		for _, task := range language.Tasks {
			for _, problem := range task.Problems {
				if !slices.ContainsFunc(classNames, func(class className) bool { return class.id == problem.Class }) {
					return fmt.Errorf("no row for the kind of problem %q", problem.Class)
				}
			}
		}
	}
	return nil
}

// kindOfProblem has the problems of one class, the found ones first.
type kindOfProblem struct {
	name     string
	problems []scannedProblem
}

func kinds(tasks []scannedTask, inside bool) []kindOfProblem {
	byClass := map[string][]scannedProblem{}
	for _, task := range tasks {
		for _, problem := range task.Problems {
			if problem.Inside == inside {
				byClass[problem.Class] = append(byClass[problem.Class], problem)
			}
		}
	}
	var result []kindOfProblem
	for _, class := range classNames {
		if problems := byClass[class.id]; len(problems) > 0 {
			slices.SortStableFunc(problems, func(a, b scannedProblem) int { return rank(a) - rank(b) })
			result = append(result, kindOfProblem{name: class.name, problems: problems})
		}
	}
	return result
}

func found(problems []scannedProblem) int {
	count := 0
	for _, problem := range problems {
		count += 1 - rank(problem)
	}
	return count
}

func rank(problem scannedProblem) int {
	if problem.Reported {
		return 0
	}
	return 1
}
