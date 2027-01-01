package studyreport

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"slices"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewanalysis"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewanalysis/recordedblocks"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
)

const inputInvalid = 2

type options struct {
	records, protocol, posted, matcherErrors, phase, rawPosted, tries, needs, status string
}

// Run prints the analysis of a records directory as JSON. It exits with 2, and prints no number, when the records do
// not follow a protocol that was posted before them.
func Run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("review-analysis", flag.ContinueOnError)
	flags.SetOutput(stderr)
	var from options
	flags.StringVar(&from.records, "records", "", "directory of raw records and grades")
	flags.StringVar(&from.protocol, "protocol", "", "the study protocol, eval/protocol/<id>.json")
	flags.StringVar(&from.posted, "posted", "", "JSON with url, created_at, updated_at and sha256 of the comment that states the protocol's hash")
	flags.StringVar(&from.matcherErrors, "matcher-errors", "", "JSON with wrong_match and missed_match per arm")
	flags.StringVar(&from.phase, "phase", "confirmatory", "pilot or confirmatory")
	flags.StringVar(&from.rawPosted, "raw-posted", "", "the same JSON for the comment that states the hash of the raw records")
	flags.StringVar(&from.tries, "tries", "", "the runner's list of tries, <phase>-blocks.json beside the records")
	flags.StringVar(&from.needs, "needs", "", "finding-needs.json, what it takes to find each problem")
	flags.StringVar(&from.status, "status", "", "the runner's status.json, for how the pilot used its budget")
	if flags.Parse(args) != nil {
		return inputInvalid
	}
	analysis, err := from.analyse()
	if err != nil {
		fmt.Fprintf(stderr, "coach-eval review-analysis: %v\n", err)
		return inputInvalid
	}
	if err := writeRounded(stdout, analysis); err != nil {
		fmt.Fprintf(stderr, "coach-eval review-analysis: %v\n", err)
		return inputInvalid
	}
	return 0
}

// RunRawHash prints the hash of a records directory without its grades, which is posted before anything is graded.
func RunRawHash(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("review-raw-hash", flag.ContinueOnError)
	flags.SetOutput(stderr)
	records := flags.String("records", "", "directory of raw records")
	if flags.Parse(args) != nil {
		return inputInvalid
	}
	hash, err := recordedblocks.RawHash(*records)
	if err != nil {
		fmt.Fprintf(stderr, "coach-eval review-raw-hash: %v\n", err)
		return inputInvalid
	}
	fmt.Fprintln(stdout, hash)
	return 0
}

func (from options) analyse() (Analysis, error) {
	if from.records == "" {
		return Analysis{}, errors.New("--records is required")
	}
	if from.protocol == "" {
		return Analysis{}, errors.New("--protocol is required")
	}
	if from.tries == "" {
		return Analysis{}, errors.New("--tries is required")
	}
	plan, hash, err := readProtocol(from.protocol)
	if err != nil {
		return Analysis{}, err
	}
	if err := plan.checkNeeds(from.needs); err != nil {
		return Analysis{}, err
	}
	pilot, err := readPilotBudget(from.status)
	if err != nil {
		return Analysis{}, err
	}
	matcherErrors, labels, err := readMatcherErrors(from.matcherErrors, plan.Arms)
	if err != nil {
		return Analysis{}, err
	}
	read := recordedblocks.Plan{Phase: from.phase, Arms: plan.Arms, Tasks: plan.Seeds.TasksSHA256, ProtocolSHA256: hash}
	if from.phase != "pilot" {
		if err := plan.frozen(); err != nil {
			return Analysis{}, err
		}
		if read.Pins, err = plan.pins(); err != nil {
			return Analysis{}, err
		}
	}
	if read.Posted, err = optional[recordedblocks.Posted](from.posted); err != nil {
		return Analysis{}, err
	}
	if read.RawPosted, err = optional[recordedblocks.Posted](from.rawPosted); err != nil {
		return Analysis{}, err
	}
	if read.Tries, err = readTries(from.tries); err != nil {
		return Analysis{}, err
	}
	study, err := recordedblocks.Load(from.records, read)
	if err != nil {
		return Analysis{}, err
	}
	if err := label(study.Blocks, from.needs); err != nil {
		return Analysis{}, err
	}
	return Analysis{
		SchemaVersion: "1", Phase: from.phase, Protocol: reviewrecords.Protocol{ID: plan.ID, SHA256: hash}, Posted: read.Posted, RawPosted: read.RawPosted,
		Versions: study.Versions, LeftOut: study.Left, Unfinished: study.Unfinished, Flagged: study.Flagged, Regraded: study.Regraded,
		Records:       Records{Count: study.Records, SHA256: study.RecordsSHA256, RawSHA256: study.RawSHA256, TriesSHA256: read.Tries.SHA256, HeldBack: study.HeldBack},
		PilotBudget:   pilot,
		MatcherErrors: matcherErrors, Labels: labels, Languages: analyse(study.Blocks, plan, from.phase, matcherErrors),
	}, nil
}

