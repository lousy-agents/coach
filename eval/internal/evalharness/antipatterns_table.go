package evalharness

import "github.com/lousy-agents/coach/eval/internal/evalgen"

func scanAntipatterns(coach string, fixtures []antipattern, tools *evalgen.TypeScriptTools) (antipatternTable, error) {
	table := antipatternTable{Fixtures: []fixtureReport{}, Summary: antipatternSummary{NotCovered: []string{}, Incomplete: []string{}}}
	for _, fixture := range fixtures {
		report, err := scanFixture(coach, fixture, validityOf(fixture, tools))
		if err != nil {
			return antipatternTable{}, err
		}
		table.add(report)
	}
	return table, nil
}

func scanFixture(coach string, fixture antipattern, valid validity) (fixtureReport, error) {
	if fixture.isFire() {
		return scanFireFixture(coach, fixture, valid)
	}
	bad, err := scanVariant(coach, fixture.dir, joinVariant(fixture.dir, "bad"), valid)
	if err != nil {
		return fixtureReport{}, err
	}
	good, err := scanVariant(coach, fixture.dir, joinVariant(fixture.dir, "good"), valid)
	if err != nil {
		return fixtureReport{}, err
	}
	badReport, goodReport := judge(fixture.Status, fixture.Expect.Bad, bad, fixture.ExpectIncomplete), judge(fixture.Status, fixture.Expect.Good, good, false)
	return fixtureReport{
		ID: fixture.ID, Name: fixture.Name, Source: fixture.Source, Seed: fixture.Seed, Status: fixture.Status,
		Bad: &badReport, Good: &goodReport,
	}, nil
}

func scanFireFixture(coach string, fixture antipattern, valid validity) (fixtureReport, error) {
	scan, err := scanVariant(coach, fixture.dir, joinVariant(fixture.dir, "fire"), valid)
	if err != nil {
		return fixtureReport{}, err
	}
	fire := judge(fixture.Status, fixture.Expect.Fire, scan, fixture.ExpectIncomplete)
	return fixtureReport{ID: fixture.ID, Name: fixture.Name, Source: fixture.Source, Seed: fixture.Seed, Status: fixture.Status, Fire: &fire}, nil
}

func joinVariant(dir, variant string) string { return dir + "/" + variant }
