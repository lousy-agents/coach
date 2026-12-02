package projectmodel

import (
	"fmt"
	"path"
	"strings"
)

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
