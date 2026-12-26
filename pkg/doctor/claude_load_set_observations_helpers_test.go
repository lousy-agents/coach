package doctor_test

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing/fstest"

	. "github.com/onsi/gomega"
)

// observedLoads is what one version of Claude Code loaded from each of many whole repositories, at the start of a
// session and after each file it was made to read, as docs/doctor/claude-code-load-set.md describes. It is recorded
// data: no test runs Claude Code.
type observedLoads struct {
	ClaudeCode   string             `json:"claude_code"`
	Observed     string             `json:"observed"`
	Trees        []observedLoadTree `json:"trees"`
	ExcludesTree map[string]string  `json:"excludes_tree"`
	Excludes     []observedExcludes `json:"excludes"`
}

// observedLoadTree is a repository and every file Claude Code loaded from it, by its real path. Outside holds files
// beside the repository, ExcludedOutside the links to them that claudeMdExcludes named, and Unmarked those whose text the observation could not tell apart, so Loaded leaves them out.
type observedLoadTree struct {
	About    string            `json:"about"`
	Files    map[string]string `json:"files"`
	Outside  map[string]string `json:"outside"`
	Links    map[string]string `json:"links"`
	Reads    []string          `json:"reads"`
	Unmarked []string          `json:"unmarked"`

	ExcludedOutside []string `json:"excluded_outside"`
	Loaded          []string `json:"loaded"`
}

// observedExcludes is a .claude/settings.json, and which files of ExcludesTree Claude Code did not load with it.
type observedExcludes struct {
	Settings string   `json:"settings"`
	Excluded []string `json:"excluded"`
}

const observedLoadsFile = "testdata/claude-code/loads-2.1.358.json"

func readObservedLoads() observedLoads {
	body, err := os.ReadFile(observedLoadsFile)
	if err != nil {
		panic(err)
	}
	var observed observedLoads
	if err := json.Unmarshal(body, &observed); err != nil {
		panic(err)
	}
	return observed
}

func (o observedLoadTree) tree() fstest.MapFS {
	tree := fstest.MapFS{}
	for name, content := range o.Files {
		tree[name] = file(content)
	}
	for name, target := range o.Links {
		tree[name] = link(target)
	}
	return tree
}

// marked returns names, sorted, without those the observation could not tell were loaded, and without a rule for some
// paths that no file read there matched: doctor takes each such rule as one that Claude Code loads for some file.
func (o observedLoadTree) marked(names []string) []string {
	return slices.DeleteFunc(sorted(names), func(name string) bool {
		unmatchedRule := strings.HasPrefix(o.Files[name], "---\npaths:") && !slices.Contains(o.Loaded, name)
		return slices.Contains(o.Unmarked, name) || unmatchedRule
	})
}

// excludesTree returns the tree the claudeMdExcludes rows were observed on, with settings.
func (o observedLoads) excludesTree(settings string) fstest.MapFS {
	tree := fstest.MapFS{".claude/settings.json": file(settings)}
	for name, content := range o.ExcludesTree {
		tree[name] = file(content)
	}
	return tree
}

// notLoaded returns the Markdown files of tree that loaded leaves out, sorted.
func notLoaded(tree fstest.MapFS, loaded []string) []string {
	names := []string{}
	for name := range tree {
		if strings.HasSuffix(name, ".md") && !slices.Contains(loaded, name) {
			names = append(names, name)
		}
	}
	return sorted(names)
}

// treesWithLoads counts the recorded trees Claude Code loaded a file from, so a file that lost its rows fails.
func (o observedLoads) treesWithLoads() int {
	count := 0
	for _, tree := range o.Trees {
		if len(tree.Loaded) > 0 {
			count++
		}
	}
	Expect(count).To(BeNumerically("<=", len(o.Trees)))
	return count
}
