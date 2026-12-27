package doctor_test

import (
	"encoding/json"
	"os"
	"slices"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
)

// observedForm is which files Claude Code put before the model for the @ mentions in one command or skill, Reads.
type observedForm struct {
	About  string            `json:"about"`
	Reads  string            `json:"reads"`
	Files  map[string]string `json:"files"`
	Links  map[string]string `json:"links"`
	Loaded []string          `json:"loaded"`
}

func (o observedForm) tree() fstest.MapFS {
	tree := fstest.MapFS{"CLAUDE.md": file("Text.\n")}
	for path, content := range o.Files {
		tree[path] = file(content)
	}
	for path, target := range o.Links {
		tree[path] = link(target)
	}
	return tree
}

// observedPrompt is one made-up text of a command or skill with many mentions, and which of Files Claude Code loaded.
type observedPrompt struct {
	About  string   `json:"about"`
	Reads  string   `json:"reads"`
	Text   string   `json:"text"`
	Files  []string `json:"files"`
	Loaded []string `json:"loaded"`
}

// loadedByDoctor returns the files that doctor takes Claude Code to load for the text.
func (o observedPrompt) loadedByDoctor() []string {
	tree := fstest.MapFS{o.Reads: file(o.Text)}
	for _, path := range o.Files {
		tree[path] = file("Text.\n")
	}
	return doctor.MentionedFiles(doctor.Input{FS: tree}, o.Reads, []byte(o.Text))
}

func readObserved[T any](name string) T {
	body, err := os.ReadFile("testdata/claude-code/" + name)
	if err != nil {
		panic(err)
	}
	var observed T
	if err := json.Unmarshal(body, &observed); err != nil {
		panic(err)
	}
	return observed
}

// countDifferences counts what only one of a and b holds.
func countDifferences(a, b []string) int {
	inBoth := 0
	for _, each := range a {
		if slices.Contains(b, each) {
			inBoth++
		}
	}
	return len(a) + len(b) - 2*inBoth
}
