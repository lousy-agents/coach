//go:build unix

package tstoolchain

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/lousy-agents/coach/internal/codesignalcli/boundedfs"
)

func TestAGlobalMiseConfigThatIsASymlinkIntoDotfilesIsFollowedAndRead(t *testing.T) {
	home := t.TempDir()
	target := filepath.Join(home, "dotfiles", "mise", "config.toml")
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, []byte("[tools]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(home, "config.toml")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}

	data, err := readGlobalMiseConfig(link)

	if err != nil || string(data) != "[tools]\n" {
		t.Errorf("readGlobalMiseConfig(link) = (%q, %v), want the file the link names", data, err)
	}
}

// refusedWithin is the error of reading a global mise config, which fails the test when the read does not return in time.
func refusedWithin(t *testing.T, name, path string) error {
	t.Helper()
	done := make(chan error, 1)
	go func() {
		_, err := readGlobalMiseConfig(path)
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

func TestAGlobalMiseConfigThatIsNotABoundedRegularFileIsRefused(t *testing.T) {
	dir := t.TempDir()
	over := filepath.Join(dir, "over.toml")
	fifo := filepath.Join(dir, "fifo.toml")
	toDevice := filepath.Join(dir, "device.toml")
	dangling := filepath.Join(dir, "dangling.toml")
	setup := []error{
		os.WriteFile(over, []byte(strings.Repeat("#", boundedfs.MaxConfigBytes+1)), 0o644),
		syscall.Mkfifo(fifo, 0o644),
		os.Symlink("/dev/zero", toDevice),
		os.Symlink(filepath.Join(dir, "gone.toml"), dangling),
	}
	for _, err := range setup {
		if err != nil {
			t.Fatal(err)
		}
	}

	for name, path := range map[string]string{"over the cap": over, "a FIFO": fifo, "a symlink to a device": toDevice, "a dangling symlink": dangling} {
		if refusedWithin(t, name, path) == nil {
			t.Errorf("%s: no error, want it refused", name)
		}
	}
	if err := refusedWithin(t, "over the cap", over); !errors.Is(err, boundedfs.ErrTooLarge) {
		t.Errorf("over the cap: err = %v, want boundedfs.ErrTooLarge", err)
	}
}
