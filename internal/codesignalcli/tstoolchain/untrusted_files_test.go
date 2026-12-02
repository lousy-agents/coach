//go:build unix

package tstoolchain

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

var untrustedShapes = []string{"fifo", "device symlink"}

// untrustedDir is a directory in which path is a FIFO, or a symlink to a device.
func untrustedDir(t *testing.T, path, shape string) string {
	t.Helper()
	dir := t.TempDir()
	full := filepath.Join(dir, path)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if shape == "fifo" {
		if err := syscall.Mkfifo(full, 0o644); err != nil {
			t.Fatal(err)
		}
		return dir
	}
	if err := os.Symlink("/dev/zero", full); err != nil {
		t.Fatal(err)
	}
	return dir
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

func TestPackageJSONThatIsNotARegularFileIsUnreadable(t *testing.T) {
	eachUntrustedShape(t, func(t *testing.T, shape string) {
		if _, unreadable := readPackageJSONTypescriptFields(untrustedDir(t, "package.json", shape)); !unreadable {
			t.Errorf("%s: read", shape)
		}
	})
}

func TestInstalledCompilerManifestThatIsNotARegularFileIsUnreadable(t *testing.T) {
	eachUntrustedShape(t, func(t *testing.T, shape string) {
		if _, _, unreadable := readInstalledTypescriptVersion(untrustedDir(t, "node_modules/typescript/package.json", shape)); !unreadable {
			t.Errorf("%s: read", shape)
		}
	})
}

func TestMiseTomlThatIsNotARegularFileIsUnreadable(t *testing.T) {
	eachUntrustedShape(t, func(t *testing.T, shape string) {
		dir := untrustedDir(t, "mise.toml", shape)
		if _, ok := readMiseProjectConfigFile(dir); ok {
			t.Errorf("%s: the hazard scan read it", shape)
		}
		if class := evaluateMiseProjectOrigin(CompilerSources{Digests: PublishedDigests}, dir).candidate.Class; class != ClassUnreadable {
			t.Errorf("%s: class %q, want %q", shape, class, ClassUnreadable)
		}
	})
}
