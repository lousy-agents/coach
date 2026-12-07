// Package boundedfs reads a file a repository supplies without being hurt by it. A checkout is untrusted input: the
// path it names can be a symlink to /dev/zero, which has no end; a FIFO, which blocks the open and the read until
// something writes to it; a symlink to a host file that the scan has no business reading; or a file of any size.
package boundedfs

import (
	"errors"
	"fmt"
	"io"
	"os"
	"syscall"
)

// MaxConfigBytes is the size past which a configuration file is not read. It is the cap the project analysis applies to a
// config it forwards.
const MaxConfigBytes = 1 << 20

var (
	// ErrNotRegular is a path that is not a regular file once its symlinks inside the root are followed.
	ErrNotRegular = errors.New("not a regular file")
	// ErrTooLarge is a file past the limit it was read with.
	ErrTooLarge = errors.New("larger than the limit")
)

// ReadFile reads root/name. The open is confined to root, so a symlink that leads out of it is an error, and it never
// blocks, so a FIFO is an error and not a hang. The file has to be a regular file as the open handle reports it, and no
// larger than limit bytes. A file that is not there reports an error for which errors.Is(err, fs.ErrNotExist) holds.
func ReadFile(root, name string, limit int64) ([]byte, error) {
	file, err := open(root, name)
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()
	data, err := io.ReadAll(io.LimitReader(file, limit+1))
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", name, err)
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("%s is over the %d-byte limit: %w", name, limit, ErrTooLarge)
	}
	return data, nil
}

// CheckReadable reports whether root/name can be opened as ReadFile opens it, without reading it: for a file, such as a
// lockfile, that is large and only has to be there.
func CheckReadable(root, name string) error {
	file, err := open(root, name)
	if err != nil {
		return err
	}
	return file.Close()
}

func open(root, name string) (*os.File, error) {
	confined, err := os.OpenRoot(root)
	if err != nil {
		return nil, err
	}
	defer func() { _ = confined.Close() }()
	file, err := confined.OpenFile(name, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, err
	}
	info, err := file.Stat()
	if err != nil {
		_ = file.Close()
		return nil, err
	}
	if !info.Mode().IsRegular() {
		_ = file.Close()
		return nil, fmt.Errorf("%s: %w", name, ErrNotRegular)
	}
	return file, nil
}
