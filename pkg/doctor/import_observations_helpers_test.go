package doctor_test

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/gomega"
)

// observedImports is what one version of Claude Code loaded for each of many texts and trees, as
// docs/doctor/claude-code-imports.md describes. It is recorded data: no test runs Claude Code.
type observedImports struct {
	ClaudeCode          string         `json:"claude_code"`
	Observed            string         `json:"observed"`
	LoadedExtensions    []string       `json:"loaded_extensions"`
	ExtensionsNotLoaded []string       `json:"extensions_not_loaded"`
	Texts               []observedText `json:"texts"`
	Trees               []observedTree `json:"trees"`
}

// observedText is an instruction file's text, the files beside it, and which of them Claude Code loaded.
type observedText struct {
	About  string   `json:"about"`
	Text   string   `json:"text"`
	Files  []string `json:"files"`
	Loaded []string `json:"loaded"`
}

// observedTree is a whole tree and every file Claude Code loaded from it, by its real path.
type observedTree struct {
	About  string            `json:"about"`
	Files  map[string]string `json:"files"`
	Links  map[string]string `json:"links"`
	Loaded []string          `json:"loaded"`
}

const observedImportsFile = "testdata/claude-code/imports-2.1.358.json"

func readObservedImports() observedImports {
	body, err := os.ReadFile(observedImportsFile)
	if err != nil {
		panic(err)
	}
	var observed observedImports
	if err := json.Unmarshal(body, &observed); err != nil {
		panic(err)
	}
	return observed
}

func (o observedText) tree() fstest.MapFS {
	tree := fstest.MapFS{"CLAUDE.md": file(o.Text)}
	for _, name := range o.Files {
		tree[name] = file("")
	}
	return tree
}

func (o observedTree) tree() fstest.MapFS {
	tree := fstest.MapFS{}
	for name, content := range o.Files {
		tree[name] = file(content)
	}
	for name, target := range o.Links {
		tree[name] = link(target)
	}
	return tree
}

// imported returns names without o's memory files, which Claude Code loads whether or not anything imports them.
func (o observedTree) imported(names []string) []string {
	return slices.DeleteFunc(slices.Clone(names), func(name string) bool {
		return name == "CLAUDE.md" || name == o.Links["CLAUDE.md"] || name == "CLAUDE.local.md" || strings.HasPrefix(name, ".claude/rules/")
	})
}

// importedFiles returns the real path of each file report says Claude Code loads through an import, once each, sorted.
func importedFiles(report doctor.Report) []string {
	files := []string{}
	for _, edge := range report.Facts.Edges {
		if edge.Status == doctor.EdgeOK {
			files = append(files, edge.To)
		}
	}
	slices.Sort(files)
	return slices.Compact(files)
}

func sorted(names []string) []string {
	names = slices.Clone(names)
	slices.Sort(names)
	return names
}

func filesNamed(extensions []string) fstest.MapFS {
	tree := fstest.MapFS{}
	content := ""
	for _, extension := range extensions {
		tree["x"+extension] = file("")
		content += "@x" + extension + "\n"
	}
	Expect(tree).To(HaveLen(len(extensions)))
	tree["CLAUDE.md"] = file(content)
	return tree
}
