package conformance

import (
	"fmt"
	"path"
	"slices"
	"strings"
)

// targetWalk resolves link targets one segment at a time, as the kernel does, from the link's folder. A ".." may
// never rise above repo/, except straight into outside/ in an outside-root case, and never above outside/; it may
// only leave a folder the case has, because the two stages disagree about leaving one that does not exist. A target
// that steps through another declared link is refused, because where it lands then depends on that link.
type targetWalk struct {
	declared    map[string]bool
	folders     map[string]map[string]bool
	outsideRoot bool
	// repoNames maps each folded repo path to the path itself, to catch a target that names one by another case or
	// Unicode form.
	repoNames map[string]string
}

// targetCursor is where a walk has got to: the case folder it is in and the folders below that folder's root.
type targetCursor struct {
	realm string
	stack []string
}

func (c targetCursor) path() string {
	return strings.Join(c.stack, "/")
}

// resolve returns the case folder the target lands in: repo or outside.
func (w targetWalk) resolve(link declaredLink) (string, error) {
	if err := checkTargetText(link); err != nil {
		return "", err
	}
	cursor := targetCursor{realm: repoFolder, stack: pathSegments(path.Dir(link.Path))}
	parts := strings.Split(link.Target, "/")
	for i := 0; i < len(parts); i++ {
		next, skip, err := w.step(link, cursor, parts, i)
		if err != nil {
			return "", err
		}
		cursor, i = next, i+skip
	}
	return cursor.realm, w.checkTargetName(link, cursor)
}

// checkTargetName refuses a target in repo/ that names an existing path by another case or Unicode form: it resolves
// on a folding file system and not on Linux.
func (w targetWalk) checkTargetName(link declaredLink, cursor targetCursor) error {
	named := cursor.path()
	existing, found := w.repoNames[foldName(named)]
	if cursor.realm != repoFolder || !found || existing == named {
		return nil
	}
	return fmt.Errorf("link %q names %q, which differs only in case or Unicode form from %q", link.Path, named, existing)
}

// step takes the target's i-th segment and returns where that leaves the walk and how many more segments it used.
func (w targetWalk) step(link declaredLink, cursor targetCursor, parts []string, i int) (targetCursor, int, error) {
	if cursor.realm == repoFolder && w.declared[cursor.path()] {
		return cursor, 0, fmt.Errorf("link %q leads through link %q, so where it lands cannot be checked", link.Path, cursor.path())
	}
	switch parts[i] {
	case "":
		return cursor, 0, fmt.Errorf("link %q has an empty segment in its target", link.Path)
	case ".":
		return cursor, 0, nil
	case "..":
		return w.stepUp(link, cursor, parts, i)
	}
	return targetCursor{realm: cursor.realm, stack: append(slices.Clone(cursor.stack), parts[i])}, 0, nil
}

func (w targetWalk) stepUp(link declaredLink, cursor targetCursor, parts []string, i int) (targetCursor, int, error) {
	if len(cursor.stack) == 0 {
		if !w.entersOutside(cursor.realm, parts, i) {
			return cursor, 0, w.leavesError(link)
		}
		return targetCursor{realm: outsideDir}, 1, nil
	}
	if !w.folders[cursor.realm][cursor.path()] {
		return cursor, 0, fmt.Errorf("link %q steps back out of %q, which is not a folder in the case", link.Path, cursor.path())
	}
	return targetCursor{realm: cursor.realm, stack: cursor.stack[:len(cursor.stack)-1]}, 0, nil
}

// entersOutside reports whether a ".." at the top of repo/ goes straight into outside/, which only an outside-root
// case allows.
func (w targetWalk) entersOutside(realm string, parts []string, i int) bool {
	return w.outsideRoot && realm == repoFolder && i+1 < len(parts) && parts[i+1] == outsideDir
}

func (w targetWalk) leavesError(link declaredLink) error {
	if w.outsideRoot {
		return fmt.Errorf("link %q leads to %q, outside repo/ and outside/", link.Path, link.Target)
	}
	return fmt.Errorf("link %q leads to %q, outside repo/", link.Path, link.Target)
}

func pathSegments(dir string) []string {
	if dir == "." {
		return nil
	}
	return strings.Split(dir, "/")
}
