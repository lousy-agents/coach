package sourcescope

import (
	"io"
	"os"
	"path/filepath"
)

// maxPackageManifestBytes is the size past which a package.json is not read. It is the cap the project analysis applies
// to a config it forwards (maxTSSidecarExtendsConfigBytes in pkg/projectmodel), so both readers stop at the same size.
const maxPackageManifestBytes = 1 << 20

// readManifestWithinSnapshot reads the package.json at path, or reports false when it is not there or is not safe to
// read: it has to resolve, through any symlinks, to a regular file inside the snapshot, and be no larger than
// maxPackageManifestBytes. A committed symlink must not make the scan read a file on the host (a package.json
// symlinked to /dev/zero grew the process until the host killed it), and a FIFO is never opened because opening it
// blocks.
func readManifestWithinSnapshot(snapshotRoot, path string) ([]byte, bool) {
	resolvedRoot, err := filepath.EvalSymlinks(snapshotRoot)
	if err != nil {
		return nil, false
	}
	resolved, ok := withinSnapshot(resolvedRoot, path)
	if !ok {
		return nil, false
	}
	info, err := os.Stat(resolved)
	if err != nil || !info.Mode().IsRegular() || info.Size() > maxPackageManifestBytes {
		return nil, false
	}
	file, err := os.Open(resolved)
	if err != nil {
		return nil, false
	}
	defer file.Close()
	// The size was read before the open, so the read is bounded again: a file that grew in between is not read whole.
	data, err := io.ReadAll(io.LimitReader(file, maxPackageManifestBytes+1))
	if err != nil || len(data) > maxPackageManifestBytes {
		return nil, false
	}
	return data, true
}
