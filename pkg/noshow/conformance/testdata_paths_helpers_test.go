package conformance

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	modzip "golang.org/x/mod/zip"
)

// testdataControlFiles are the only files testdata holds beside cases/.
var testdataControlFiles = map[string]bool{".gitignore": true, ".gitattributes": true}

// testdataPathProblems names every path under root that a Go module zip would refuse or leave out, as
// golang.org/x/mod/zip decides, and every path git would treat specially or that should never be committed. An
// invalid path breaks the zip of every coach version that holds it, and a path left out is missing from the module a
// consumer downloads. Such files belong in case.json's files instead.
func testdataPathProblems(root string) []string {
	problems := moduleZipProblems(root)
	err := filepath.WalkDir(root, func(diskPath string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		rel, err := filepath.Rel(root, diskPath)
		problems = append(problems, gitPathProblems(filepath.ToSlash(rel))...)
		return err
	})
	if err != nil {
		problems = append(problems, err.Error())
	}
	return problems
}

// moduleZipProblems checks root as golang.org/x/mod/zip checks coach's module: it copies root to its place in a
// scratch module that holds coach's go.mod, because the zip's rules, such as which vendor files it keeps, depend on the
// module's go line and on the paths' place in the module.
func moduleZipProblems(root string) []string {
	module, err := scratchModule(root)
	if err != nil {
		return []string{err.Error()}
	}
	defer os.RemoveAll(module)
	checked, err := modzip.CheckDir(module)
	problems := zipEntryProblems(module, checked)
	if err != nil && len(problems) == 0 {
		problems = append(problems, err.Error())
	}
	return problems
}

func zipEntryProblems(module string, checked modzip.CheckedFiles) []string {
	var problems []string
	for _, invalid := range checked.Invalid {
		problems = append(problems, fmt.Sprintf("%s is invalid in a module zip: %v", relToRoot(module, invalid.Path), invalid.Err))
	}
	for _, omitted := range checked.Omitted {
		problems = append(problems, fmt.Sprintf("%s is left out of a module zip: %v", relToRoot(module, omitted.Path), omitted.Err))
	}
	if checked.SizeError != nil {
		problems = append(problems, checked.SizeError.Error())
	}
	return problems
}

// relToRoot shows a path golang.org/x/mod/zip reported, which it joins onto the scratch module, relative to testdata.
func relToRoot(module, reported string) string {
	if rel, err := filepath.Rel(filepath.Join(module, filepath.FromSlash(testdataInModule)), reported); err == nil {
		return filepath.ToSlash(rel)
	}
	return filepath.ToSlash(reported)
}

// gitPathProblems keeps the rules git, not the module zip, makes: a nested .gitignore or .gitattributes would apply
// to this repository, a file outside cases/ has no place here, and a name for secrets or system clutter is one the
// testdata .gitignore keeps out, so it would pass here and be missing in CI.
func gitPathProblems(rel string) []string {
	base := path.Base(rel)
	switch {
	case testdataControlFiles[rel]:
		return nil
	case !strings.HasPrefix(rel, "cases/"):
		return []string{rel + " is outside cases/; testdata holds only cases/ and its .gitignore and .gitattributes"}
	case testdataControlFiles[base]:
		return []string{rel + " would change what git keeps here; declare it in case.json's files"}
	case base == ".env" || base == ".DS_Store" || base == "Thumbs.db" || strings.HasSuffix(base, ".swp") || strings.HasSuffix(base, "~"):
		return []string{rel + " is a name for secrets or system clutter; declare a stand-in in case.json's files"}
	}
	return nil
}
