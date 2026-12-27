package claudefront_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/lousy-agents/coach/pkg/doctor/internal/claudefront"
)

func patternsOf(t *testing.T, block string) []string {
	t.Helper()
	keys, err := claudefront.Read([]byte(block), always)
	if err != nil {
		t.Fatalf("%.80q: got error %v", block, err)
	}
	var patterns []string
	keys.Patterns(always, func(pattern claudefront.Pattern) { patterns = append(patterns, pattern.Text) })
	return patterns
}

func choices(n int) string { return "{" + strings.Repeat("a,", n-1) + "a}" }

func TestPatternsWritesBracesOutUpToALimitForTheWholeRule(t *testing.T) {
	long := strings.Repeat("p", 16382)
	for _, row := range []struct {
		name, paths string
		want        int
	}{
		{"as many as it may", choices(1000), 1000},
		{"one more", choices(1001), 1},
		{"patterns with no braces, which do not count", "b,c,d," + choices(1000), 1003},
		{"two that share the limit", choices(600) + "," + choices(400), 1000},
		{"two that pass it, the second as it is", choices(600) + "," + choices(401), 601},
		{"three, with the second as it is", choices(600) + "," + choices(500) + "," + choices(400), 1001},
		{"braces beside braces", choices(25) + choices(40), 1000},
		{"braces beside braces, one more", choices(7) + choices(143), 1},
		{"braces in braces, one more", "{" + choices(500) + "," + choices(501) + "}", 1},
		{"braces in braces", "{" + choices(500) + "," + choices(500) + "}", 1000},
		{"as many characters as it may", long + choices(16), 16},
		{"one character more", long + "{aa" + strings.Repeat(",a", 15) + "}", 1},
		{"characters that two share", long + choices(9) + "," + long + choices(8), 10},
		{"braces with nothing in them, which keep what follows from being written out", "{a,{}}" + choices(600), 601},
		{"braces with nothing in them last", choices(3) + "{}", 3},
	} {
		if got := patternsOf(t, `paths: "`+row.paths+"\"\n"); len(got) != row.want {
			t.Errorf("%s: got %d patterns, want %d", row.name, len(got), row.want)
		}
	}
}

func TestPatternsKeepsDoubleStarBesideOthers(t *testing.T) {
	for paths, want := range map[string][]string{"a,**": {"a", "**"}, "**,a": {"**", "a"}, "**,**/**": nil} {
		if got := patternsOf(t, `paths: "`+paths+"\"\n"); !slices.Equal(got, want) {
			t.Errorf("%s: got %q, want %q", paths, got, want)
		}
	}
}

func TestPatternsCostsLittleForManyThatPassTheLimit(t *testing.T) {
	keys, err := claudefront.Read([]byte(`paths: "`+strings.Repeat(strings.Repeat("{a,b}", 12)+",", 900)+"\"\n"), always)
	if err != nil {
		t.Fatal(err)
	}
	ticks := 0

	keys.Patterns(func() bool { ticks++; return true }, func(claudefront.Pattern) {})

	if ticks > 4*900+10 {
		t.Errorf("got %d ticks for 900 patterns", ticks)
	}
}

func TestPatternsStopsWhenAskedTo(t *testing.T) {
	keys, err := claudefront.Read([]byte("paths: [\"{a,b}{c,d}\", e]\n"), always)
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	keys.Patterns(func() bool { return false }, func(claudefront.Pattern) { count++ })
	if count > 1 {
		t.Errorf("got %d patterns after tick said stop", count)
	}
}
