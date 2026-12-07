//go:build unix

package sourcescope

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

// readRefusedWithin is the error of reading a config prepared by prepare, which fails the test when the read does not
// return in time.
func readRefusedWithin(t *testing.T, name string, prepare func(path string)) error {
	t.Helper()
	done := make(chan error, 1)
	go func() {
		_, found, err := readConfigIn(t, "tsconfig.json", prepare)
		if found {
			err = errors.New("read as a config")
		}
		done <- err
	}()
	select {
	case err := <-done:
		return err
	case <-time.After(5 * time.Second):
		t.Fatalf("%s: the read did not return", name)
		return nil
	}
}

func TestAConfigThatIsNotAFileCannotBlockOrLeaveTheSnapshot(t *testing.T) {
	outside := filepath.Join(t.TempDir(), "outside.json")
	if err := os.WriteFile(outside, []byte(`{"include":["src"]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	for name, prepare := range map[string]func(string){
		"a FIFO":                func(path string) { _ = syscall.Mkfifo(path, 0o644) },
		"a symlink to a device": func(path string) { _ = os.Symlink("/dev/zero", path) },
		"a symlink out of it":   func(path string) { _ = os.Symlink(outside, path) },
		"a directory":           func(path string) { _ = os.Mkdir(path, 0o755) },
	} {
		if readRefusedWithin(t, name, prepare) == nil {
			t.Errorf("%s: no error, want it refused", name)
		}
	}
}
