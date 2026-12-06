package projectmodel

import (
	"path"

	"golang.org/x/mod/modfile"
)

// recordGoFile parses the go.mod/go.work file already read at p (data) and
// records the successful module/workspace, or a DiagRootInvalid diagnostic
// on parse failure. base must be "go.mod" or "go.work"; any other value is a
// no-op, since the caller only invokes this after that check.
func (d *goProjectDiscovery) recordGoFile(p, base string, data []byte) {
	dir := path.Dir(p)
	switch base {
	case "go.mod":
		mf, parseErr := modfile.Parse(p, data, nil)
		if parseErr != nil {
			d.Diagnostics = append(d.Diagnostics, Diagnostic{Code: DiagRootInvalid, Path: p, Message: parseErr.Error()})
			d.ModulesSkipped++
			return
		}
		d.Modules[dir] = mf
	case "go.work":
		wf, parseErr := modfile.ParseWork(p, data, nil)
		if parseErr != nil {
			d.Diagnostics = append(d.Diagnostics, Diagnostic{Code: DiagRootInvalid, Path: p, Message: parseErr.Error()})
			return
		}
		d.Workspaces[dir] = wf
	}
}

// hasInvalidRootUnder reports a go.mod or go.work that did not parse at or under a declared root, by the rule filterToRoots
// reads modules with; with no roots declared, every one counts. Nothing under that root is analysed, so a model that read
// every other root still did not read the project the policy declared (#1266). One outside the declared roots is not part
// of that project and stays a diagnostic only.
func (d *goProjectDiscovery) hasInvalidRootUnder(roots []string) bool {
	for _, diagnostic := range d.Diagnostics {
		if diagnostic.Code == DiagRootInvalid && (len(roots) == 0 || rootAllowsDir(roots, path.Dir(diagnostic.Path))) {
			return true
		}
	}
	return false
}
