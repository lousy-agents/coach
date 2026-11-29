package main_test

import (
	"os"
	"path/filepath"

	. "github.com/onsi/gomega"
)

func copyDirectory(from, to string) {
	ExpectWithOffset(1, filepath.WalkDir(from, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(from, path)
		target := filepath.Join(to, rel)
		if entry.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		content, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		return os.WriteFile(target, content, 0o644)
	})).To(Succeed())
}

// coveredFixtureIDs are the fixtures a table reports as covered, each of which must pass on both variants.
func coveredFixtureIDs(table antipatternTable) map[string]bool {
	covered := map[string]bool{}
	for _, fixture := range table.Fixtures {
		if fixture.Status == "covered" {
			covered[fixture.ID] = true
			expectVariantsPass(fixture)
		}
	}
	return covered
}

// expectVariantsPass requires every variant a fixture has to have passed.
func expectVariantsPass(fixture fixtureOutcome) {
	for _, variant := range fixture.variants() {
		ExpectWithOffset(2, variant.Result).To(Equal("pass"), fixture.ID)
	}
}

// expectCoverageComplete requires every variant a fixture has to have been scanned with complete coverage.
func expectCoverageComplete(fixture fixtureOutcome) {
	for _, variant := range fixture.variants() {
		ExpectWithOffset(2, variant.CoverageComplete).To(BeTrue(), fixture.ID)
	}
}

// expectKnownMissesSilent requires every not_covered fixture to be one Coach is still silent on, with a reason to promote it if not.
func expectKnownMissesSilent(table antipatternTable) {
	for _, fixture := range table.Fixtures {
		if fixture.Status != "not_covered" {
			continue
		}
		ExpectWithOffset(1, fixture.Bad.Result).To(Equal(missResultOf(fixture.ID)), fixture.ID+": Coach is silent on its bad variant today; if it is not, promote the fixture")
		ExpectWithOffset(1, fixture.Good.Result).To(Equal("miss"), fixture.ID)
	}
}

// missResultOf is a known miss's expected result on its bad variant: a miss, except where the fixture declares the scan incomplete.
func missResultOf(id string) string {
	if id == "bypass-without-required-layer" {
		return "incomplete"
	}
	return "miss"
}
