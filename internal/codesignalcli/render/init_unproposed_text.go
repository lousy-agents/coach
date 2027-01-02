package render

import (
	"fmt"
	"strings"

	"github.com/lousy-agents/coach/internal/codesignalcli/shellword"
	"github.com/lousy-agents/coach/internal/policyproposal"
)

func writeUnproposedText(out *strings.Builder, outcome policyproposal.Outcome) {
	writePairsText(out, outcome.Unrelated, "with no direct dependency found between them")
	writePairsText(out, outcome.NotFollowed, "where an import between them was, or may have been, not followed")
	if len(outcome.UntracedImports) > 0 {
		fmt.Fprintf(out, "Not traced to a file or a dependency: %s.\n", named(outcome.UntracedImports))
	}
	writePairsText(out, outcome.Cycles, "that import each other in a cycle")
}

func writePairsText(out *strings.Builder, pairs policyproposal.Pairs, kind string) {
	if pairs.Count == 0 {
		return
	}
	named := make([]string, len(pairs.Sample))
	for i, pair := range pairs.Sample {
		named[i] = shellword.Display(pair[0]) + " and " + shellword.Display(pair[1])
	}
	more := ""
	if rest := pairs.Count - len(pairs.Sample); rest > 0 {
		more = fmt.Sprintf(", and %d more", rest)
	}
	fmt.Fprintf(out, "No rule for %d %s %s: %s%s.\n", pairs.Count, plural(pairs.Count, "pair", "pairs"), kind, strings.Join(named, ", "), more)
}

const namedImports = 5

// named is the first few of the specifiers, and how many more there are.
func named(specifiers []string) string {
	shown := specifiers[:min(len(specifiers), namedImports)]
	safe := make([]string, len(shown))
	for i, specifier := range shown {
		safe[i] = shellword.Display(specifier)
	}
	if rest := len(specifiers) - len(shown); rest > 0 {
		return fmt.Sprintf("%s, and %d more", strings.Join(safe, ", "), rest)
	}
	return strings.Join(safe, ", ")
}
