package conformance

import (
	"fmt"
	"io/fs"
	"path"
	"slices"
	"unicode/utf8"
)

// checkStagedLinks confirms that a stage holds each declared link, as a link, with its declared target. A case with
// links then fails if staging drops them, even while no rule reads links yet.
func checkStagedLinks(fsys fs.FS, links []declaredLink) error {
	for _, link := range links {
		if err := checkStagedLink(fsys, link); err != nil {
			return err
		}
	}
	return nil
}

func checkStagedLink(fsys fs.FS, link declaredLink) error {
	if !utf8.ValidString(link.Path) {
		return checkListedLink(fsys, link.Path)
	}
	target, err := fs.ReadLink(fsys, link.Path)
	if err != nil {
		return fmt.Errorf("link %q was not staged: %w", link.Path, err)
	}
	if target != link.Target {
		return fmt.Errorf("link %q was staged pointing to %q, not %q", link.Path, target, link.Target)
	}
	return nil
}

// checkListedLink confirms that a link whose name is not UTF-8 is listed in its folder as a link. fs.FS cannot open
// such a name, so its target cannot be read back; the runner checks the target from its text before staging.
func checkListedLink(fsys fs.FS, linkPath string) error {
	entries, err := fs.ReadDir(fsys, path.Dir(linkPath))
	if err != nil {
		return fmt.Errorf("link %q was not staged: %w", linkPath, err)
	}
	isLink := func(entry fs.DirEntry) bool {
		return entry.Name() == path.Base(linkPath) && entry.Type()&fs.ModeSymlink != 0
	}
	if !slices.ContainsFunc(entries, isLink) {
		return fmt.Errorf("link %q was not staged as a link", linkPath)
	}
	return nil
}
