package initrepo

import (
	"go/parser"
	"go/token"
	"io/fs"

	"github.com/lousy-agents/coach/internal/policyproposal"
)

// markMainPackages sets Main on each file whose package clause says main. A file whose clause cannot be read is left
// unmarked, so that no rule is called compiler-enforced on its account.
func markMainPackages(snapshot fs.FS, files []policyproposal.File) {
	for i := range files {
		files[i].Main = declaresMain(snapshot, files[i].Path)
	}
}

func declaresMain(snapshot fs.FS, file string) bool {
	content, err := fs.ReadFile(snapshot, file)
	if err != nil {
		return false
	}
	parsed, err := parser.ParseFile(token.NewFileSet(), file, content, parser.PackageClauseOnly)
	return err == nil && parsed.Name.Name == "main"
}
