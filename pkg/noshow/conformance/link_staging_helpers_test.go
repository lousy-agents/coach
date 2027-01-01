package conformance

import (
	"os"
	"path/filepath"
)

func writeLinks(repoDir string, links []declaredLink) error {
	for _, link := range links {
		path := filepath.Join(repoDir, filepath.FromSlash(link.Path))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.Symlink(link.Target, path); err != nil {
			return err
		}
	}
	return nil
}
