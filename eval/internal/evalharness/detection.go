package evalharness

import (
	"encoding/json"
	"fmt"
	"io"
)

// Detection commits the base and the mutated tree of every cached fixture to a repository of its own, scans each with
// coach, and prints, as JSON, how each of the twelve rules of the CLI contract did against the rows of the fixtures that
// name it, with coach's version and the configuration it was run with (design sections 6, 8 and 10). It exits 1 when a
// rule's rows do not match, 2 when its input is unusable and 3 when coach fails.
func Detection(args []string, stdout, stderr io.Writer) int {
	table, failures, format, err := detect(args, stderr)
	if err != nil {
		fmt.Fprintf(stderr, "coach-eval detection: %v\n", err)
		return detectionExitCode(err)
	}
	for _, line := range failures {
		fmt.Fprintln(stderr, line)
	}
	printDetection(stdout, table, format)
	if table.Summary.Fail > 0 {
		return DetectionMismatch
	}
	return DetectionOK
}

func detect(args []string, stderr io.Writer) (detectionTable, []string, string, error) {
	options, err := parseDetectionOptions(args, stderr)
	if err != nil {
		return detectionTable{}, nil, "", unusable("%v", err)
	}
	input, err := loadDetectionInput(options)
	if err != nil {
		return detectionTable{}, nil, "", unusable("%v", err)
	}
	tools, err := detectionTypeScriptTools(input)
	if err != nil {
		return detectionTable{}, nil, "", unusable("%v", err)
	}
	version, err := coachVersion(options.coach)
	if err != nil {
		return detectionTable{}, nil, "", unusable("%v", err)
	}
	table, failures, err := scanDetection(options.coach, version, input, tools)
	return table, failures, options.format, err
}

// loadDetectionInput reads the cached seeded fixtures and the packs. A run with neither has no row to judge.
func loadDetectionInput(options detectionOptions) (detectionInput, error) {
	var input detectionInput
	var err error
	if input.seeded, input.skipped, err = loadDetectionFixtures(options.fixtures, options.repo, options.fixturesGiven); err != nil {
		return input, err
	}
	if input.packs, err = loadPackFixtures(options.packs, options.repo); err != nil {
		return input, err
	}
	if input.empty() {
		return input, fmt.Errorf("no fixture under %s and no pack fixture", options.fixtures)
	}
	return input, nil
}

// printDetection writes the table in the format asked for.
func printDetection(stdout io.Writer, table detectionTable, format string) {
	if format == "markdown" {
		fmt.Fprint(stdout, table.markdown())
		return
	}
	encoded, _ := json.MarshalIndent(table, "", "  ")
	fmt.Fprintf(stdout, "%s\n", encoded)
}
