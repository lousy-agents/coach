package sourcescope

import (
	"io"
	"os"
	"path/filepath"
	"syscall"
)

// maxPackageManifestBytes is the size past which a package.json is not read. It is the cap the project analysis applies
// to a config it forwards (maxTSSidecarExtendsConfigBytes in pkg/projectmodel), so both readers stop at the same size.
const maxPackageManifestBytes = 1 << 20

// readManifestWithinSnapshot reads the package.json at path, or reports false when it is not there or is not safe to
// read. The project analysis reads the committed tree, where a symlink is only its link text, so a package.json that is
// a symlink is not read at all. Otherwise the file has to resolve to a path inside the snapshot, is opened through a
// handle confined to the snapshot without blocking, and has to be a regular file of at most maxPackageManifestBytes as
// the open handle reports it. A device or a FIFO is therefore never read from, and a file replaced between the check and
// the open is not followed out of the snapshot.
func readManifestWithinSnapshot(snapshotRoot, path string) ([]byte, bool) {
	if link, err := os.Lstat(path); err != nil || !link.Mode().IsRegular() {
		return nil, false
	}
	resolvedRoot, err := filepath.EvalSymlinks(snapshotRoot)
	if err != nil {
		return nil, false
	}
	resolved, ok := withinSnapshot(resolvedRoot, path)
	if !ok {
		return nil, false
	}
	rel, err := filepath.Rel(resolvedRoot, resolved)
	if err != nil {
		return nil, false
	}
	root, err := os.OpenRoot(resolvedRoot)
	if err != nil {
		return nil, false
	}
	defer func() { _ = root.Close() }()
	file, err := root.OpenFile(rel, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, false
	}
	defer func() { _ = file.Close() }()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() > maxPackageManifestBytes {
		return nil, false
	}
	data, err := io.ReadAll(io.LimitReader(file, maxPackageManifestBytes+1))
	if err != nil || len(data) > maxPackageManifestBytes {
		return nil, false
	}
	return data, true
}
