package doctor_test

import (
	"path"
	"slices"
)

// orderedReading goes through the files as Claude Code does, in the plainest way.
type orderedReading struct {
	tree ruleOrderTree
	hops map[string]int
	met  map[string]bool
}

// session reads the memory files of folder, which knows of nothing read before.
func (r *orderedReading) session(folder string, less func(a, b string) int) {
	r.met = map[string]bool{}
	for _, name := range r.tree.memoryFiles(folder, less) {
		if _, there := r.tree[name]; there {
			r.read(name, 0)
		}
	}
}

func (r *orderedReading) read(name string, hop int) {
	if r.met[name] {
		return
	}
	r.met[name] = true
	if known, found := r.hops[name]; !found || hop < known {
		r.hops[name] = hop
	}
	for _, target := range r.tree[name] {
		if _, there := r.tree[target]; there && hop < 4 {
			r.read(target, hop+1)
		}
	}
}

// memoryFiles returns the files of folder in the order that Claude Code takes them.
func (t ruleOrderTree) memoryFiles(folder string, less func(a, b string) int) []string {
	rules := []string{}
	for name := range t {
		if path.Dir(name) == path.Join(folder, ".claude/rules") {
			rules = append(rules, name)
		}
	}
	slices.SortFunc(rules, less)
	first, last := path.Join(folder, "CLAUDE.md"), path.Join(folder, "CLAUDE.local.md")
	if folder == "." {
		return slices.Concat([]string{first}, rules, []string{last})
	}
	return slices.Concat([]string{first, last}, rules)
}
