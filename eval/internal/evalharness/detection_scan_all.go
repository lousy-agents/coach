package evalharness

import (
	"fmt"
	"strings"

	"github.com/lousy-agents/coach/eval/internal/evalgen"
)

// detectionInput is the rows of a run: the cached seeded fixtures, and the fixtures of the hand-authored packs.
type detectionInput struct {
	seeded []detectionFixture
	packs  []antipattern
	// skipped is the number of cache entries of another kind that were left alone.
	skipped int
}

func (i detectionInput) empty() bool { return len(i.seeded) == 0 && len(i.packs) == 0 }

func scanDetection(coach, version string, input detectionInput, tools *evalgen.TypeScriptTools) (detectionTable, []string, error) {
	table := detectionTable{
		Coach:               detectionCoachInfo{Version: version, Configuration: detectionConfiguration{Policy: policyPath, Scan: strings.Join(detectionScanArguments(""), " ")}},
		Fixtures:            []detectionFixtureReport{},
		WithoutRule:         []noRuleEntry{},
		SkippedCacheEntries: input.skipped,
	}
	rows := tallies{}
	violations, failures, err := scanSeeded(&table, rows, coach, input.seeded, tools)
	if err != nil {
		return detectionTable{}, nil, err
	}
	packViolations, packFailures, err := scanPacks(&table, rows, coach, input.packs, tools)
	if err != nil {
		return detectionTable{}, nil, err
	}
	table.Rules = ruleReports(rows, append(violations, packViolations...))
	table.summarise()
	return table, append(failures, packFailures...), nil
}

func scanSeeded(table *detectionTable, rows tallies, coach string, fixtures []detectionFixture, tools *evalgen.TypeScriptTools) ([]violation, []string, error) {
	var violations []violation
	var failures []string
	for _, fixture := range fixtures {
		run, err := runFixture(coach, fixture, tools)
		if err != nil {
			return nil, nil, err
		}
		found := fixture.violations(run.base, run.mutated)
		table.add(fixture, run, found)
		rows.addSeeded(fixture)
		violations = append(violations, found...)
		for _, one := range found {
			failures = append(failures, fmt.Sprintf("fixture %s: %s", fixture.id, one.text))
		}
	}
	return violations, failures, nil
}

func scanPacks(table *detectionTable, rows tallies, coach string, fixtures []antipattern, tools *evalgen.TypeScriptTools) ([]violation, []string, error) {
	if len(fixtures) == 0 {
		return nil, nil, nil
	}
	packTable, err := scanPack(coach, fixtures, tools)
	if err != nil {
		return nil, nil, err
	}
	var violations []violation
	for i, report := range packTable.Fixtures {
		table.addPack(packFixtureReport(fixtures[i], report), fixtures[i].Status == statusCovered)
		table.listWithoutRule(fixtures[i])
		rows.addPack(fixtures[i])
		violations = append(violations, packViolations(fixtures[i], report)...)
	}
	return violations, packTable.failures(), nil
}
