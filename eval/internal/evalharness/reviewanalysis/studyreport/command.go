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
	records, protocol, posted, matcherErrors, phase, rawSHA256 string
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
	flags.StringVar(&from.rawSHA256, "raw-sha256", "", "the hash of the raw records that was posted when the last run ended")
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

func (from options) analyse() (Analysis, error) {
	if from.records == "" {
		return Analysis{}, errors.New("--records is required")
	}
	if from.protocol == "" {
		return Analysis{}, errors.New("--protocol is required")
	}
	plan, hash, err := readProtocol(from.protocol)
	if err != nil {
		return Analysis{}, err
	}
	matcherErrors, err := readMatcherErrors(from.matcherErrors, plan.Arms)
	if err != nil {
		return Analysis{}, err
	}
	read := recordedblocks.Plan{Phase: from.phase, Arms: plan.Arms, Tasks: plan.Seeds.TasksSHA256, ProtocolSHA256: hash, RawSHA256: from.rawSHA256}
	if from.phase == "pilot" {
		plan.Sample.TasksPerLanguage = plan.Pilot.TasksPerLanguage
	} else {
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
	study, err := recordedblocks.Load(from.records, read)
	if err != nil {
		return Analysis{}, err
	}
	return Analysis{
		SchemaVersion: "1", Phase: from.phase, Protocol: reviewrecords.Protocol{ID: plan.ID, SHA256: hash}, Posted: read.Posted,
		Versions: study.Versions, LeftOut: study.Left, Unfinished: study.Unfinished, Flagged: study.Flagged,
		Records:       Records{Count: study.Records, SHA256: study.RecordsSHA256, RawSHA256: study.RawSHA256, HeldBack: study.HeldBack},
		MatcherErrors: matcherErrors, Languages: analyse(study.Blocks, plan, matcherErrors),
	}, nil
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

func readMatcherErrors(path string, arms []string) (map[string]reviewanalysis.MatcherError, error) {
	read, err := optional[map[string]reviewanalysis.MatcherError](path)
	if err != nil || read == nil {
		return nil, err
	}
	for arm, each := range *read {
		if !slices.Contains(arms, arm) {
			return nil, fmt.Errorf("%s: the protocol has no arm %s", path, arm)
		}
		if min(each.WrongMatch, each.MissedMatch) < 0 || max(each.WrongMatch, each.MissedMatch) > 1 {
			return nil, fmt.Errorf("%s: an error of %s is not a share between 0 and 1", path, arm)
		}
	}
	return *read, nil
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
