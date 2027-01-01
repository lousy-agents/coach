package conformance

import (
	"fmt"
	"maps"
	"path"
	"slices"
	"unicode/utf8"

	"golang.org/x/text/cases"
	"golang.org/x/text/unicode/norm"
)

// foldName is the name macOS and Windows file systems treat a path as: case-folded and in one Unicode form. A name
// that is not UTF-8 is kept as it is: only Linux holds one, and Linux folds no name, while folding would turn its bytes
// into U+FFFD and join two names that differ.
func foldName(name string) string {
	if !utf8.ValidString(name) {
		return name
	}
	return cases.Fold().String(norm.NFC.String(name))
}

// checkFoldedNames refuses two paths in a case, committed, declared or linked, that differ only in case or Unicode
// form. On a file system that folds them, one would overwrite or block the other, so the osfs stage would differ
// between platforms. Committed paths come first, so a message names the declared or linked path as the newcomer.
func checkFoldedNames(repo caseTree, spec caseSpec) error {
	names := slices.Sorted(maps.Keys(repo.files))
	names = append(names, slices.Sorted(maps.Keys(repo.folders))...)
	for _, file := range spec.Files {
		names = append(names, withParents(file.Path)...)
	}
	for _, link := range spec.Links {
		names = append(names, withParents(link.Path)...)
	}
	first := map[string]string{}
	for _, name := range names {
		key := foldName(name)
		earlier, found := first[key]
		if !found {
			first[key] = name
			continue
		}
		if earlier != name {
			return fmt.Errorf("%q differs only in case or Unicode form from %q, which macOS and Windows treat as one name", name, earlier)
		}
	}
	return nil
}

// withParents lists a path's parent folders, outermost first, and then the path.
func withParents(rel string) []string {
	var names []string
	for parent := path.Dir(rel); parent != "."; parent = path.Dir(parent) {
		names = append([]string{parent}, names...)
	}
	return append(names, rel)
}

// foldedRepoNames maps the folded form of every file, folder and link in repo/ to the path itself.
func foldedRepoNames(spec caseSpec, repo caseTree) map[string]string {
	names := map[string]string{}
	for _, name := range slices.Concat(slices.Collect(maps.Keys(repo.files)), slices.Collect(maps.Keys(repo.folders))) {
		names[foldName(name)] = name
	}
	for _, link := range spec.Links {
		names[foldName(link.Path)] = link.Path
	}
	return names
}
