package evalharness

import (
	"slices"
	"strings"

	"github.com/lousy-agents/coach/eval/internal/evalmanifest"
)

// The sources a row comes from.
const (
	sourceSeeded = "seeded"
	sourcePack   = "pack"
)

// ruleTally is the rows that name one rule, across every fixture and every source, and the sources they come from.
type ruleTally struct {
	fire, mustNotFire, knownMiss, contested int
	sources                                 map[string]bool
}

type tallies map[string]*ruleTally

func (t tallies) add(rule, source string, expect evalmanifest.Expect) {
	tally := t[rule]
	if tally == nil {
		tally = &ruleTally{sources: map[string]bool{}}
		t[rule] = tally
	}
	tally.sources[source] = true
	switch expect {
	case evalmanifest.Fire:
		tally.fire++
	case evalmanifest.MustNotFire:
		tally.mustNotFire++
	case evalmanifest.KnownMiss:
		tally.knownMiss++
	case evalmanifest.Contested:
		tally.contested++
	}
}

// addSeeded counts the rows of a seeded fixture.
func (t tallies) addSeeded(fixture detectionFixture) {
	for _, row := range fixture.rows {
		t.add(row.RuleID, sourceSeeded, row.Expect)
	}
}

// sourceLabel is the sources of a rule's rows in a fixed order, or "-" for a rule no row names.
func (t ruleTally) sourceLabel() string {
	var labels []string
	for source := range t.sources {
		labels = append(labels, source)
	}
	slices.Sort(labels)
	if len(labels) == 0 {
		return "-"
	}
	return strings.Join(labels, ", ")
}
