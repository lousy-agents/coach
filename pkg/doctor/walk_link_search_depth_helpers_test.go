package doctor_test

import (
	"fmt"
	"io/fs"
	"strings"
	"sync/atomic"
	"testing/fstest"
)

// readLinkCountingFS counts the run's ReadLink calls.
type readLinkCountingFS struct {
	fstest.MapFS
	reads *atomic.Int64
}

func (c readLinkCountingFS) ReadLink(name string) (string, error) {
	c.reads.Add(1)
	return c.MapFS.ReadLink(name)
}

func (c readLinkCountingFS) Lstat(name string) (fs.FileInfo, error) { return c.MapFS.Lstat(name) }

// repeatedNameAtFS lists the directory at with its first entry twice, as a broken FS can.
type repeatedNameAtFS struct {
	fstest.MapFS
	at string
}

func (r repeatedNameAtFS) ReadDir(name string) ([]fs.DirEntry, error) {
	entries, err := r.MapFS.ReadDir(name)
	if name == r.at && len(entries) > 0 {
		entries = append(entries, entries[0])
	}
	return entries, err
}

func (r repeatedNameAtFS) ReadLink(name string) (string, error) { return r.MapFS.ReadLink(name) }

func (r repeatedNameAtFS) Lstat(name string) (fs.FileInfo, error) { return r.MapFS.Lstat(name) }

// deepSearchTree links .claude/skills/x to a folder holding a link into a chain of depth folders, the review's tree
// for a search behind a link that has no depth bound (review round 3, R3-H1).
func deepSearchTree(depth int) fstest.MapFS {
	return fstest.MapFS{
		".claude/skills/x": link("../../node_modules/a"),
		"node_modules/a/l": link("../deep"),
		"node_modules/deep/" + strings.Repeat("a/", depth) + "f.txt": {},
	}
}

// deepTargetTree holds a chain of depth folders and one link whose text walks all the way down it (R3-H2).
func deepTargetTree(depth int) fstest.MapFS {
	chain := strings.Repeat("a/", depth) + "f.txt"
	return fstest.MapFS{chain: {}, "l.md": link(chain)}
}

// deepPackagePath is a CLAUDE.md depth folders down a package tree that the walk skips.
func deepPackagePath(depth int) string {
	return "node_modules/" + strings.Repeat("d/", depth-1) + "CLAUDE.md"
}

// selfLinkedFolderTree links a to t, which holds AGENTS.md, a link back to itself and n more files, the review's tree
// for counting a copy's entries in byte order (R3-M2).
func selfLinkedFolderTree(n int) fstest.MapFS {
	tree := fstest.MapFS{"a": link("t"), "t/AGENTS.md": {}, "t/back": link("../t")}
	for i := range n {
		tree[fmt.Sprintf("t/f%02d.md", i)] = &fstest.MapFile{}
	}
	return tree
}

// skillFarmTree is the conformance case link-farm-agent-limit: three skills, each linking to the other two.
func skillFarmTree() fstest.MapFS {
	tree := fstest.MapFS{}
	for _, from := range []string{"d0", "d1", "d2"} {
		tree[".claude/skills/"+from+"/SKILL.md"] = &fstest.MapFile{}
	}
	for _, pair := range [][2]string{{"d0", "1"}, {"d0", "2"}, {"d1", "0"}, {"d1", "2"}, {"d2", "0"}, {"d2", "1"}} {
		tree[".claude/skills/"+pair[0]+"/to"+pair[1]] = link("../d" + pair[1])
	}
	return tree
}

// rulesBackTree links docs/p into a folder whose link leads to a rules folder whose .claude leads back to the folder
// that holds it, so a copy enters rules again as .claude/rules (review round 5, R5-H2).
func rulesBackTree() fstest.MapFS {
	return fstest.MapFS{
		"node_modules/A/rules/x.md": {}, "node_modules/A/rules/.claude": link(".."),
		"docs/p": link("../node_modules/X"), "node_modules/X/l": link("../A/rules"),
	}
}

// fanBackTree links docs/x to the first of levels folders, each with k links to the next, a link back to the first
// and a real subfolder, the review's tree for a search that forgets what it learned (review round 5, R5-H1).
func fanBackTree(levels, k int) fstest.MapFS {
	tree := fstest.MapFS{"docs/x": link("../node_modules/F0")}
	for i := range levels {
		for j := range k {
			tree[fmt.Sprintf("node_modules/F%d/l%02d", i, j)] = link(fmt.Sprintf("../F%d", i+1))
		}
		tree[fmt.Sprintf("node_modules/F%d/s/k", i)] = &fstest.MapFile{}
		tree[fmt.Sprintf("node_modules/F%d/back", i)] = link("../F0")
	}
	tree[fmt.Sprintf("node_modules/F%d/k", levels)] = &fstest.MapFile{}
	return tree
}

// manyRoomsTree has a chain of folders that each link to the next and to one folder of files, so a search meets
// that folder at every depth left on the chain (review round 5, R5-L1).
func manyRoomsTree(levels, files int) fstest.MapFS {
	tree := fstest.MapFS{"docs/x": link("../node_modules/C0")}
	for i := range levels {
		tree[fmt.Sprintf("node_modules/C%d/n", i)] = link(fmt.Sprintf("../C%d", i+1))
		tree[fmt.Sprintf("node_modules/C%d/b", i)] = link("../B")
		tree[fmt.Sprintf("node_modules/C%d/s/k", i)] = &fstest.MapFile{}
	}
	for i := range files {
		tree[fmt.Sprintf("node_modules/B/f%03d.txt", i)] = &fstest.MapFile{}
	}
	return tree
}
