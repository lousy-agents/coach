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

// someFiles returns a repository with about half of names, each with one of texts, whose docs/a.md may lack a file it
// imports.
func someFiles(random *rand.Rand, names, texts []string) fstest.MapFS {
	tree := fstest.MapFS{"docs/a.md": file(texts[random.IntN(3)]), "docs/b.md": file("@./a.md\n")}
	for _, name := range names {
		if random.IntN(2) == 0 {
			tree[name] = file(texts[random.IntN(len(texts))])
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
