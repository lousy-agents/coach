package initrepo

import (
	"io/fs"
	"path"
	"slices"
	"strconv"
	"strings"

	"github.com/lousy-agents/coach/internal/policyproposal"
	"github.com/lousy-agents/coach/pkg/projectmodel"
)

// byNameImports is what the model shows about importing the repository's packages by name.
type byNameImports struct {
	snapshot fs.FS
	dirs     map[string]string
	followed map[string]bool
	unseen   map[string]bool
}

// unfollowedImports marks on each file the packages it imports by name where the model does not lead to their source,
// and returns the packages that a scan would not see imported by name.
func unfollowedImports(snapshot fs.FS, model projectmodel.Model, files []policyproposal.File, packages map[string]manifest) ([]policyproposal.File, []policyproposal.UnfollowedPackage) {
	seen := byNameImports{snapshot: snapshot, dirs: map[string]string{}, followed: map[string]bool{}, unseen: map[string]bool{}}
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
			seen.noteFollowed(file, edge.Site)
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

// noteFollowed records the packages whose name is written on the import at site, which the model led to a file.
func (b byNameImports) noteFollowed(file, site string) {
	statement := b.statementAt(file, site)
	for name := range b.dirs {
		for _, quote := range []string{`'`, `"`, "`"} {
			if strings.Contains(statement, quote+name+quote) || strings.Contains(statement, quote+name+"/") {
				b.followed[name] = true
			}
		}
	}
}

// statementAt is the text from the site's line to the first line that holds a quoted specifier.
func (b byNameImports) statementAt(file, site string) string {
	_, position, _ := strings.Cut(site, ":")
	number, _, _ := strings.Cut(position, ":")
	line, err := strconv.Atoi(number)
	content, readErr := fs.ReadFile(b.snapshot, file)
	if err != nil || readErr != nil || line < 1 {
		return ""
	}
	lines := strings.Split(string(content), "\n")
	for _, text := range lines[min(line-1, len(lines)):] {
		if strings.ContainsAny(text, "'\"`") {
			return text
		}
	}
	return ""
}

// unfollowed is the packages that some import by name does not reach, and those no import has shown to be reached
// whose manifest does not lead to committed source.
func (b byNameImports) unfollowed(packages map[string]manifest) []policyproposal.UnfollowedPackage {
	var unfollowed []policyproposal.UnfollowedPackage
	for dir, found := range packages {
		if b.unseen[found.Name] || !b.followed[found.Name] && !found.leadsToSource(b.snapshot, dir) {
			unfollowed = append(unfollowed, policyproposal.UnfollowedPackage{Name: found.Name, Dir: dir, Imported: b.unseen[found.Name]})
		}
	}
	slices.SortFunc(unfollowed, func(x, y policyproposal.UnfollowedPackage) int { return strings.Compare(x.Dir, y.Dir) })
	return unfollowed
}
