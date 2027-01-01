package reviewscan

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/lousy-agents/coach/eval/internal/evalgrade/findingmatch"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewtasks"
)

const inputInvalid = 2

type protocol struct {
	Pins struct {
		Coach struct {
			Version      string             `json:"version"`
			Commit       string             `json:"commit"`
			BinarySHA256 map[string]*string `json:"binary_sha256"`
		} `json:"coach"`
		TypeScript string `json:"typescript"`
	} `json:"pins"`
	Matching findingmatch.Rules `json:"matching"`
}

// Run prints what coach alone reports on every confirmatory task as JSON. It calls no model.
func Run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("review-scan", flag.ContinueOnError)
	flags.SetOutput(stderr)
	tasks := flags.String("tasks", "", "directory with one directory of tasks per language")
	coach := flags.String("coach", "", "the pinned coach binary")
	protocolPath := flags.String("protocol", "", "the study protocol, or its draft")
	nodeModules := flags.String("node-modules", "", "node_modules with the pinned TypeScript, copied into every TypeScript task")
	if flags.Parse(args) != nil {
		return inputInvalid
	}
	scan, err := scanAll(*tasks, *coach, *protocolPath, *nodeModules)
	if err != nil {
		fmt.Fprintf(stderr, "coach-eval review-scan: %v\n", err)
		return inputInvalid
	}
	encoder := json.NewEncoder(stdout)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(scan); err != nil {
		fmt.Fprintf(stderr, "coach-eval review-scan: %v\n", err)
		return inputInvalid
	}
	return 0
}

func scanAll(root, coach, protocolPath, nodeModules string) (Scan, error) {
	if coach == "" {
		return Scan{}, errors.New("--coach is required")
	}
	data, err := os.ReadFile(protocolPath)
	if err != nil {
		return Scan{}, err
	}
	var plan protocol
	if err := json.Unmarshal(data, &plan); err != nil {
		return Scan{}, fmt.Errorf("%s: %w", protocolPath, err)
	}
	if coach, err = filepath.Abs(coach); err != nil {
		return Scan{}, err
	}
	hash, err := plan.pinned(coach)
	if err != nil {
		return Scan{}, err
	}
	all, err := reviewtasks.LoadAll(root)
	if err != nil {
		return Scan{}, err
	}
	scan := Scan{
		SchemaVersion: "1", TypeScript: plan.Pins.TypeScript, Languages: map[string]Language{},
		Coach: Coach{Version: plan.Pins.Coach.Version, Commit: plan.Pins.Coach.Commit, BinarySHA256: hash},
	}
	with := scanner{coach: coach, nodeModules: nodeModules, rules: plan.Matching}
	for _, task := range all {
		if task.Phase != "confirmatory" {
			continue
		}
		scanned, err := with.scan(context.Background(), task)
		if err != nil {
			return Scan{}, fmt.Errorf("%s: %w", task.ID, err)
		}
		language := scan.Languages[task.Language]
		language.Tasks = append(language.Tasks, scanned)
		scan.Languages[task.Language] = language
	}
	if len(scan.Languages) == 0 {
		return Scan{}, fmt.Errorf("%s has no tasks", root)
	}
	return scan, nil
}

// pinned gives the binary's hash. It compares the hash only with pins that are filled in, because a draft has none.
func (p protocol) pinned(coach string) (string, error) {
	data, err := os.ReadFile(coach)
	if err != nil {
		return "", err
	}
	hash, open := reviewrecords.SHA256(data), true
	for _, pin := range p.Pins.Coach.BinarySHA256 {
		if pin == nil {
			continue
		}
		if *pin == hash {
			return hash, nil
		}
		open = false
	}
	if !open {
		return "", fmt.Errorf("%s is not the binary that the protocol pins", coach)
	}
	return hash, nil
}
