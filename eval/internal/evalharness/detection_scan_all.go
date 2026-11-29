package evalharness

import (
	"fmt"
	"strings"

	"github.com/lousy-agents/coach/eval/internal/evalgen"
)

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
