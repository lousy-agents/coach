package doctor_test

import (
	"math/rand/v2"
	"strings"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
)

// randomExcludes returns one to three patterns of up to four segments.
func randomExcludes(random *rand.Rand) []string {
	pieces := []string{"**", "**", "*", "app", "b", "a*", "?", "[a-c]pp", "{app,b}", "*b", "CLAUDE.md", "CLAUDE.md", "*.md", ".claude", "@(app|x)", "[!b]*"}
	patterns := []string{}
	for range 1 + random.IntN(3) {
		segments := []string{}
		for range 1 + random.IntN(4) {
			segments = append(segments, pieces[random.IntN(len(pieces))])
		}
		patterns = append(patterns, []string{"", "", "/", "!"}[random.IntN(4)]+strings.Join(segments, "/"))
	}
	return patterns
}

// randomExcludesTogether returns two to five patterns that a folder of a few letters may lead into one or more of.
func randomExcludesTogether(random *rand.Rand) []string {
	pieces := []string{"**", "**", "*", "a", "b", "a*", "*b", "?b", "[ab]c", "[bc]c", "+(ab)", "+(ac)", "+(b|cc)", "CLAUDE.md"}
	patterns := []string{}
	for range 2 + random.IntN(4) {
		start := []string{"**/", "**/", "**/", "/", "!**/"}[random.IntN(5)]
		for range random.IntN(3) {
			start += pieces[random.IntN(len(pieces))] + "/"
		}
		patterns = append(patterns, start+[]string{"CLAUDE.md", "AGENTS.md", "**", "app/*.md"}[random.IntN(4)])
	}
	return patterns
}

// foldersNamed returns every folder of one to three of names.
func foldersNamed(names ...string) []string {
	folders, last := []string{}, []string{""}
	for range 3 {
		last = belowEach(last, names)
		folders = append(folders, last...)
	}
	return folders
}

func belowEach(folders, names []string) []string {
	below := []string{}
	for _, folder := range folders {
		for _, name := range names {
			below = append(below, folder+"/"+name)
		}
	}
	return below
}

// linkToNothing stands among the texts of someFiles for a link that leads to nothing.
const linkToNothing = "-> gone.md"

// someFiles returns a repository with about half of names, each with one of texts, whose docs/a.md may lack a file it
// imports.
func someFiles(random *rand.Rand, names, texts []string) fstest.MapFS {
	tree := fstest.MapFS{"docs/a.md": file(texts[random.IntN(3)]), "docs/b.md": file("@./a.md\n")}
	for _, name := range names {
		if random.IntN(2) == 0 {
			tree[name] = fileOrLink(texts[random.IntN(len(texts))])
		}
	}
	return tree
}

func blockingIDs(report doctor.Report) []string {
	found := []string{}
	for _, finding := range report.Findings {
		if finding.Blocking {
			found = append(found, finding.ID)
		}
	}
	return found
}
