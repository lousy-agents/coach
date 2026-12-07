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
var untrustedShapes = []string{"fifo", "device symlink"}

func untrustedRoot(t *testing.T, name, shape string) string {
	t.Helper()
	root := t.TempDir()
	path := filepath.Join(root, name)
	if shape == "fifo" {
		if err := syscall.Mkfifo(path, 0o644); err != nil {
			t.Fatal(err)
		}
		return root
	}
	if err := os.Symlink("/dev/zero", path); err != nil {
		t.Fatal(err)
	}
	return root
}

// eachUntrustedShape runs check for every shape, and fails the test, rather than hanging it, when one does not return.
func eachUntrustedShape(t *testing.T, check func(t *testing.T, shape string)) {
	t.Helper()
	for _, shape := range untrustedShapes {
		done := make(chan struct{})
		go func() { check(t, shape); close(done) }()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Fatalf("%s: the read did not return within 5 s", shape)
		}
	}
}

func TestPackageJSONThatIsNotARegularFileNamesNoPackageManager(t *testing.T) {
	eachUntrustedShape(t, func(t *testing.T, shape string) {
		if _, _, ok := readPackageManagerField(untrustedRoot(t, "package.json", shape)); ok {
			t.Errorf("%s: named a package manager", shape)
		}
	})
}

func TestNpmrcThatIsNotARegularFileIsAHazard(t *testing.T) {
	eachUntrustedShape(t, func(t *testing.T, shape string) {
		if detail := detectNpmrcHazard(untrustedRoot(t, ".npmrc", shape)); detail != "committed .npmrc could not be read" {
			t.Errorf("%s: %q", shape, detail)
		}
	})
}

func TestBunfigThatIsNotARegularFileIsAHazard(t *testing.T) {
	eachUntrustedShape(t, func(t *testing.T, shape string) {
		if detail := detectBunfigHazard(untrustedRoot(t, "bunfig.toml", shape)); detail != "committed bunfig.toml could not be read" {
			t.Errorf("%s: %q", shape, detail)
		}
	})
}

func TestLockfileThatIsNotARegularFileIsNotReadable(t *testing.T) {
	eachUntrustedShape(t, func(t *testing.T, shape string) {
		if requireReadableLockfile(untrustedRoot(t, "package-lock.json", shape), KindNPM) == "" {
			t.Errorf("%s: readable", shape)
		}
	})
}
