package conformance

import (
	"fmt"
	"io/fs"
	"path"
)

// addDeclaredFiles checks the files case.json declares and adds them to repo, so both stages stage them like
// committed files. A declared file may not share a path with a committed file or folder or a link, nor sit below a
// file or a link.
func addDeclaredFiles(spec caseSpec, repo caseTree) error {
	declared := map[string]bool{}
	for _, file := range spec.Files {
		if declared[file.Path] {
			return fmt.Errorf("file %q is declared twice", file.Path)
		}
		declared[file.Path] = true
	}
	links := map[string]bool{}
	for _, link := range spec.Links {
		links[link.Path] = true
	}
	contents := map[string][]byte{}
	for _, file := range spec.Files {
		data, err := checkDeclaredFile(file, repo, declared, links)
		if err != nil {
			return err
		}
		contents[file.Path] = data
	}
	for rel, data := range contents {
		repo.addFile(rel, data)
	}
	return nil
}

func checkDeclaredFile(file declaredFile, repo caseTree, declared, links map[string]bool) ([]byte, error) {
	if file.Path == "." || !fs.ValidPath(file.Path) {
		return nil, fmt.Errorf("file path %q is not a valid repo-relative path", file.Path)
	}
	if repo.has(file.Path) || links[file.Path] {
		return nil, fmt.Errorf("file %q collides with a file, folder or link in the case", file.Path)
	}
	for parent := path.Dir(file.Path); parent != "."; parent = path.Dir(parent) {
		if _, isFile := repo.files[parent]; isFile || links[parent] || declared[parent] {
			return nil, fmt.Errorf("file %q is below a file or a link", file.Path)
		}
	}
	return declaredContent(file)
}
