package studyreport

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewanalysis"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewanalysis/recordedblocks"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
)

const inputInvalid = 2

type protocol struct {
	Status      string   `json:"status"`
	ID          string   `json:"protocol_id"`
	Arms        []string `json:"arms"`
	Experiments map[string]struct {
		Language   string `json:"language"`
		Treatment  string `json:"treatment"`
		Comparator string `json:"comparator"`
	} `json:"experiments"`
	Sample struct {
		TasksPerLanguage int `json:"tasks_per_language"`
	} `json:"sample"`
	Pilot struct {
		TasksPerLanguage int `json:"tasks_per_language"`
	} `json:"pilot"`
}

type posted struct {
	URL string `json:"url"`
	recordedblocks.Posted
}

type options struct {
	records, protocol, posted, matcherErrors, phase string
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
	if flags.Parse(args) != nil {
		return inputInvalid
	}
	analysis, err := from.analyse()
	if err != nil {
		fmt.Fprintf(stderr, "coach-eval review-analysis: %v\n", err)
		return inputInvalid
	}
	encoder := json.NewEncoder(stdout)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(analysis); err != nil {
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
	data, err := os.ReadFile(from.protocol)
	if err != nil {
		return Analysis{}, err
	}
	var plan protocol
	if err := json.Unmarshal(data, &plan); err != nil {
		return Analysis{}, fmt.Errorf("%s: %w", from.protocol, err)
	}
	if from.phase == "pilot" {
		plan.Sample.TasksPerLanguage = plan.Pilot.TasksPerLanguage
	} else if plan.Status != "frozen" {
		return Analysis{}, errors.New("the protocol is not frozen")
	}
	comment, err := optional[posted](from.posted)
	if err != nil {
		return Analysis{}, err
	}
	matcherErrors, err := optional[map[string]reviewanalysis.MatcherError](from.matcherErrors)
	if err != nil {
		return Analysis{}, err
	}
	hash := reviewrecords.SHA256(data)
	read := recordedblocks.Plan{Phase: from.phase, Arms: plan.Arms, ProtocolSHA256: hash}
	if comment != nil {
		read.Posted = &comment.Posted
	}
	study, err := recordedblocks.Load(from.records, read)
	if err != nil {
		return Analysis{}, err
	}
	analysis := Analysis{
		SchemaVersion: "1", Phase: from.phase, Protocol: reviewrecords.Protocol{ID: plan.ID, SHA256: hash}, Posted: comment,
		Versions: study.Versions, Records: Records{Count: study.Records, SHA256: study.RecordsSHA256, HeldBack: study.HeldBack}, LeftOut: study.Left,
	}
	if matcherErrors != nil {
		analysis.MatcherErrors = *matcherErrors
	}
	analysis.Languages = analyse(study.Blocks, plan, analysis.MatcherErrors)
	return analysis, nil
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
	if err := json.Unmarshal(data, value); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return value, nil
}
