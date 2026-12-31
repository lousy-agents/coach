package render

import (
	"fmt"
	"strings"

	"github.com/lousy-agents/coach/internal/codesignalcli/shellword"
	"github.com/lousy-agents/coach/internal/policyproposal"
)

func writeUnproposedText(out *strings.Builder, outcome policyproposal.Outcome) {
	writePairsText(out, outcome.Unrelated, "with no direct dependency found between them")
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
