package doctor_test

import (
	"cmp"
	"fmt"
	"maps"
	"math/rand/v2"
	"slices"
)

// randomRuleOrderTree returns a tree with two to four rules at the root, or in a package, and other files in chains long
// enough to pass the fourth level.
func randomRuleOrderTree(random *rand.Rand) ruleOrderTree {
	tree := ruleOrderTree{}
	names := []string{"gone.md"}
	for i := range 5 + random.IntN(4) {
		names = append(names, fmt.Sprintf("d%d.md", i))
	}
	pick := func(most int) []string {
		targets := []string{}
		for range random.IntN(most + 1) {
			targets = append(targets, names[random.IntN(len(names))])
		}
		return slices.Compact(targets)
	}
	for i, name := range names[1:] {
		tree[name] = pick(1)
		if i+2 < len(names) && random.IntN(4) > 0 {
			tree[name] = append(tree[name], names[i+2])
		}
	}
	for i := range 2 + random.IntN(3) {
		folder := []string{"", "", "p/"}[random.IntN(3)]
		tree[fmt.Sprintf("%s.claude/rules/r%d.md", folder, i)] = append(pick(1), names[1+random.IntN(len(names)-1)])
	}
	for _, name := range []string{"CLAUDE.md", "CLAUDE.local.md", "p/CLAUDE.md", "p/CLAUDE.local.md"} {
		if random.IntN(3) == 0 {
			tree[name] = pick(2)
		}
	}
	return tree
}

// ruleOrders returns every order of four rules, as what compares two of their paths.
func ruleOrders() []func(a, b string) int {
	orders := []func(a, b string) int{}
	for i := range 4 * 4 * 4 * 4 {
		rank := map[byte]int{'0': i % 4, '1': i / 4 % 4, '2': i / 16 % 4, '3': i / 64}
		if len(slices.Compact(slices.Sorted(maps.Values(rank)))) < 4 {
			continue
		}
		orders = append(orders, func(a, b string) int { return cmp.Compare(rank[a[len(a)-4]], rank[b[len(b)-4]]) })
	}
	return orders
}
