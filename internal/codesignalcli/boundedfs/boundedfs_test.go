//go:build unix

package boundedfs

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// within fails the test, rather than hanging it, when f does not return.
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

func TestReadFileReadsARegularFileAtTheLimitAndNoFurther(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "at"), strings.Repeat("x", 8))
	write(t, filepath.Join(root, "over"), strings.Repeat("x", 9))

	if data, err := ReadFile(root, "at", 8); err != nil || len(data) != 8 {
		t.Errorf("a file of exactly the limit: %d bytes, %v", len(data), err)
	}
	if _, err := ReadFile(root, "over", 8); !errors.Is(err, ErrTooLarge) {
		t.Errorf("a file one byte over the limit: %v, want ErrTooLarge", err)
	}
}

func TestReadFileReportsAFileThatIsNotThereAsNotExist(t *testing.T) {
	if _, err := ReadFile(t.TempDir(), "absent", 8); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("a missing file: %v, want fs.ErrNotExist", err)
	}
}

func TestReadFileNeverBlocksOnAFIFO(t *testing.T) {
	root := t.TempDir()
	if err := syscall.Mkfifo(filepath.Join(root, "pipe"), 0o644); err != nil {
		t.Fatal(err)
	}

	within(t, func() {
		if _, err := ReadFile(root, "pipe", 8); !errors.Is(err, ErrNotRegular) {
			t.Errorf("a FIFO: %v, want ErrNotRegular", err)
		}
	})
}

func TestReadFileNeverFollowsASymlinkOutOfTheRoot(t *testing.T) {
	root, outside := t.TempDir(), t.TempDir()
	write(t, filepath.Join(outside, "host.json"), "{}")
	for name, target := range map[string]string{"to-host-file": filepath.Join(outside, "host.json"), "to-device": "/dev/zero"} {
		if err := os.Symlink(target, filepath.Join(root, name)); err != nil {
			t.Fatal(err)
		}
		within(t, func() {
			if data, err := ReadFile(root, name, 8); err == nil {
				t.Errorf("%s was read: %q", name, data)
			}
		})
	}
}

func TestReadFileFollowsASymlinkThatStaysInTheRoot(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "real.json"), "{}")
	if err := os.Symlink("real.json", filepath.Join(root, "link.json")); err != nil {
		t.Fatal(err)
	}

	if data, err := ReadFile(root, "link.json", 8); err != nil || string(data) != "{}" {
		t.Errorf("a symlink inside the root: %q, %v", data, err)
	}
}

func TestCheckReadableAcceptsALargeRegularFileAndRefusesTheRest(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "big"), strings.Repeat("x", 4096))
	if err := syscall.Mkfifo(filepath.Join(root, "pipe"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("/dev/zero", filepath.Join(root, "device")); err != nil {
		t.Fatal(err)
	}

	within(t, func() {
		if err := CheckReadable(root, "big"); err != nil {
			t.Errorf("a regular file of any size: %v", err)
		}
		if err := CheckReadable(root, "pipe"); !errors.Is(err, ErrNotRegular) {
			t.Errorf("a FIFO: %v, want ErrNotRegular", err)
		}
		if err := CheckReadable(root, "device"); err == nil {
			t.Error("a symlink to a device was readable")
		}
	})
}
