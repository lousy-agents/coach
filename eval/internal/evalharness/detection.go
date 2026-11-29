package evalharness

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/lousy-agents/coach/eval/internal/evalgen"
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
	fixtures, err := loadDetectionFixtures(options.fixtures, options.repo)
	if err != nil {
		return detectionTable{}, nil, "", unusable("%v", err)
	}
	tools, err := detectionTypeScriptTools(fixtures)
	if err != nil {
		return detectionTable{}, nil, "", unusable("%v", err)
	}
	version, err := coachVersion(options.coach)
	if err != nil {
		return detectionTable{}, nil, "", unusable("%v", err)
	}
	table, failures, err := scanDetection(options.coach, version, fixtures, tools)
	return table, failures, options.format, err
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

func scanDetection(coach, version string, fixtures []detectionFixture, tools *evalgen.TypeScriptTools) (detectionTable, []string, error) {
	table := detectionTable{
		Coach:    detectionCoachInfo{Version: version, Configuration: detectionConfiguration{Policy: policyPath, Scan: strings.Join(detectionScanArguments(""), " ")}},
		Fixtures: []detectionFixtureReport{},
	}
	var violations []violation
	var failures []string
	for _, fixture := range fixtures {
		run, err := runFixture(coach, fixture, tools)
		if err != nil {
			return detectionTable{}, nil, err
		}
		found := fixture.violations(run.base, run.mutated)
		table.add(fixture, run, found)
		violations = append(violations, found...)
		for _, one := range found {
			failures = append(failures, fmt.Sprintf("fixture %s: %s", fixture.id, one.text))
		}
	}
	table.Rules = ruleReports(fixtures, violations)
	table.summarise()
	return table, failures, nil
}

// detectionTypeScriptTools finds the pinned compiler when a fixture is TypeScript, and refuses, naming that fixture,
// when it is not there: a TypeScript fixture that went unscanned would read as one that passed.
func detectionTypeScriptTools(fixtures []detectionFixture) (*evalgen.TypeScriptTools, error) {
	for _, fixture := range fixtures {
		if !fixture.typeScript() {
			continue
		}
		tools, err := evalgen.ResolveTypeScriptTools(".")
		if err != nil {
			return nil, fmt.Errorf("fixture %s is TypeScript, which is scanned with the pinned compiler (set EVAL_TSC, or run mise run js-install): %v", fixture.id, err)
		}
		return &tools, nil
	}
	return nil, nil
}
