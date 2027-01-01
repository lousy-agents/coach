package reviewlabels

import (
	"cmp"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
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
	if err := flags.Parse(args); err != nil {
		return CommandInput
	}
	result, err := compareStored([]string{*dir, *held}, *labelled)
	if err == nil {
		err = json.NewEncoder(stdout).Encode(result)
	}
	if err != nil {
		fmt.Fprintf(stderr, "coach-eval review-matcher-errors: %v\n", err)
		return CommandInput
	}
	return CommandOK
}

func compareStored(dirs []string, labelled string) (MatcherErrors, error) {
	data, err := os.ReadFile(filepath.Join(labelled, sampleFile))
	if err != nil {
		return MatcherErrors{}, err
	}
	var key SampleKey
	if err := json.Unmarshal(data, &key); err != nil {
		return MatcherErrors{}, fmt.Errorf("%s: %w", sampleFile, err)
	}
	answers, err := storedAnswers(labelled)
	if err != nil {
		return MatcherErrors{}, err
	}
	records, grades, err := stored(dirs)
	if err != nil {
		return MatcherErrors{}, err
	}
	return Compare(key, records, grades, answers)
}

// stored reads the records and grades. The notice of a file that was held back has its file in the other directory.
func stored(dirs []string) ([]reviewrecords.Record, []reviewrecords.Grades, error) {
	var records []reviewrecords.Record
	var grades []reviewrecords.Grades
	for _, dir := range dirs {
		paths, err := filepath.Glob(filepath.Join(dir, "*.json"))
		if err != nil {
			return nil, nil, err
		}
		for _, path := range paths {
			name := filepath.Base(path)
			if strings.HasSuffix(name, ".held.json") {
				continue
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return nil, nil, err
			}
			if strings.Contains(name, ".grades.") {
				graded, err := reviewrecords.DecodeGrades(data)
				if err != nil {
					return nil, nil, fmt.Errorf("%s: %w", name, err)
				}
				grades = append(grades, graded)
				continue
			}
			record, err := reviewrecords.Decode(data)
			if err != nil {
				return nil, nil, fmt.Errorf("%s: %w", name, err)
			}
			records = append(records, record)
		}
	}
	return records, grades, nil
}

// storedAnswers joins the answers of each labeller over all batches.
func storedAnswers(dir string) ([2]string, error) {
	paths, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		return [2]string{}, err
	}
	byLabeller := map[string][]string{}
	for _, path := range paths {
		if filepath.Base(path) == sampleFile {
			continue
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return [2]string{}, err
		}
		var written struct {
			Labeller string `json:"labeller"`
			Answer   string `json:"answer"`
		}
		if err := json.Unmarshal(data, &written); err != nil {
			return [2]string{}, fmt.Errorf("%s: %w", filepath.Base(path), err)
		}
		byLabeller[written.Labeller] = append(byLabeller[written.Labeller], written.Answer)
	}
	if len(byLabeller) != 2 {
		return [2]string{}, errors.New("the answers have to be those of two labellers")
	}
	both := []string{}
	for _, answers := range byLabeller {
		both = append(both, strings.Join(answers, "\n"))
	}
	slices.SortFunc(both, cmp.Compare[string])
	return [2]string(both), nil
}
