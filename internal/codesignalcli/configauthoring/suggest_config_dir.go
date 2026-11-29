package configauthoring

import (
	"fmt"
	"os"
	"path/filepath"
)

// EnsureDefaultSuggestConfigDir creates the single .lousy-agents directory
// at the repository root when it is missing. It is the one mkdir a
// create-only suggestion write may perform, and only for that implicit
// default destination: checkOutputParents still rejects a missing parent of
// an explicit --output and never creates one. A symlink at .lousy-agents is
// rejected and not followed.
//
// It creates first and inspects only when that fails, so a directory or
// symlink another process makes in between is judged, not reported as a
// failed create.
func EnsureDefaultSuggestConfigDir(repositoryRootDir string) error {
	dir := filepath.Join(repositoryRootDir, defaultSuggestConfigDir)
	mkdirErr := os.Mkdir(dir, 0o755)
	if mkdirErr == nil {
		return nil
	}
	info, err := os.Lstat(dir)
	switch {
	case err != nil && !os.IsNotExist(err):
		return unwrapPathError(defaultSuggestConfigDir, err)
	case err != nil:
		return unwrapPathError(DefaultSuggestConfigRel, mkdirErr)
	case info.Mode()&os.ModeSymlink != 0:
		return fmt.Errorf("parent path component %q is a symlink", defaultSuggestConfigDir)
	case !info.IsDir():
		return fmt.Errorf("parent path component %q is not a directory", defaultSuggestConfigDir)
	default:
		return nil
	}
}
