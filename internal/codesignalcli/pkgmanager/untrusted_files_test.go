//go:build unix

package pkgmanager

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

// A file a repository supplies can be a FIFO, or a symlink to a device. None of the reads of one may block or grow, and
// each reads as the file it is not.
func untrustedRoot(t *testing.T, name, shape string) string {
	t.Helper()
	root := t.TempDir()
	path := filepath.Join(root, name)
	var err error
	if shape == "fifo" {
		err = syscall.Mkfifo(path, 0o644)
	} else {
		err = os.Symlink("/dev/zero", path)
	}
	if err != nil {
		t.Fatal(err)
	}
	return root
}

func within(t *testing.T, f func()) {
	t.Helper()
	done := make(chan struct{})
	go func() { f(); close(done) }()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("the read did not return within 5 s")
	}
}

func TestUntrustedFilesAreNeverReadBlockingOrWithoutBound(t *testing.T) {
	for _, shape := range []string{"fifo", "device symlink"} {
		t.Run(shape, func(t *testing.T) {
			within(t, func() {
				if _, _, ok := readPackageManagerField(untrustedRoot(t, "package.json", shape)); ok {
					t.Error("package.json that is not a regular file named a package manager")
				}
				if detail := detectNpmrcHazard(untrustedRoot(t, ".npmrc", shape)); detail != "committed .npmrc could not be read" {
					t.Errorf(".npmrc: %q, want the unreadable hazard", detail)
				}
				if detail := detectBunfigHazard(untrustedRoot(t, "bunfig.toml", shape)); detail != "committed bunfig.toml could not be read" {
					t.Errorf("bunfig.toml: %q, want the unreadable hazard", detail)
				}
				if detail := requireReadableLockfile(untrustedRoot(t, "package-lock.json", shape), KindNPM); detail == "" {
					t.Error("a lockfile that is not a regular file was readable")
				}
			})
		})
	}
}
