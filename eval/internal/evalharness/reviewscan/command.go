package reviewscan

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"path/filepath"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewtasks"
)

const inputInvalid = 2

// Run prints what coach alone reports on every confirmatory task as JSON. It calls no model.
func Run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("review-scan", flag.ContinueOnError)
	flags.SetOutput(stderr)
	tasks := flags.String("tasks", "", "directory with one directory of tasks per language")
	coach := flags.String("coach", "", "the pinned coach binary")
	protocolPath := flags.String("protocol", "", "the study protocol, or its draft")
	nodeModules := flags.String("node-modules", "", "node_modules with the pinned TypeScript, copied into every TypeScript task")
	reports := flags.String("reports", "", "directory for what coach printed, one file per task and version")
	draft := flags.Bool("draft", false, "scan every confirmatory task for a protocol that is not frozen")
	if flags.Parse(args) != nil {
		return inputInvalid
	}
	scan, err := scanAll(*tasks, *coach, *protocolPath, *nodeModules, *reports, *draft)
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

func scanAll(root, coach, protocolPath, nodeModules, reports string, draft bool) (Scan, error) {
	if coach == "" {
		return Scan{}, errors.New("--coach is required")
	}
	plan, err := readProtocol(protocolPath, draft)
	if err != nil {
		return Scan{}, err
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
	if len(all) == 0 {
		return Scan{}, fmt.Errorf("%s has no tasks", root)
	}
	tasks, err := plan.chosen(context.Background(), all)
	if err != nil {
		return Scan{}, err
	}
	if err := plan.compiler(nodeModules, tasks); err != nil {
		return Scan{}, err
	}
	scan := Scan{
		SchemaVersion: "1", ProtocolStatus: plan.Status, TypeScript: plan.Pins.TypeScript, Languages: map[string]Language{},
		Coach: Coach{Version: plan.Pins.Coach.Version, Commit: plan.Pins.Coach.Commit, BinarySHA256: hash},
	}
	with := scanner{coach: coach, nodeModules: nodeModules, reports: reports, rules: plan.Matching}
	for _, task := range tasks {
		scanned, err := with.scan(context.Background(), task)
		if err != nil {
			return Scan{}, fmt.Errorf("%s: %w", task.ID, err)
		}
		language := scan.Languages[task.Language]
		language.Tasks = append(language.Tasks, scanned)
		scan.Languages[task.Language] = language
	}
	return scan, nil
}
