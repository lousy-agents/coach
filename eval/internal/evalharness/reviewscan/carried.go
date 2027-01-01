package reviewscan

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/lousy-agents/coach/eval/internal/evalgrade/findingmatch"
	"github.com/lousy-agents/coach/eval/internal/evalmanifest"
)

// carried finds the places of the key in the clean tree, because the key has the lines of the planted one.
func carried(key evalmanifest.ReviewKey, planted, clean string) (findingmatch.Located, error) {
	paths := map[string]bool{}
	for _, problem := range key.Problems {
		for _, site := range problem.Sites {
			paths[site.Path] = true
		}
	}
	for _, site := range key.PreExisting {
		paths[site.Path] = true
	}
	trees := [2]map[string][]byte{{}, {}}
	for i, root := range []string{planted, clean} {
		for path := range paths {
			data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(path)))
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			if err != nil {
				return nil, err
			}
			trees[i][path] = data
		}
	}
	return findingmatch.AfterEdits(trees[0], trees[1]), nil
}
