package initrepo

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"path"

	"github.com/lousy-agents/coach/internal/codesignalcli/revisionfs"
	"github.com/lousy-agents/coach/internal/policyproposal"
)

// withPackages sets on each file the npm package below the repository root that holds it, as committed at HEAD.
func (r *Repository) withPackages(files []policyproposal.File) ([]policyproposal.File, error) {
	snapshot, err := revisionfs.New(r.root, r.revision)
	if err != nil {
		return nil, fmt.Errorf("reading the HEAD snapshot: %w", err)
	}
	defer revisionfs.Release(snapshot)

	packages := packageFinder{snapshot: snapshot, found: map[string]string{}}
	placed := make([]policyproposal.File, len(files))
	for i, file := range files {
		file.Package = packages.holding(path.Dir(file.Path))
		placed[i] = file
	}
	return placed, nil
}

type packageFinder struct {
	snapshot fs.FS
	found    map[string]string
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
	var manifest struct {
		Name       string          `json:"name"`
		Workspaces json.RawMessage `json:"workspaces"`
	}
	if json.Unmarshal(content, &manifest) != nil || manifest.Name == "" || manifest.Workspaces != nil {
		return false
	}
	_, err = fs.Stat(p.snapshot, path.Join(dir, "pnpm-workspace.yaml"))
	return err != nil
}
