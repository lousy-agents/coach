package conformance

import (
	"fmt"
	"io/fs"
	"path"
)

// validateLinks checks the declared links from their text and the case's own tree, so a case is valid or invalid the
// same way on every platform, whether or not it can create links. It reports whether any link leads into outside/.
func validateLinks(spec caseSpec, repo, outside caseTree) (bool, error) {
	declared := map[string]bool{}
	for _, link := range spec.Links {
		if declared[link.Path] {
			return false, fmt.Errorf("link %q is declared twice", link.Path)
		}
		declared[link.Path] = true
	}
	walk := targetWalk{
		declared:    declared,
		folders:     stagedFolders(spec, repo, outside),
		outsideRoot: spec.OutsideRoot,
		repoNames:   foldedRepoNames(spec, repo),
	}
	leadsOutside := false
	for _, link := range spec.Links {
		if err := validateLinkPath(link.Path, declared, repo); err != nil {
			return false, err
		}
		realm, err := walk.resolve(link)
		if err != nil {
			return false, err
		}
		leadsOutside = leadsOutside || realm == outsideDir
	}
	return leadsOutside, nil
}

func validateLinkPath(linkPath string, declared map[string]bool, repo caseTree) error {
	if linkPath == "." || !fs.ValidPath(linkPath) {
		return fmt.Errorf("link path %q is not a valid repo-relative path", linkPath)
	}
	if repo.has(linkPath) {
		return fmt.Errorf("link %q collides with a file or folder in repo/", linkPath)
	}
	for parent := path.Dir(linkPath); parent != "."; parent = path.Dir(parent) {
		if _, isFile := repo.files[parent]; isFile || declared[parent] {
			return fmt.Errorf("link %q is below a file or another link, so staging it would write through that", linkPath)
		}
	}
	return nil
}
