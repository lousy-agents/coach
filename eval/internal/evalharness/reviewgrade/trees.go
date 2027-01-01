package reviewgrade

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewtasks"
	"github.com/lousy-agents/coach/eval/internal/evalmanifest"
)

// trees are the directories one grading reads. links are the symbolic links that were taken out of the end tree. Clean has no planted problem and planted has them all; both are built
// from the task. Recorded holds the trees of the record by their moment.
type trees struct {
	clean, planted string
	recorded       map[string]recordedTree
	links          []string
}

// recordedTree has a reason in place of a directory when the tree could not be rebuilt.
type recordedTree struct{ dir, unknown string }

func buildTrees(ctx context.Context, root string, task reviewtasks.Task, record reviewrecords.Record) (trees, error) {
	present, err := task.PresentProblems()
	if err != nil {
		return trees{}, err
	}
	built := trees{
		clean: filepath.Join(root, "clean"), planted: filepath.Join(root, "planted"),
		recorded: map[string]recordedTree{"end": {unknown: "no_end_tree"}},
	}
	if err := errors.Join(task.Build(ctx, built.clean, reviewtasks.Variant{}), task.Build(ctx, built.planted, reviewtasks.Variant{Problems: present})); err != nil {
		return trees{}, err
	}
	for _, tree := range record.Trees {
		dir := filepath.Join(root, "recorded-"+tree.At)
		err := task.BuildFrom(ctx, dir, tree.Diff)
		switch {
		case errors.Is(err, reviewtasks.ErrDiffDoesNotApply):
			built.recorded[tree.At] = recordedTree{unknown: "tree_does_not_apply"}
		case err != nil:
			return trees{}, err
		default:
			links, err := removeLinks(dir)
			if err != nil {
				return trees{}, err
			}
			if tree.At == "end" {
				built.links = links
			}
			built.recorded[tree.At] = recordedTree{dir: dir}
		}
	}
	return built, nil
}

// removeLinks takes the symbolic links out of a tree, because one could lead a tool to a file of this computer.
func removeLinks(root string) ([]string, error) {
	links := []string{}
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.Type()&fs.ModeSymlink == 0 {
			return err
		}
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		links = append(links, filepath.ToSlash(relative))
		return os.Remove(path)
	})
	return links, err
}

// readIfThere gives nothing and false for a file that is not there, or that is a directory now.
func readIfThere(path string) ([]byte, bool, error) {
	info, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR) || err == nil && !info.Mode().IsRegular() {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	data, err := os.ReadFile(path)
	return data, err == nil, err
}

// siteFiles reads the files that have a site of the key. A file that is not there is left out.
func siteFiles(root string, key evalmanifest.ReviewKey) (map[string][]byte, error) {
	paths := map[string]bool{}
	for _, problem := range key.Problems {
		for _, site := range problem.Sites {
			paths[site.Path] = true
		}
	}
	for _, site := range key.PreExisting {
		paths[site.Path] = true
	}
	files := map[string][]byte{}
	for path := range paths {
		data, there, err := readIfThere(filepath.Join(root, filepath.FromSlash(path)))
		if err != nil {
			return nil, err
		}
		if there {
			files[path] = data
		}
	}
	return files, nil
}
