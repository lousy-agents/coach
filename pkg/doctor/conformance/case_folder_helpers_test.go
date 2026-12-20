package conformance

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
)

var caseNamePattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// caseEntries are the only entries a case folder may hold, and whether each is a folder. Anything else, such as a
// proposed report left beside expected.json, makes the case invalid.
var caseEntries = map[string]bool{caseFile: false, expectedFile: false, repoFolder: true, outsideDir: true}

// caseNames lists the case folders under root, sorted. Any other entry is an error, so a stray file there is
// noticed rather than skipped.
func caseNames(root string) ([]string, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			return nil, fmt.Errorf("%s holds %s, which is not a case folder", root, entry.Name())
		}
		names = append(names, entry.Name())
	}
	return names, nil
}

func casePath(root, name string) string {
	return filepath.Join(root, name)
}

func caseFolderEntries(dir, name string) (map[string]bool, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("case %q: %w", name, err)
	}
	present := map[string]bool{}
	for _, entry := range entries {
		wantDir, known := caseEntries[entry.Name()]
		if !known || entry.Type().IsDir() != wantDir || entry.Type()&fs.ModeSymlink != 0 {
			return nil, fmt.Errorf("case %q holds %s, which is not part of a case", name, entry.Name())
		}
		present[entry.Name()] = true
	}
	return present, nil
}
