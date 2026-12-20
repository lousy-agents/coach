package conformance

import (
	"fmt"
	"io/fs"
)

// checkStagedLinks confirms that a stage holds each declared link, as a link, with its declared target. A case with
// links then fails if staging drops them, even while no rule reads links yet.
func checkStagedLinks(fsys fs.FS, links []declaredLink) error {
	for _, link := range links {
		target, err := fs.ReadLink(fsys, link.Path)
		if err != nil {
			return fmt.Errorf("link %q was not staged: %w", link.Path, err)
		}
		if target != link.Target {
			return fmt.Errorf("link %q was staged pointing to %q, not %q", link.Path, target, link.Target)
		}
	}
	return nil
}
