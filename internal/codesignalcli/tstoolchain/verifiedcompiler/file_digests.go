package verifiedcompiler

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

// fileDigestsName records what npm installed, after it checked each package
// against the lockfile, so that a later scan can tell a damaged copy.
const fileDigestsName = "coach-files.sha256"

func writeFileDigests(installDir string) error {
	digests, err := fileDigests(installDir)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(installDir, fileDigestsName), digests, 0o600)
}

// cachedAt is installedAt for a copy an earlier run stored: every file must
// still be what was installed.
func cachedAt(dir, version string) (Materialized, bool) {
	found, ok := installedAt(dir, version)
	if !ok {
		return Materialized{}, false
	}
	recorded, err := os.ReadFile(filepath.Join(dir, fileDigestsName))
	if err != nil {
		return Materialized{}, false
	}
	current, err := fileDigests(dir)
	if err != nil || !bytes.Equal(recorded, current) {
		return Materialized{}, false
	}
	return found, true
}

// fileDigests lists node_modules in lexical order, one entry a line.
func fileDigests(installDir string) ([]byte, error) {
	var out bytes.Buffer
	modules := os.DirFS(filepath.Join(installDir, "node_modules"))
	err := fs.WalkDir(modules, ".", func(name string, entry fs.DirEntry, err error) error {
		switch {
		case err != nil || entry.IsDir():
			return err
		case !entry.Type().IsRegular():
			target, err := fs.ReadLink(modules, name)
			fmt.Fprintf(&out, "link %q %q\n", name, target)
			return err
		}
		file, err := modules.Open(name)
		if err != nil {
			return err
		}
		defer file.Close()
		digest := sha256.New()
		if _, err := io.Copy(digest, file); err != nil {
			return err
		}
		fmt.Fprintf(&out, "%x %q\n", digest.Sum(nil), name)
		return nil
	})
	return out.Bytes(), err
}

// RecordFileDigests makes Ensure accept the copy in installDir as it now is,
// for a spec about how the analyzer reads a copy that is broken.
func RecordFileDigests(installDir string) error { return writeFileDigests(installDir) }
