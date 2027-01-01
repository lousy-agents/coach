package reviewlabels

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
)

// Exit codes of `coach-eval review-matcher-errors`.
const (
	CommandOK    = 0
	CommandInput = 2
)

const sampleFile = "sample.json"

// Command is `coach-eval review-matcher-errors`: it prints MatcherErrors for stored records, grades and answers.
func Command(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("coach-eval review-matcher-errors", flag.ContinueOnError)
	flags.SetOutput(stderr)
	dir := flags.String("records", "", "the directory of the raw records and their grades")
	held := flags.String("held", "", "the directory of the records that were held back")
	labelled := flags.String("labels", "", "the directory with "+sampleFile+" and the labellers' answers")
	labelsHeld := flags.String("labels-held", "", "the directory of the answers that were held back, if there are any")
	if err := flags.Parse(args); err != nil {
		return CommandInput
	}
	if *dir == "" || *held == "" || *labelled == "" {
		fmt.Fprintln(stderr, "coach-eval review-matcher-errors: it needs --records, --held and --labels")
		return CommandInput
	}
	result, err := compareStored([]string{*dir, *held}, []string{*labelled, *labelsHeld})
	if err == nil {
		err = json.NewEncoder(stdout).Encode(result)
	}
	if err != nil {
		fmt.Fprintf(stderr, "coach-eval review-matcher-errors: %v\n", err)
		return CommandInput
	}
	return CommandOK
}

func compareStored(recordDirs, labelDirs []string) (MatcherErrors, error) {
	labelled, err := readStored(labelDirs)
	if err != nil {
		return MatcherErrors{}, err
	}
	var key SampleKey
	if err := json.Unmarshal(labelled[sampleFile], &key); err != nil {
		return MatcherErrors{}, fmt.Errorf("%s: %w", sampleFile, err)
	}
	delete(labelled, sampleFile)
	answers, err := storedAnswers(labelled)
	if err != nil {
		return MatcherErrors{}, err
	}
	files, err := readStored(recordDirs)
	if err != nil {
		return MatcherErrors{}, err
	}
	records, grades, err := stored(files)
	if err != nil {
		return MatcherErrors{}, err
	}
	return Compare(key, records, grades, answers)
}

// readStored reads the JSON files of a store by name. A file that was held back has a notice in the first directory and
// has to be in the second one.
func readStored(dirs []string) (map[string][]byte, error) {
	files := map[string][]byte{}
	notices := []string{}
	for _, dir := range dirs {
		if dir == "" {
			continue
		}
		paths, err := filepath.Glob(filepath.Join(dir, "*.json"))
		if err != nil {
			return nil, err
		}
		for _, path := range paths {
			name := filepath.Base(path)
			if heldBack, isNotice := strings.CutSuffix(name, ".held.json"); isNotice {
				notices = append(notices, heldBack+".json")
				continue
			}
			if files[name], err = os.ReadFile(path); err != nil {
				return nil, err
			}
		}
	}
	for _, name := range notices {
		if files[name] == nil {
			return nil, fmt.Errorf("%s was held back and is in none of the directories", name)
		}
	}
	return files, nil
}

func stored(files map[string][]byte) ([]reviewrecords.Record, []reviewrecords.Grades, error) {
	var records []reviewrecords.Record
	var grades []reviewrecords.Grades
	for _, name := range slices.Sorted(maps.Keys(files)) {
		if strings.Contains(name, ".grades.") {
			graded, err := reviewrecords.DecodeGrades(files[name])
			if err != nil {
				return nil, nil, fmt.Errorf("%s: %w", name, err)
			}
			if raw, there := files[graded.Record+".json"]; there && reviewrecords.SHA256(raw) != graded.RecordSHA256 {
				return nil, nil, fmt.Errorf("%s graded another version of the record", name)
			}
			grades = append(grades, graded)
			continue
		}
		record, err := reviewrecords.Decode(files[name])
		if err != nil {
			return nil, nil, fmt.Errorf("%s: %w", name, err)
		}
		records = append(records, record)
	}
	return records, grades, nil
}

// storedAnswers joins the answers of each labeller over all batches.
func storedAnswers(files map[string][]byte) ([2]string, error) {
	byLabeller := map[int]string{}
	for _, name := range slices.Sorted(maps.Keys(files)) {
		var written struct {
			Labeller int    `json:"labeller"`
			Answer   string `json:"answer"`
		}
		if err := json.Unmarshal(files[name], &written); err != nil {
			return [2]string{}, fmt.Errorf("%s: %w", name, err)
		}
		byLabeller[written.Labeller] += written.Answer + "\n"
	}
	if len(byLabeller) != 2 || byLabeller[1] == "" || byLabeller[2] == "" {
		return [2]string{}, errors.New("the answers have to be those of two labellers, 1 and 2")
	}
	return [2]string{byLabeller[1], byLabeller[2]}, nil
}
