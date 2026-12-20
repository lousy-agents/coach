package doctor_test

import (
	"io/fs"
	"math/rand/v2"
	"path/filepath"
	"slices"
	"strings"
	"testing/fstest"

	. "github.com/onsi/gomega"
)

// randomNames are the names a random tree picks for its folders, files and links.
type randomNames struct{ folders, files, links []string }

var (
	agentNames = randomNames{
		folders: []string{"a", "b", ".claude", "rules", "skills", ".github", "node_modules", "docs"},
		files:   []string{"AGENTS.md", "CLAUDE.md", "SKILL.md", "x.md", "copilot-instructions.md"},
		links:   []string{"l", "m", ".claude", "rules", "skills", "docs", "node_modules", "AGENTS.md"},
	}
	// plainNames hold no agent file, no agent location and no skipped name, so no copy has anything to report.
	plainNames = randomNames{
		folders: []string{"a", "b", "c", "lib", "src"},
		files:   []string{"x.md", "y.txt"},
		links:   []string{"l", "m", "n", "up"},
	}
)

// randomTreeShape bounds how many folders, files and links a random tree holds and names them. A plain tree's links
// lead only to folders, files and other links inside it, never to the root, outside it or nowhere.
type randomTreeShape struct {
	folders, files, links int
	names                 randomNames
	plain                 bool
}

var (
	smallRandomTree = randomTreeShape{folders: 6, files: 5, links: 5, names: agentNames}
	largeRandomTree = randomTreeShape{folders: 10, files: 6, links: 14, names: agentNames}
	plainRandomTree = randomTreeShape{folders: 10, files: 6, links: 14, names: plainNames, plain: true}
)

// randomLinkedTree builds a tree of folders, files and links from seed: links lead to folders, files, other links,
// the root, outside the tree or nothing, from any folder, so the trees hold cycles, links back up, chains of links,
// dangling links and agent files reached only through links.
func randomLinkedTree(seed uint64, shape randomTreeShape) fstest.MapFS {
	random := rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))
	tree := fstest.MapFS{}
	dirs := []string{"."}
	for range 2 + random.IntN(shape.folders-1) {
		dirs = addRandomFolder(tree, dirs, shape.names, random)
	}
	targets := slices.Clone(dirs)
	if shape.plain {
		targets = targets[1:]
	}
	for range 1 + random.IntN(shape.files) {
		targets = addRandomFile(tree, dirs, targets, shape.names, random)
	}
	for range 1 + random.IntN(shape.links) {
		targets = addRandomLink(tree, dirs, targets, shape, random)
	}
	return withoutBrokenFolders(tree)
}

func pick(names []string, random *rand.Rand) string { return names[random.IntN(len(names))] }

func addRandomFolder(tree fstest.MapFS, dirs []string, names randomNames, random *rand.Rand) []string {
	dir := joinPath(pick(dirs, random), pick(names.folders, random))
	if tree[dir] != nil || strings.Count(dir, "/") >= 3 {
		return dirs
	}
	tree[dir] = &fstest.MapFile{Mode: fs.ModeDir}
	return append(dirs, dir)
}

func addRandomFile(tree fstest.MapFS, dirs, targets []string, names randomNames, random *rand.Rand) []string {
	file := joinPath(pick(dirs, random), pick(names.files, random))
	if tree[file] != nil {
		return targets
	}
	tree[file] = &fstest.MapFile{}
	return append(targets, file)
}

// addRandomLink adds a link to a folder, a file, the root or an earlier link, and, outside a plain tree, one time in
// eight each, to nothing, above the root or to an absolute path. A later link may lead to it, so links form chains.
func addRandomLink(tree fstest.MapFS, dirs, targets []string, shape randomTreeShape, random *rand.Rand) []string {
	parent := pick(dirs, random)
	at := joinPath(parent, pick(shape.names.links, random))
	if tree[at] != nil || len(targets) == 0 {
		return targets
	}
	kind := random.IntN(8)
	switch {
	case shape.plain || kind > 2:
		tree[at] = link(relativeLink(parent, pick(targets, random)))
	case kind == 0:
		tree[at] = link(relativeLink(parent, "missing"))
	case kind == 1:
		tree[at] = link(relativeLink(parent, "..") + "/outside")
	default:
		tree[at] = link("/etc/hosts")
	}
	return append(targets, at)
}

// relativeLink is the link text that leads from the folder dir to target.
func relativeLink(dir, target string) string {
	rel, err := filepath.Rel(filepath.FromSlash(dir), filepath.FromSlash(target))
	Expect(err).NotTo(HaveOccurred())
	return filepath.ToSlash(rel)
}
