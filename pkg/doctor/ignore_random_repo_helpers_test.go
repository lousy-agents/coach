package doctor_test

import (
	"math/rand/v2"
	"path"
	"strings"
	"testing/fstest"
)

// Names a random repository's files and folders take. They hold the characters a pattern treats specially, a space,
// a leading # or !, a name that differs from another only in case, and an NFD name, so patterns that escape them,
// fold case or normalize would disagree with git.
var (
	randomIgnoreFileNames = []string{
		"a", "b", "a.md", "b.md", "c.txt", "A.md", "x y", "#h", "!n", "s*", "q?", "r[1]", "back\\slash", "t ", "1x",
		"cafe\u0301", "keep.md", ".hidden", "axb", "y",
	}
	randomIgnoreDirNames = []string{"a", "b", "src", "build", "docs", "sub", "x y", "bx"}
)

// randomIgnoreRepo builds, from seed, a tree of up to three levels with .gitignore files at the root and in some
// folders, links to files, and, for some seeds, info/exclude and global exclude content.
func randomIgnoreRepo(seed uint64) ignoreRepo {
	random := rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))
	tree := fstest.MapFS{}
	dirs := []string{"."}
	for range 2 + random.IntN(5) {
		parent := dirs[random.IntN(len(dirs))]
		if strings.Count(parent, "/") < 2 {
			dirs = append(dirs, path.Join(parent, randomIgnoreDirNames[random.IntN(len(randomIgnoreDirNames))]))
		}
	}
	for range 4 + random.IntN(14) {
		dir := dirs[random.IntN(len(dirs))]
		tree[path.Join(dir, randomIgnoreFileNames[random.IntN(len(randomIgnoreFileNames))])] = &fstest.MapFile{}
	}
	for _, dir := range dirs {
		if dir == "." || random.IntN(3) == 0 {
			tree[path.Join(dir, ".gitignore")] = &fstest.MapFile{Data: []byte(randomIgnoreFile(random))}
		}
	}
	addRandomFileLinks(random, tree)
	repo := ignoreRepo{tree: withoutFileFolderClashes(tree)}
	if random.IntN(3) == 0 {
		repo.infoExclude = randomIgnoreFile(random)
	}
	if random.IntN(3) == 0 {
		repo.globalExcludes = randomIgnoreFile(random)
	}
	return repo
}

// withoutFileFolderClashes drops a file whose path a folder also needs, so the tree can be written to disk.
func withoutFileFolderClashes(tree fstest.MapFS) fstest.MapFS {
	for name := range tree {
		for dir := path.Dir(name); dir != "."; dir = path.Dir(dir) {
			delete(tree, dir)
		}
	}
	return tree
}
