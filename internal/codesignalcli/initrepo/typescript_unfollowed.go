package initrepo

import (
	"io/fs"
	"path"
	"slices"
	"strings"

	"github.com/lousy-agents/coach/internal/policyproposal"
	"github.com/lousy-agents/coach/pkg/projectmodel"
)

// byNameImports is what the model shows about importing the repository's packages by name.
type byNameImports struct {
	snapshot fs.FS
	dirs     map[string]string
	// reached is the text of the imports that the model led to a file.
	reached []string
	unseen  map[string]bool
}

// unfollowedImports marks on each file the packages it imports by name where the model does not lead to their source,
// and returns the packages that a scan would not see imported by name.
func unfollowedImports(snapshot fs.FS, model projectmodel.Model, files []policyproposal.File, packages map[string]manifest) ([]policyproposal.File, []policyproposal.UnfollowedPackage) {
	seen := byNameImports{snapshot: snapshot, dirs: map[string]string{}, unseen: map[string]bool{}}
	for dir, found := range packages {
		seen.dirs[found.Name] = dir
	}
	product := map[string]bool{}
	for _, file := range files {
		product[file.Path] = !policyproposal.InSideFolder(path.Dir(file.Path))
	}
	unseenBy := map[string][]string{}
	for _, edge := range model.ImportEdges {
		file := strings.TrimPrefix(edge.From, "file:")
		if edge.Resolution == "snapshot" {
			seen.reached = append(seen.reached, seen.statementAt(file, edge.Site))
		} else if name, ok := seen.named(edge.To); ok {
			// An example, script, test or declaration file may have settings of its own, and what it cannot reach says
			// nothing about whether a scan sees the product import a package.
			seen.unseen[name] = seen.unseen[name] || product[file]
			unseenBy[file] = append(unseenBy[file], seen.dirs[name])
		}
	}
	marked := slices.Clone(files)
	for i, file := range marked {
		marked[i].Unseen = slices.DeleteFunc(unseenBy[file.Path], func(dir string) bool { return dir == file.Package })
	}
	return marked, seen.unfollowed(packages)
}

// named is the repository package that an edge which reached no file names, directly or by a subpath.
func (b byNameImports) named(to string) (string, bool) {
	_, specifier, _ := strings.Cut(to, ":")
	for name := range b.dirs {
		if (specifier == name || strings.HasPrefix(specifier, name+"/")) && !namesAsset(specifier) {
			return name, true
		}
	}
	return "", false
}

// namesAsset is whether an import is of a file that holds no code, which no layer rule is about.
func namesAsset(specifier string) bool {
	return slices.Contains([]string{".css", ".scss", ".json", ".svg", ".png"}, path.Ext(specifier))
}

// unfollowed is the packages that some import by name does not reach, and those with an entry point that no import
// has shown to be reached and that does not lead to committed source.
func (b byNameImports) unfollowed(packages map[string]manifest) []policyproposal.UnfollowedPackage {
	var unfollowed []policyproposal.UnfollowedPackage
	for dir, found := range packages {
		if b.unseen[found.Name] || !found.leadsToSource(b.snapshot, dir, b.reaches(found.Name)) {
			unfollowed = append(unfollowed, policyproposal.UnfollowedPackage{Name: found.Name, Dir: dir, Imported: b.unseen[found.Name]})
		}
	}
	slices.SortFunc(unfollowed, func(x, y policyproposal.UnfollowedPackage) int { return strings.Compare(x.Dir, y.Dir) })
	return unfollowed
}
