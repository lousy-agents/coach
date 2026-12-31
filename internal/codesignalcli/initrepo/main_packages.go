package initrepo

import (
	"go/parser"
	"go/token"
	"io/fs"
	"slices"

	"github.com/lousy-agents/coach/internal/policyproposal"
)

// withMainPackages returns the files with Main set where the package clause says main. A file whose clause cannot be
// read is left unmarked, so that no rule is called compiler-enforced on its account.
func withMainPackages(snapshot fs.FS, files []policyproposal.File) []policyproposal.File {
	marked := slices.Clone(files)
	for i := range marked {
		marked[i].Main = declaresMain(snapshot, marked[i].Path)
	}
	return marked
}

func declaresMain(snapshot fs.FS, file string) bool {
	content, err := fs.ReadFile(snapshot, file)
	if err != nil {
		return false
	}
	parsed, err := parser.ParseFile(token.NewFileSet(), file, content, parser.PackageClauseOnly)
	return err == nil && parsed.Name.Name == "main"
}
