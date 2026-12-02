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

func mustSucceed(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// readWithin fails the test, rather than hanging it, when the read does not return.
func readWithin(t *testing.T, root, name string, limit int64) ([]byte, error) {
	t.Helper()
	type result struct {
		data []byte
		err  error
	}
	done := make(chan result, 1)
	go func() {
		data, err := ReadFile(root, name, limit)
		done <- result{data, err}
	}()
	select {
	case r := <-done:
		return r.data, r.err
	case <-time.After(5 * time.Second):
		t.Fatalf("reading %s did not return within 5 s", name)
		return nil, nil
	}
}

func TestReadFileReadsAFileOfExactlyTheLimit(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "at"), strings.Repeat("x", 8))

	data, err := ReadFile(root, "at", 8)

	mustSucceed(t, err)
	if len(data) != 8 {
		t.Errorf("read %d bytes, want 8", len(data))
	}
}

func TestReadFileRefusesAFileOneByteOverTheLimit(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "over"), strings.Repeat("x", 9))

	if _, err := ReadFile(root, "over", 8); !errors.Is(err, ErrTooLarge) {
		t.Errorf("got %v, want ErrTooLarge", err)
	}
}

func TestReadFileReportsAFileThatIsNotThereAsNotExist(t *testing.T) {
	if _, err := ReadFile(t.TempDir(), "absent", 8); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("got %v, want fs.ErrNotExist", err)
	}
}

func TestReadFileNeverBlocksOnAFIFO(t *testing.T) {
	root := t.TempDir()
	mustSucceed(t, syscall.Mkfifo(filepath.Join(root, "pipe"), 0o644))

	if _, err := readWithin(t, root, "pipe", 8); !errors.Is(err, ErrNotRegular) {
		t.Errorf("got %v, want ErrNotRegular", err)
	}
}

func TestReadFileNeverFollowsASymlinkOutOfTheRoot(t *testing.T) {
	root, outside := t.TempDir(), t.TempDir()
	write(t, filepath.Join(outside, "host.json"), "{}")
	mustSucceed(t, os.Symlink(filepath.Join(outside, "host.json"), filepath.Join(root, "to-host-file")))
	mustSucceed(t, os.Symlink("/dev/zero", filepath.Join(root, "to-device")))

	for _, name := range []string{"to-host-file", "to-device"} {
		if data, err := readWithin(t, root, name, 8); err == nil {
			t.Errorf("%s was read: %q", name, data)
		}
	}
}

func TestReadFileFollowsASymlinkThatStaysInTheRoot(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "real.json"), "{}")
	mustSucceed(t, os.Symlink("real.json", filepath.Join(root, "link.json")))

	data, err := ReadFile(root, "link.json", 8)

	mustSucceed(t, err)
	if string(data) != "{}" {
		t.Errorf("read %q", data)
	}
}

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
