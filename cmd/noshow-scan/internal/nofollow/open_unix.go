//go:build unix

package nofollow

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/unix"
)

// openFlags never follow a link in the last name, and never wait: opening a named pipe for reading otherwise blocks
// until something writes to it.
const openFlags = unix.O_RDONLY | unix.O_NOFOLLOW | unix.O_NONBLOCK | unix.O_NOCTTY | unix.O_CLOEXEC

type hostRoot struct {
	folder int
	path   string
}

func openHostRoot(path string) (hostRoot, error) {
	folder, err := openat(unix.AT_FDCWD, path, unix.O_RDONLY|unix.O_DIRECTORY|unix.O_NONBLOCK|unix.O_CLOEXEC)
	return hostRoot{folder: folder, path: path}, err
}

func (r hostRoot) close() error { return unix.Close(r.folder) }

// open walks name one segment at a time from the root's descriptor, so that no segment can be a link, even one put
// there during the walk.
func (r hostRoot) open(name string) (*os.File, error) {
	segments := strings.Split(name, "/")
	folder := r.folder
	for _, segment := range segments[:len(segments)-1] {
		next, err := openat(folder, segment, openFlags|unix.O_DIRECTORY)
		r.release(folder)
		if err != nil {
			return nil, err
		}
		folder = next
	}
	last, err := openat(folder, segments[len(segments)-1], openFlags)
	r.release(folder)
	if err != nil {
		return nil, err
	}
	if err := regularOrFolder(last); err != nil {
		_ = unix.Close(last)
		return nil, err
	}
	// The host path lets os.File look up an entry's type on file systems whose listings do not give it.
	return os.NewFile(uintptr(last), filepath.Join(r.path, filepath.FromSlash(name))), nil
}

func (r hostRoot) release(folder int) {
	if folder != r.folder {
		_ = unix.Close(folder)
	}
}

func regularOrFolder(descriptor int) error {
	var stat unix.Stat_t
	if err := unix.Fstat(descriptor, &stat); err != nil {
		return err
	}
	if kind := uint32(stat.Mode) & unix.S_IFMT; kind != unix.S_IFREG && kind != unix.S_IFDIR {
		return errNotRegular
	}
	return unix.SetNonblock(descriptor, false)
}

func openat(folder int, name string, flags int) (int, error) {
	for {
		descriptor, err := unix.Openat(folder, name, flags, 0)
		if !errors.Is(err, unix.EINTR) {
			return descriptor, err
		}
	}
}