// readTries takes what the analysis needs from the runner's list, which says more.
func readTries(path string) (*recordedblocks.Tries, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	tries := new(recordedblocks.Tries)
	if err := json.Unmarshal(data, tries); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	tries.SHA256 = reviewrecords.SHA256(data)
	return tries, nil
}

// readPilotBudget takes one field of the runner's status, or gives nil without a path.
func readPilotBudget(path string) (*PilotBudget, error) {
	if path == "" {
		return nil, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var status struct {
		PilotBudget *PilotBudget `json:"pilot_budget"`
	}
	if err := json.Unmarshal(data, &status); err != nil || status.PilotBudget == nil {
		return nil, fmt.Errorf("%s has no pilot_budget: %v", path, err)
	}
	return status.PilotBudget, nil
}

func readProtocol(path string) (protocol, string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return protocol{}, "", err
	}
	var plan protocol
	if err := json.Unmarshal(data, &plan); err != nil {
		return protocol{}, "", fmt.Errorf("%s: %w", path, err)
	}
	return plan, reviewrecords.SHA256(data), plan.checkExperiments()
}

func readMatcherErrors(path string, arms []string) (map[string]reviewanalysis.MatcherError, *Labels, error) {
	read, err := optional[struct {
		Labels
		Arms map[string]struct {
			WrongMatch  *float64 `json:"wrong_match"`
			MissedMatch *float64 `json:"missed_match"`
		} `json:"arms"`
	}](path)
	if err != nil || read == nil {
		return nil, nil, err
	}
	if read.Labelled <= 0 || read.Disagreed < 0 || read.Disagreed > read.Labelled {
		return nil, nil, fmt.Errorf("%s: it needs labelled, the number of findings, and disagreed, how many of them the two labellers differ on", path)
	}
	errorsOf := map[string]reviewanalysis.MatcherError{}
	for arm, each := range read.Arms {
		if !slices.Contains(arms, arm) {
			return nil, nil, fmt.Errorf("%s: the protocol has no arm %s", path, arm)
		}
		if each.WrongMatch == nil || each.MissedMatch == nil {
			return nil, nil, fmt.Errorf("%s: %s needs both wrong_match and missed_match; leave the arm out when one was not measured", path, arm)
		}
		if min(*each.WrongMatch, *each.MissedMatch) < 0 || max(*each.WrongMatch, *each.MissedMatch) > 1 {
			return nil, nil, fmt.Errorf("%s: an error of %s is not a share between 0 and 1", path, arm)
		}
		errorsOf[arm] = reviewanalysis.MatcherError{WrongMatch: *each.WrongMatch, MissedMatch: *each.MissedMatch}
	}
	return errorsOf, &read.Labels, nil
}

// optional reads a JSON file, or gives nil when no path is given.
func optional[T any](path string) (*T, error) {
	if path == "" {
		return nil, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	value := new(T)
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(value); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return value, nil
}
