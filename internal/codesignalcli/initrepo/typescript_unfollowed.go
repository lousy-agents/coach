package initrepo

import (
	"io/fs"
	"path"
	"slices"
	"strings"

	"github.com/lousy-agents/coach/internal/policyproposal"
	"github.com/lousy-agents/coach/pkg/projectmodel"
)

// byNameImports is what the model and the configuration show about importing the repository's packages by name.
type byNameImports struct {
	snapshot fs.FS
	declared declarations
	// dirs is each name a package can be imported by, with its directory.
	dirs map[string]string
	// reached is the text of the imports that the model led to a file.
	reached []string
	// unseen holds the packages that the product imports by a name the model led to no file.
	unseen map[string]bool
}

// unfollowedImports marks on each file what it imports that the model does not lead to source, and returns the
// packages that a scan would not see imported by every name they have.
func unfollowedImports(snapshot fs.FS, declared declarations, model projectmodel.Model, files []policyproposal.File, packages map[string]manifest) ([]policyproposal.File, []policyproposal.UnfollowedPackage) {
	seen := byNameImports{snapshot: snapshot, declared: declared, dirs: declared.otherNames(packages), unseen: map[string]bool{}}
	otherwiseNamed := declared.builtThroughPaths(snapshot, packages)
	for _, dir := range seen.dirs {
		otherwiseNamed[dir] = true
	}
	for dir, found := range packages {
		seen.dirs[found.Name] = dir
	}
	marked := slices.Clone(files)
	at := map[string]int{}
	for i, file := range marked {
		at[file.Path] = i
	}
	for _, edge := range model.ImportEdges {
		file := strings.TrimPrefix(edge.From, "file:")
		if edge.Resolution == "snapshot" {
			seen.reached = append(seen.reached, seen.statementAt(file, edge.Site))
		} else if i, product := at[file]; product {
			_, specifier, _ := strings.Cut(edge.To, ":")
			seen.note(&marked[i], specifier, packages)
		}
	}
	return marked, seen.unfollowed(packages, otherwiseNamed)
}

// note records on file what an import that reached no file may be of.
func (b byNameImports) note(file *policyproposal.File, specifier string, packages map[string]manifest) {
	if namesAsset(specifier) {
		return
	}
	dir, named := b.named(specifier)
	if strings.HasPrefix(specifier, ".") {
		dir, named = packageHolding(path.Join(path.Dir(file.Path), specifier), packages)
		if !named {
			return
		}
	}
	switch {
	case !named:
		if !b.declared.suppliedElsewhere(path.Dir(file.Path), specifier) {
			file.Untraced = append(file.Untraced, specifier)
		}
	case dir != file.Package:
		file.Unseen = append(file.Unseen, dir)
		// An example or script may have settings of its own, and what it cannot reach says nothing about whether a
		// scan sees the product import a package.
		b.unseen[dir] = b.unseen[dir] || !policyproposal.InSideFolder(path.Dir(file.Path))
	}
}

// named is the repository package that a specifier names, directly or by a subpath.
func (b byNameImports) named(specifier string) (string, bool) {
	return packageNamed(specifier, b.dirs)
}

func packageHolding(file string, packages map[string]manifest) (string, bool) {
	for dir := file; dir != "."; dir = path.Dir(dir) {
		if _, ok := packages[dir]; ok {
			return dir, true
		}
	}
	return "", false
}

// namesAsset is whether an import is of a file that holds no code, which no layer rule is about.
func namesAsset(specifier string) bool {
	return slices.Contains([]string{".css", ".scss", ".json", ".svg", ".png"}, path.Ext(specifier))
}

// unfollowed is the packages that the product imports by a name that reaches no source, those with another name
// that cannot be followed, and those with an entry point that no import has shown to be reached and that does not
// lead to committed source.
func (b byNameImports) unfollowed(packages map[string]manifest, otherwiseNamed map[string]bool) []policyproposal.UnfollowedPackage {
	var unfollowed []policyproposal.UnfollowedPackage
	for dir, found := range packages {
		if b.unseen[dir] || otherwiseNamed[dir] || !found.leadsToSource(b.snapshot, dir, b.reaches(found.Name)) {
			unfollowed = append(unfollowed, policyproposal.UnfollowedPackage{Name: found.Name, Dir: dir, Imported: b.unseen[dir] || otherwiseNamed[dir]})
		}
	}
	slices.SortFunc(unfollowed, func(x, y policyproposal.UnfollowedPackage) int { return strings.Compare(x.Dir, y.Dir) })
	return unfollowed
}
