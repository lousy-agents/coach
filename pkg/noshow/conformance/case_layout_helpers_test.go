package conformance

import (
	"fmt"
	"path/filepath"
)

func (c *loadedCase) checkTreeFolders(present map[string]bool) error {
	switch {
	case c.spec.EmptyTree && present[repoFolder]:
		return fmt.Errorf("case %q sets empty_tree but has a repo/ folder", c.name)
	case c.spec.EmptyTree && len(c.spec.Links) > 0:
		return fmt.Errorf("case %q sets empty_tree but declares links", c.name)
	case c.spec.EmptyTree && len(c.spec.Files) > 0:
		return fmt.Errorf("case %q sets empty_tree but declares files", c.name)
	case !c.spec.EmptyTree && !present[repoFolder] && len(c.spec.Files) == 0:
		return fmt.Errorf("case %q has no repo/ folder; set empty_tree for an empty tree", c.name)
	case c.spec.OutsideRoot && !present[outsideDir]:
		return fmt.Errorf("case %q sets outside_root but has no outside/ folder", c.name)
	case !c.spec.OutsideRoot && present[outsideDir]:
		return fmt.Errorf("case %q has an outside/ folder but does not set outside_root", c.name)
	}
	return nil
}

func (c *loadedCase) readTrees(dir string, present map[string]bool) error {
	if err := c.checkTreeFolders(present); err != nil {
		return err
	}
	c.repo, c.outside = newCaseTree(), newCaseTree()
	var err error
	if present[repoFolder] {
		c.repo, err = readCaseTree(filepath.Join(dir, repoFolder), repoFolder)
	}
	if err == nil && present[outsideDir] {
		c.outside, err = readCaseTree(filepath.Join(dir, outsideDir), outsideDir)
	}
	if err != nil {
		return fmt.Errorf("case %q: %w", c.name, err)
	}
	return nil
}
