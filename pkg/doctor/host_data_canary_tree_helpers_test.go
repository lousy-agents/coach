package doctor_test

import (
	"io/fs"
	"maps"
	"math/rand/v2"
	"os"
	"slices"
	"testing/fstest"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// canaryTree holds agent files, a folder and files the canary FS fails, .gitignore files whose patterns, link text or
// read error hold the canary, a file named for the canary that one of them ignores, and links whose text holds the canary:
// absolute, above the root, dangling at an agent file's path and elsewhere, and one that reaches a file inside the
// root through a folder named for the canary, inside a skipped folder the walk never lists.
func canaryTree() fstest.MapFS {
	return fstest.MapFS{
		"AGENTS.md": {}, ".claude/rules/x.md": {}, "GEMINI.md": {Data: []byte("# Gemini")}, ".claude/rules/y.md": {}, "target.md": {}, "locked/AGENTS.md": {}, "docs/guide.md": {},
		"node_modules/" + canary + "/keep": {},
		"abs.md":                           link("/home/" + canary + "/x.md"),
		"up.md":                            link("../" + canary + "/x.md"),
		"gone.md":                          link(canary + "-missing"),
		".claude/rules/gone.md":            link(canary + "-missing"),
		"CLAUDE.md":                        link("node_modules/" + canary + "/../../target.md"),
		"docs/unreadable.md":               link("../target.md"),
		"docs/lstat.md":                    link("../target.md"),
		".gitignore":                       {Data: []byte("/" + canary + "-ignored.md\n")},
		canary + "-ignored.md":             {},
		"docs/.gitignore":                  {Data: []byte("*.tmp\n")},
		"src/.gitignore":                   link(canary + "-rules"),
		"src/main.go":                      {},
	}
}

// canaryFailing fails the listing of locked, reading one link's text, one Lstat, opening, statting, reading and closing
// agent files, and opening a .gitignore, each with an error that holds the canary.
var canaryFailing = map[string]bool{
	"readdir:locked": true, "readlink:docs/unreadable.md": true, "lstat:docs/lstat.md": true,
	"open:AGENTS.md": true, "stat:AGENTS.md": true, "open:.claude/rules/x.md": true,
	"read:GEMINI.md": true, "close:GEMINI.md": true, "close:.claude/rules/y.md": true, "open:docs/.gitignore": true,
}

// canaryOnDisk writes tree below a new temporary folder and returns an os.DirFS of it.
func canaryOnDisk(tree fstest.MapFS) fs.ReadLinkFS {
	dir := GinkgoT().TempDir()
	writeMapTree(dir, tree)
	fsys, ok := os.DirFS(dir).(fs.ReadLinkFS)
	Expect(ok).To(BeTrue())
	return fsys
}

// canaryFailingFor picks, from seed, about one folder in eight whose listing fails, one link in eight whose text
// cannot be read and one file in eight that cannot be opened, each with an error that holds the canary.
func canaryFailingFor(tree fstest.MapFS, seed uint64) map[string]bool {
	random := rand.New(rand.NewPCG(seed, seed+2))
	ref := newReferenceTree(tree)
	failing := map[string]bool{}
	for _, dir := range slices.Sorted(maps.Keys(ref.dirs)) {
		failing["readdir:"+dir] = random.IntN(8) == 0
	}
	for _, at := range slices.Sorted(maps.Keys(ref.links)) {
		failing["readlink:"+at] = random.IntN(8) == 0
	}
	for _, file := range slices.Sorted(maps.Keys(ref.files)) {
		failing["open:"+file] = random.IntN(8) == 0
	}
	return failing
}
