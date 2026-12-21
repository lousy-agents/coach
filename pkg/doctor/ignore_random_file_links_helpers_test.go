package doctor_test

import (
	"math/rand/v2"
	"path"
	"strings"
	"testing/fstest"
)

// addRandomFileLinks adds, beside some files, a link to that file, so a link's own path is matched as git matches it.
func addRandomFileLinks(random *rand.Rand, tree fstest.MapFS) {
	for _, name := range repoFileNames(tree) {
		if random.IntN(6) == 0 && !strings.HasSuffix(name, ".gitignore") {
			tree[name+".lnk"] = link(path.Base(name))
		}
	}
}

func repoFileNames(tree fstest.MapFS) []string {
	names := make([]string, 0, len(tree))
	for _, name := range repoPaths(tree) {
		if file, found := tree[name]; found && !file.Mode.IsDir() {
			names = append(names, name)
		}
	}
	return names
}
