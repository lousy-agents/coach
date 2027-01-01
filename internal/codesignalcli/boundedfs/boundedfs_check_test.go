//go:build unix

package boundedfs

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

func TestCheckReadableAcceptsALargeRegularFile(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "big"), strings.Repeat("x", 4096))

	mustSucceed(t, CheckReadable(root, "big"))
}

func TestCheckReadableRefusesAFIFOWithoutBlocking(t *testing.T) {
	root := t.TempDir()
	mustSucceed(t, syscall.Mkfifo(filepath.Join(root, "pipe"), 0o644))

	if err := CheckReadable(root, "pipe"); !errors.Is(err, ErrNotRegular) {
		t.Errorf("got %v, want ErrNotRegular", err)
	}
}

func TestCheckReadableRefusesASymlinkToADevice(t *testing.T) {
	root := t.TempDir()
	mustSucceed(t, os.Symlink("/dev/zero", filepath.Join(root, "device")))

	if err := CheckReadable(root, "device"); err == nil {
		t.Error("a symlink to a device was readable")
	}
}
