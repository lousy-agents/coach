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
		ambiguousSeen:   map[string]bool{},
	}
	for _, w := range mapKeysSorted(d.Workspaces) {
		resolution.resolveWorkspace(d, w)
	}
	return resolution.diagnostics, resolution.validWorkspaces
}

type useDirectiveResolution struct {
	diagnostics     []Diagnostic
	validWorkspaces map[string]bool
	ambiguousSeen   map[string]bool
}

func (r *useDirectiveResolution) resolveWorkspace(d *goProjectDiscovery, w string) {
	ws := workspaceUseResolution{useDirectiveResolution: r, seen: map[string]bool{}}
	for _, use := range d.Workspaces[w].Use {
		ws.resolveUse(d, w, use.Path)
	}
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
	if resolved != w && d.Workspaces[resolved] != nil && !ws.ambiguousSeen[resolved] {
		ws.ambiguousSeen[resolved] = true
		ws.diagnostics = append(ws.diagnostics, Diagnostic{Code: DiagRootAmbiguous, Path: resolved, Message: nestedWorkspaceMessage(w, resolved)})
	}
	if _, ok := d.Modules[resolved]; ok {
		ws.validWorkspaces[w] = true
	}
}

func nestedWorkspaceMessage(w, dir string) string {
	holder := path.Join(w, "go.work")
	nested := path.Join(dir, "go.work")
	target := dir
	places := "at the root and inside " + dir
	if dir == "." {
		target = "the root"
		places = "at the root"
	}
	return fmt.Sprintf("the use entry in %s names %s, which holds its own go.work (%s), so which module owns the packages under %s is ambiguous. The files under %s are still analysed; only their attribution is ambiguous. Removing the use entry, or %s, clears this diagnostic. Either edit can break the build, so run go build ./... %s after it. Without --worktree, Coach reads go.work from the committed HEAD, so an uncommitted edit leaves this diagnostic unchanged: commit the edit before you rerun, or rerun with --worktree, which reads uncommitted edits.", holder, target, nested, target, target, nested, places)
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
