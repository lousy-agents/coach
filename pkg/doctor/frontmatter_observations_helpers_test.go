package doctor_test

import (
	"encoding/json"
	"os"
	"strings"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
)

// observedRules is what one version of Claude Code did with each of many rule files, as
// docs/doctor/frontmatter-readers.md describes. It is recorded data: no test runs Claude Code.
type observedRules struct {
	ClaudeCode string         `json:"claude_code"`
	Observed   string         `json:"observed"`
	Rules      []observedRule `json:"rules"`
}

// observedRule is a rule's text, whether Claude Code loaded it for every file, and, when it did not, which of Files it
// loaded it for.
type observedRule struct {
	About   string   `json:"about"`
	Text    string   `json:"text"`
	Files   []string `json:"files"`
	Always  bool     `json:"always"`
	Matched []string `json:"matched"`
}

// readInstructions is what one version of VS Code's own code read from each of many instruction files, as
// docs/doctor/frontmatter-readers.md describes.
type readInstructions struct {
	VSCode       string            `json:"vs_code"`
	Read         string            `json:"read"`
	Instructions []readInstruction `json:"instructions"`
}

// readInstruction is an instruction file's text and the text VS Code read as its applyTo, nil when it read none.
type readInstruction struct {
	About   string  `json:"about"`
	Text    string  `json:"text"`
	ApplyTo *string `json:"apply_to"`
}

func readObservations[T any](name string) T {
	body, err := os.ReadFile(name)
	if err != nil {
		panic(err)
	}
	var observed T
	if err := json.Unmarshal(body, &observed); err != nil {
		panic(err)
	}
	return observed
}

const rulePath = ".claude/rules/r.md"

func ruleTree(content string) fstest.MapFS { return fstest.MapFS{rulePath: file(content)} }

// matchedBy returns those of files that patterns name. Claude Code matches them as gitignore patterns whatever the case of
// their letters, so doctor's own matcher can say, but for two of them: one of two lines names no file, and one that ends in
// /**/ names the files right below its folder too.
func matchedBy(patterns []doctor.RepositoryText, files []string) []string {
	lines := []string{}
	for _, pattern := range patterns {
		if !strings.Contains(pattern.Text, "\n") {
			lines = append(lines, strings.ToLower(strings.Replace(pattern.Text+"\n", "/**/\n", "/", 1)))
		}
	}
	tree := fstest.MapFS{}
	for _, name := range files {
		tree[strings.ToLower(name)] = file("")
	}
	tree[".gitignore"] = file(strings.Join(lines, "\n") + "\n")
	kept := map[string]bool{}
	for _, name := range runListing(doctor.Input{FS: tree}).Facts.Files {
		kept[name] = true
	}
	matched := []string{}
	for _, name := range files {
		if !kept[strings.ToLower(name)] && !strings.HasPrefix(name, "..") { // Claude Code takes such a path for one outside
			matched = append(matched, name)
		}
	}
	return matched
}

func patterns(path string, values ...string) []doctor.PathPatterns {
	return []doctor.PathPatterns{{Path: path, Values: texts(values...)}}
}
