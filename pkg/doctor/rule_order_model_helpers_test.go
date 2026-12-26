package doctor_test

import (
	"strings"
	"testing/fstest"
)

// ruleOrderTree is a small repository of files that import each other, by path, each with the files it names in order. A
// name with no entry is a file that is missing.
type ruleOrderTree map[string][]string

func (t ruleOrderTree) files() fstest.MapFS {
	tree := fstest.MapFS{}
	for name, targets := range t {
		text := "Text.\n"
		for _, target := range targets {
			text += "@" + strings.Repeat("../", strings.Count(name, "/")) + "./" + target + "\n"
		}
		tree[name] = file(text)
	}
	return tree
}

// blocked returns what blocks when the rules of each folder load in the order that less gives: each import that is too deep
// whose file nothing else loads, and each of a missing file that is not too deep.
func (t ruleOrderTree) blocked(folders []string, less func(a, b string) int) []string {
	reading := orderedReading{tree: t, hops: map[string]int{}}
	for _, folder := range folders {
		reading.session(folder, less)
	}
	found := []string{}
	for name, hop := range reading.hops {
		for _, target := range t[name] {
			_, there := t[target]
			_, loaded := reading.hops[target]
			switch {
			case hop == 4 && !loaded:
				found = append(found, "too deep: "+name+" "+target)
			case hop < 4 && !there:
				found = append(found, "missing: "+name+" "+target)
			}
		}
	}
	return sorted(found)
}
