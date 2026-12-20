package conformance

import (
	"fmt"
	"os"
	"path/filepath"
)

const (
	caseFile     = "case.json"
	expectedFile = "expected.json"
	repoFolder   = "repo"
	outsideDir   = "outside"
)

// loadedCase is a case read from disk and checked against the layout rules.
type loadedCase struct {
	name           string
	spec           caseSpec
	minSpecVersion [3]int
	repo           caseTree
	outside        caseTree
	expected       []byte
	hasExpected    bool
}

func loadCase(dir string) (loadedCase, error) {
	name := filepath.Base(dir)
	if !caseNamePattern.MatchString(name) {
		return loadedCase{}, fmt.Errorf("case folder %q must be named with lower-case letters, digits and hyphens", name)
	}
	present, err := caseFolderEntries(dir, name)
	if err != nil {
		return loadedCase{}, err
	}
	loaded := loadedCase{name: name}
	if loaded.spec, err = readCaseSpec(dir, name, present); err != nil {
		return loadedCase{}, err
	}
	if loaded.minSpecVersion, err = parseSpecVersion(loaded.spec.MinSpecVersion); err != nil {
		return loadedCase{}, fmt.Errorf("case %q: %w", name, err)
	}
	if err := loaded.readTrees(dir, present); err != nil {
		return loadedCase{}, err
	}
	if err := checkFoldedNames(loaded.repo, loaded.spec); err != nil {
		return loadedCase{}, fmt.Errorf("case %q: %w", name, err)
	}
	if err := addDeclaredFiles(loaded.spec, loaded.repo); err != nil {
		return loadedCase{}, fmt.Errorf("case %q: %w", name, err)
	}
	leadsOutside, err := validateLinks(loaded.spec, loaded.repo, loaded.outside)
	if err != nil {
		return loadedCase{}, fmt.Errorf("case %q: %w", name, err)
	}
	if loaded.spec.OutsideRoot && !leadsOutside {
		return loadedCase{}, fmt.Errorf("case %q sets outside_root but no link leads into outside/", name)
	}
	if present[expectedFile] {
		loaded.expected, err = os.ReadFile(filepath.Join(dir, expectedFile))
		loaded.hasExpected = err == nil
	}
	return loaded, err
}
