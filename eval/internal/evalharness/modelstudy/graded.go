package modelstudy

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
)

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

// notAnOutcome are the ends of a session that say nothing of the agent. The runner starts such a block again.
var notAnOutcome = []string{"usage_limit", "harness_error", "killed"}
