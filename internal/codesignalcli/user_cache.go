package codesignalcli

import "path/filepath"

// userCacheRoot is xdgCacheHome when it is absolute, and otherwise the platform's cache directory. A person whose
// platform directory cannot be used, as when their home is the scanned repository, then has one setting that
// moves the cache on every platform.
func userCacheRoot(xdgCacheHome string, platform func() (string, error)) (string, error) {
	if filepath.IsAbs(xdgCacheHome) {
		return xdgCacheHome, nil
	}
	return platform()
}
