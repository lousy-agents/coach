package initrepo

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"path"

	"github.com/lousy-agents/coach/internal/codesignalcli/revisionfs"
	"github.com/lousy-agents/coach/internal/policyproposal"
	"github.com/lousy-agents/coach/pkg/projectmodel"
)

// withPackages sets on each file the npm package below the repository root that holds it, and what it imports by name
// that the model does not follow, both as committed at HEAD.
func (r *Repository) withPackages(model projectmodel.Model, files []policyproposal.File) ([]policyproposal.File, []policyproposal.UnfollowedPackage, error) {
	snapshot, err := revisionfs.New(r.root, r.revision)
	if err != nil {
		return nil, nil, fmt.Errorf("reading the HEAD snapshot: %w", err)
	}
	defer revisionfs.Release(snapshot)

	packages := packageFinder{snapshot: snapshot, found: map[string]string{}, manifests: map[string]manifest{}}
	placed := make([]policyproposal.File, len(files))
	for i, file := range files {
		file.Package = packages.holding(path.Dir(file.Path))
		placed[i] = file
	}
	declared, err := readDeclarations(snapshot)
	if err != nil {
		return nil, nil, fmt.Errorf("reading the manifests at HEAD: %w", err)
	}
	marked, unfollowed := unfollowedImports(snapshot, declared, model, placed, packages.manifests)
	return marked, unfollowed, nil
}

type packageFinder struct {
	snapshot  fs.FS
	found     map[string]string
	manifests map[string]manifest
}

// manifest is what of a package.json says how the package is named and entered.
type manifest struct {
	Name       string          `json:"name"`
	Workspaces json.RawMessage `json:"workspaces"`
	Main       string          `json:"main"`
	Exports    json.RawMessage `json:"exports"`
}

// holding is the nearest package directory at or above dir, "" if none is below the root.
func (p packageFinder) holding(dir string) string {
	if dir == "." {
		return ""
	}
	if pkg, known := p.found[dir]; known {
		return pkg
	}
	pkg := dir
	if !p.isPackage(dir) {
		pkg = p.holding(path.Dir(dir))
	}
	p.found[dir] = pkg
	return pkg
}

// isPackage is whether dir declares a named package that is no workspace root. A package.json with no name only tells
// Node how to read the files beside it.
func (p packageFinder) isPackage(dir string) bool {
	content, err := fs.ReadFile(p.snapshot, path.Join(dir, "package.json"))
	if err != nil {
		return false
	}
	var declared manifest
	if json.Unmarshal(content, &declared) != nil || declared.Name == "" || declared.Workspaces != nil {
		return false
	}
	if _, err = fs.Stat(p.snapshot, path.Join(dir, "pnpm-workspace.yaml")); err == nil {
		return false
	}
	p.manifests[dir] = declared
	return true
}
