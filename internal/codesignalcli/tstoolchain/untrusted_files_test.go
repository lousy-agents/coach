//go:build unix

package tstoolchain

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func untrustedFile(t *testing.T, path, shape string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	var err error
	if shape == "fifo" {
		err = syscall.Mkfifo(path, 0o644)
	} else {
		err = os.Symlink("/dev/zero", path)
	}
	if err != nil {
		t.Fatal(err)
	}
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

func TestUntrustedFilesAreReadAsUnreadableAndNeverBlockOrGrow(t *testing.T) {
	for _, shape := range []string{"fifo", "device symlink"} {
		t.Run(shape, func(t *testing.T) {
			dir := t.TempDir()
			untrustedFile(t, filepath.Join(dir, "package.json"), shape)
			untrustedFile(t, filepath.Join(dir, "node_modules", "typescript", "package.json"), shape)
			untrustedFile(t, filepath.Join(dir, "mise.toml"), shape)

			within(t, func() {
				if _, unreadable := readPackageJSONTypescriptFields(dir); !unreadable {
					t.Error("package.json that is not a regular file was read")
				}
				if _, _, unreadable := readInstalledTypescriptVersion(dir); !unreadable {
					t.Error("the installed compiler's package.json that is not a regular file was read")
				}
				if _, ok := readMiseProjectConfigFile(dir); ok {
					t.Error("the mise.toml hazard scan read a file that is not a regular file")
				}
				if evaluation := evaluateMiseProjectOrigin(nil, dir); evaluation.candidate.Class != ClassUnreadable {
					t.Errorf("mise.toml that is not a regular file: class %q, want %q", evaluation.candidate.Class, ClassUnreadable)
				}
			})
		})
	}
}
