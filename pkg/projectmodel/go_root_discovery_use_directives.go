package projectmodel

import (
	"fmt"
	"path"
	"sort"
	"strings"
)

// resolveUseDirectives walks every discovered go.work's use directives in
// deterministic (sorted-by-directory) order, resolving each entry relative
// to the snapshot root. It returns the DiagRootOutsideSnapshot/
// DiagRootDuplicate/DiagRootAmbiguous diagnostics those entries produce,
// plus the set of workspace directories that resolve at least one entry
// onto a known module directory (used to decide whether the workspace
// itself is emitted as a root).
func (d *goProjectDiscovery) resolveUseDirectives() ([]Diagnostic, map[string]bool) {
	resolution := useDirectiveResolution{
		validWorkspaces: map[string]bool{},
		nestedHolders:   map[string][]string{},
	}
	for _, w := range mapKeysSorted(d.Workspaces) {
		resolution.resolveWorkspace(d, w)
	}
	for _, nested := range mapKeysSorted(resolution.nestedHolders) {
		resolution.diagnostics = append(resolution.diagnostics, Diagnostic{
			Code:    DiagRootAmbiguous,
			Path:    nested,
			Message: nestedWorkspaceMessage(resolution.nestedHolders[nested], nested),
		})
	}
	return resolution.diagnostics, resolution.validWorkspaces
}

type useDirectiveResolution struct {
	diagnostics     []Diagnostic
	validWorkspaces map[string]bool
	nestedHolders   map[string][]string
}

func (r *useDirectiveResolution) resolveWorkspace(d *goProjectDiscovery, w string) {
	ws := workspaceUseResolution{useDirectiveResolution: r, seen: map[string]bool{}}
	for _, use := range d.Workspaces[w].Use {
		ws.resolveUse(d, w, use.Path)
	}
}

// recordNestedHolder notes that the go.work in holder has a use entry for nested, which holds its own go.work. Every such
// holder is kept, so the diagnostic can name each one (#1169).
func (r *useDirectiveResolution) recordNestedHolder(nested, holder string) {
	for _, existing := range r.nestedHolders[nested] {
		if existing == holder {
			return
		}
	}
	r.nestedHolders[nested] = append(r.nestedHolders[nested], holder)
}

type workspaceUseResolution struct {
	*useDirectiveResolution
	seen map[string]bool
}

func (ws *workspaceUseResolution) resolveUse(d *goProjectDiscovery, w, usePath string) {
	resolved := path.Clean(path.Join(w, usePath))
	if resolved == ".." || strings.HasPrefix(resolved, "../") {
		ws.diagnostics = append(ws.diagnostics, Diagnostic{Code: DiagRootOutsideSnapshot, Path: resolved})
		return
	}
	if ws.seen[resolved] {
		ws.diagnostics = append(ws.diagnostics, Diagnostic{Code: DiagRootDuplicate, Path: resolved})
	}
	ws.seen[resolved] = true
	// A use entry that names the workspace's own directory is not ambiguous: the go.work is that workspace's own, so there
	// is no second go.work to choose between (#1169).
	if resolved != w && d.Workspaces[resolved] != nil {
		ws.recordNestedHolder(resolved, w)
	}
	if _, ok := d.Modules[resolved]; ok {
		ws.validWorkspaces[w] = true
	}
}

// nestedWorkspaceMessage names every go.work whose use entry resolves to the nested directory dir, and says what clears
// the diagnostic and which builds to run after each edit.
func nestedWorkspaceMessage(holders []string, dir string) string {
	files := make([]string, 0, len(holders))
	places := make([]string, 0, len(holders)+1)
	for _, w := range holders {
		files = append(files, path.Join(w, "go.work"))
		places = append(places, dirLabel(w))
	}
	places = append(places, dirLabel(dir))
	nested := path.Join(dir, "go.work")
	subject := "the use entry in " + joinNames(files) + " names " + dirLabel(dir)
	if len(files) > 1 {
		subject = "the use entries in " + joinNames(files) + " name " + dirLabel(dir)
	}
	return fmt.Sprintf("%s, which holds its own go.work (%s), so which module owns the packages under %s is ambiguous. The files under %s are still analysed; only their attribution is ambiguous. Removing the use entry from %s, or removing %s, clears this diagnostic. Either edit can break the build, so run go build ./... in %s after it. Without --worktree, Coach reads go.work from the committed HEAD, so an uncommitted edit leaves this diagnostic unchanged: commit the edit before you rerun, or rerun with --worktree, which reads uncommitted edits.",
		subject, nested, dirLabel(dir), dirLabel(dir), joinNames(files), nested, joinNames(places))
}

func dirLabel(dir string) string {
	if dir == "." {
		return "the root"
	}
	return dir
}

func joinNames(names []string) string {
	if len(names) <= 1 {
		return strings.Join(names, "")
	}
	return strings.Join(names[:len(names)-1], ", ") + " and " + names[len(names)-1]
}

// roots returns the deduplicated, sorted set of every module directory plus
// every workspace directory in validWorkspaces (see resolveUseDirectives).
func (d *goProjectDiscovery) roots(validWorkspaces map[string]bool) []string {
	seen := make(map[string]bool, len(d.Modules)+len(validWorkspaces))
	for dir := range d.Modules {
		seen[dir] = true
	}
	for dir := range validWorkspaces {
		seen[dir] = true
	}
	out := make([]string, 0, len(seen))
	for dir := range seen {
		out = append(out, dir)
	}
	sort.Strings(out)
	return out
}
