package render

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/lousy-agents/coach/internal/codesignalcli/shellword"
	"github.com/lousy-agents/coach/internal/policyproposal"
)

func writeRulesText(out *strings.Builder, rules []policyproposal.Rule) {
	fmt.Fprintf(out, "Proposed: %d import %s. Each records a direction your imports already follow.\n", len(rules), plural(len(rules), "rule", "rules"))
	writeCompilerEnforcedText(out, rules)
	// The chain of a rule runs from the unit it may not import to the unit it protects.
	protected := map[string][]policyproposal.Rule{}
	for _, rule := range rules {
		unit := rule.Chain[len(rule.Chain)-1]
		protected[unit] = append(protected[unit], rule)
	}
	units := slices.SortedFunc(maps.Keys(protected), func(a, b string) int {
		return cmp.Or(cmp.Compare(len(protected[b]), len(protected[a])), cmp.Compare(a, b))
	})
	for _, unit := range units {
		writeProtectedUnit(out, unit, protected[unit])
	}
}

func writeProtectedUnit(out *strings.Builder, unit string, rules []policyproposal.Rule) {
	slices.SortFunc(rules, func(a, b policyproposal.Rule) int { return cmp.Compare(a.Chain[0], b.Chain[0]) })
	fmt.Fprintf(out, "  %s must not import:\n", shellword.Display(unit))
	for _, rule := range rules {
		weak := ""
		if rule.Weak {
			weak = " Weak: one import."
		}
		fmt.Fprintf(out, "    %-18s  %s.%s\n", shellword.Display(rule.Chain[0]), shellword.Display(strings.Join(rule.Chain, " -> ")), weak)
	}
}

func writeCompilerEnforcedText(out *strings.Builder, rules []policyproposal.Rule) {
	enforced := 0
	for _, rule := range rules {
		if rule.CompilerEnforced {
			enforced++
		}
	}
	if enforced == 0 {
		return
	}
	share := fmt.Sprintf("All %d are", enforced)
	if enforced < len(rules) {
		share = fmt.Sprintf("%d of %d are", enforced, len(rules))
	}
	fmt.Fprintf(out, "%s imports the Go compiler already rejects today, so adopting them adds no check\nuntil the current imports change.\n", share)
}

func writeUnproposedText(out *strings.Builder, outcome policyproposal.Outcome) {
	writePairsText(out, outcome.Unrelated, "that do not depend on each other")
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

func plural(count int, one, many string) string {
	if count == 1 {
		return one
	}
	return many
}
