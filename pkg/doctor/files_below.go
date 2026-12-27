package doctor

import (
	"cmp"
	"slices"
	"strings"
)

// filesBelow returns the tree's files whose path lies below folder, in path order.
func (w *walker) filesBelow(folder string) []walkedFile {
	files := w.classification().sorted
	if folder == "." {
		return files
	}
	first, _ := slices.BinarySearchFunc(files, folder+"/", func(file walkedFile, start string) int { return cmp.Compare(file.path, start) })
	end := first
	for end < len(files) && isBelow(files[end].path, folder) {
		end++
	}
	return files[first:end]
}

// below returns path, which lies below folder, as it is from there.
func below(path, folder string) string {
	if folder == "." {
		return path
	}
	return strings.TrimPrefix(path, folder+"/")
}
