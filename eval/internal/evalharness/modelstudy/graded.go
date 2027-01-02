package modelstudy

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
)

// graded is a record with its highest grading.
type graded struct {
	record reviewrecords.Record
	grades reviewrecords.Grades
}

// notAnOutcome are the ends of a session that say nothing of the agent. The runner starts such a block again.
var notAnOutcome = []string{"usage_limit", "harness_error", "killed"}

const (
	noRecord       = "no_record"
	heldBack       = "held_back"
	gradesHeldBack = "grades_held_back"
)

var errGradesHeldBack = errors.New(gradesHeldBack)

// sessionFiles are the files of a study's records, by directory: the public one, and the one of the records that the
// privacy scan held back, which only the owner's computer has.
type sessionFiles struct {
	dirs []string
	// tries are the sessions by block, such as "go-01_sonnet_rules.1".
	tries map[string][]string
}

var sessionFile = regexp.MustCompile(`^(.+)\.` + sessionStep + `\.(\d+)\.(\d+)(\.held)?\.json$`)

func listSessions(dirs ...string) (sessionFiles, error) {
	files := sessionFiles{tries: map[string][]string{}}
	for _, dir := range dirs {
		if dir == "" {
			continue
		}
		files.dirs = append(files.dirs, dir)
		entries, err := os.ReadDir(dir)
		if err != nil {
			return files, err
		}
		for _, entry := range entries {
			parts := sessionFile.FindStringSubmatch(entry.Name())
			if parts == nil {
				continue
			}
			block, name := parts[1]+"."+parts[2], strings.TrimSuffix(strings.TrimSuffix(entry.Name(), ".json"), ".held")
			if !slices.Contains(files.tries[block], name) {
				files.tries[block] = append(files.tries[block], name)
			}
		}
	}
	return files, nil
}

// last gives the newest try at a block that says something of the agent, or the reason why there is none.
func (f sessionFiles) last(block string) (one graded, reason string, err error) {
	tries := slices.Clone(f.tries[block])
	slices.SortFunc(tries, func(a, b string) int { return attemptOf(b) - attemptOf(a) })
	reason = noRecord
	for _, name := range tries {
		raw, there, err := f.read(name + ".json")
		if err != nil {
			return graded{}, "", err
		}
		if !there {
			return graded{}, heldBack, nil
		}
		record, err := reviewrecords.Decode(raw)
		if err != nil {
			return graded{}, "", fmt.Errorf("%s: %w", name, err)
		}
		if fault := faultOf(record); fault != "" {
			reason = fault
			continue
		}
		grades, err := f.gradesOf(name, reviewrecords.SHA256(raw))
		if errors.Is(err, errGradesHeldBack) {
			return graded{}, gradesHeldBack, nil
		}
		return graded{record, grades}, "", err
	}
	return graded{}, reason, nil
}

func attemptOf(name string) int {
	number, _ := strconv.Atoi(name[strings.LastIndex(name, ".")+1:])
	return number
}

func faultOf(record reviewrecords.Record) string {
	for _, reason := range []string{record.Exit.Reason, ended(record)} {
		if slices.Contains(notAnOutcome, reason) {
			return reason
		}
	}
	return ""
}

func (f sessionFiles) read(name string) ([]byte, bool, error) {
	for _, dir := range f.dirs {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if !errors.Is(err, os.ErrNotExist) {
			return data, err == nil, err
		}
	}
	return nil, false, nil
}

func (f sessionFiles) gradesOf(name, recordSHA256 string) (reviewrecords.Grades, error) {
	var newest []byte
	held := false
	for grading := 1; ; grading++ {
		data, there, err := f.read(fmt.Sprintf("%s.grades.%d.json", name, grading))
		if err != nil {
			return reviewrecords.Grades{}, err
		}
		_, notice, err := f.read(fmt.Sprintf("%s.grades.%d.held.json", name, grading))
		if err != nil {
			return reviewrecords.Grades{}, err
		}
		if !there && !notice {
			break
		}
		newest, held = data, !there
	}
	if held {
		return reviewrecords.Grades{}, errGradesHeldBack
	}
	if newest == nil {
		return reviewrecords.Grades{}, fmt.Errorf("%s is not graded", name)
	}
	grades, err := reviewrecords.DecodeGrades(newest)
	if err == nil && grades.RecordSHA256 != recordSHA256 {
		err = errors.New("the grades are of another record")
	}
	if err != nil {
		return reviewrecords.Grades{}, fmt.Errorf("%s: %w", name, err)
	}
	return grades, nil
}
