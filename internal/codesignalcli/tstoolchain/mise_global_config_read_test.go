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

func TestAGlobalMiseConfigThatIsNotABoundedRegularFileIsRefused(t *testing.T) {
	dir := t.TempDir()
	over := filepath.Join(dir, "over.toml")
	if err := os.WriteFile(over, []byte(strings.Repeat("#", boundedfs.MaxConfigBytes+1)), 0o644); err != nil {
		t.Fatal(err)
	}
	fifo := filepath.Join(dir, "fifo.toml")
	if err := syscall.Mkfifo(fifo, 0o644); err != nil {
		t.Fatal(err)
	}
	toDevice := filepath.Join(dir, "device.toml")
	if err := os.Symlink("/dev/zero", toDevice); err != nil {
		t.Fatal(err)
	}
	dangling := filepath.Join(dir, "dangling.toml")
	if err := os.Symlink(filepath.Join(dir, "gone.toml"), dangling); err != nil {
		t.Fatal(err)
	}

	for name, path := range map[string]string{"over the cap": over, "a FIFO": fifo, "a symlink to a device": toDevice, "a dangling symlink": dangling} {
		done := make(chan error, 1)
		go func() {
			_, err := readGlobalMiseConfig(path)
			done <- err
		}()
		select {
		case err := <-done:
			if err == nil {
				t.Errorf("%s: no error, want it refused", name)
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("%s: the read did not return", name)
		}
	}
	if _, err := readGlobalMiseConfig(over); !errors.Is(err, boundedfs.ErrTooLarge) {
		t.Errorf("over the cap: err = %v, want boundedfs.ErrTooLarge", err)
	}
}
