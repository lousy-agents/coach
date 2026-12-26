package doctor_test

import (
	"io/fs"
	"maps"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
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

// canaryTextTree holds agent files for the text and frontmatter checks: a BOM and invalid UTF-8, frontmatter that
// parses, frontmatter that does not, one larger than the run's 256-byte max_file_bytes, one the canary FS fails to
// read, and a link to a parsed file whose text holds the canary on the way.
func canaryTextTree() fstest.MapFS {
	return fstest.MapFS{
		"CLAUDE.md": {Data: []byte("\uFEFF# Claude \xff\n")},
		".github/instructions/ts.instructions.md":  {Data: []byte("---\napplyTo: \"src/**\"\n---\n")},
		".github/instructions/bad.instructions.md": {Data: []byte("---\napplyTo: **/*.ts\n---\n")},
		".claude/rules/big.md":                     {Data: []byte(strings.Repeat("x", 300))},
		"GEMINI.md":                                {Data: []byte("---\nsee: \"a.md\n---\n")},
		"AGENTS.override.md":                       {Data: []byte("---\nsee: \"a.md\n---\n")},
		"node_modules/" + canary + "/keep":         {},
		"AGENTS.md":                                link("node_modules/" + canary + "/../../.github/instructions/ts.instructions.md"),
	}
}

// canaryImportTree holds a CLAUDE.md whose imports reach a link out of the root, a dangling link, a file the canary FS
// fails to open, a folder it fails to look at, a file larger than the run's 256-byte max_file_bytes, and, through a
// link whose text holds the canary on the way, a file that imports a missing one. A chain four hops deep ends in an
// import past the fourth hop, which is resolved, never read, through a link whose text holds the canary too.
func canaryImportTree() fstest.MapFS {
	return fstest.MapFS{
		"CLAUDE.md":                        {Data: []byte("@out.md\n@dangling.md\n@locked.md\n@deep/x.md\n@big.md\n@via.md\n@hop1.md\n")},
		"hop1.md":                          {Data: []byte("@hop2.md\n")},
		"hop2.md":                          {Data: []byte("@hop3.md\n")},
		"hop3.md":                          {Data: []byte("@hop4.md\n")},
		"hop4.md":                          {Data: []byte("@too-deep.md\n")},
		"too-deep.md":                      link("node_modules/" + canary + "/../../unreached.md"),
		"unreached.md":                     {},
		"out.md":                           link("../" + canary + "/x.md"),
		"dangling.md":                      link(canary + "-missing"),
		"locked.md":                        {Data: []byte("@gone.md\n")},
		"deep/x.md":                        {},
		"big.md":                           {Data: []byte(strings.Repeat("x", 300))},
		"node_modules/" + canary + "/keep": {},
		"via.md":                           link("node_modules/" + canary + "/../../target.md"),
		"target.md":                        {Data: []byte("@gone.md\n")},
	}
}

// canaryReferenceTree holds an AGENTS.md that links to a missing file, a dangling link, a link out of the root, a file the
// canary FS fails to look at, a missing file beside a .gitignore it fails to open, and, through a link whose text holds
// the canary on the way, a file that is there; a .gitmodules whose comment holds the canary; and a CLAUDE.md that is a
// link through the canary to a file with a broken link of its own.
func canaryReferenceTree() fstest.MapFS {
	return fstest.MapFS{
		"AGENTS.md":                        {Data: []byte("---\nsee: gone.md\n---\n[a](dangling.md) [b](out/x.md) [c](docs/locked.md) [d](other/x.md) [e](via/a.md)\n")},
		"dangling.md":                      link(canary + "-missing"),
		"out":                              link("../" + canary),
		"via":                              link("node_modules/" + canary + "/../../docs"),
		"docs/a.md":                        {},
		"docs/memory.md":                   {Data: []byte("[a](lost.md)\n")},
		"CLAUDE.md":                        link("node_modules/" + canary + "/../../docs/memory.md"),
		"other/.gitignore":                 {Data: []byte("*.log\n")},
		"node_modules/" + canary + "/keep": {},
		".gitmodules":                      {Data: []byte("# " + canary + "\n[submodule \"a\"]\n\tpath = vendor/a\n")},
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
