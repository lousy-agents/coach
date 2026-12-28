package conformance

import "path"

// stagedFolders lists, for repo/ and outside/, the folders both stages will have: the tree's own, the root, and the
// folders staging makes to hold a link.
func stagedFolders(spec caseSpec, repo, outside caseTree) map[string]map[string]bool {
	repoFolders := map[string]bool{"": true}
	for folder := range repo.folders {
		repoFolders[folder] = true
	}
	for _, link := range spec.Links {
		for parent := path.Dir(link.Path); parent != "."; parent = path.Dir(parent) {
			repoFolders[parent] = true
		}
	}
	outsideFolders := map[string]bool{"": true}
	for folder := range outside.folders {
		outsideFolders[folder] = true
	}
	return map[string]map[string]bool{repoFolder: repoFolders, outsideDir: outsideFolders}
}
