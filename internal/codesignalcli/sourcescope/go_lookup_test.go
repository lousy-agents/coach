//go:build unix

package sourcescope

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func installGo(t *testing.T, dir string) string {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "go")
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestTheGoThatIsFoundIsTheFirstOneOutsideTheRoots(t *testing.T) {
	root, outside, later := t.TempDir(), t.TempDir(), t.TempDir()
	installGo(t, filepath.Join(root, "bin"))
	first := installGo(t, filepath.Join(outside, "bin"))
	installGo(t, filepath.Join(later, "bin"))
	path := strings.Join([]string{filepath.Join(root, "bin"), filepath.Join(outside, "bin"), filepath.Join(later, "bin")}, ":")

	command, trusted, err := goOutside(path, root)

	if err != nil || command != first {
		t.Fatalf("goOutside = %q, %v; want %q", command, err, first)
	}
	if want := strings.Join([]string{filepath.Join(outside, "bin"), filepath.Join(later, "bin")}, ":"); trusted != want {
		t.Errorf("the trusted PATH = %q, want %q", trusted, want)
	}
}

func TestAPathEntryThatIsNotAPlaceToLookForGoIsLeftOut(t *testing.T) {
	root, outside := t.TempDir(), t.TempDir()
	installGo(t, filepath.Join(root, "bin"))
	t.Chdir(root)
	link := filepath.Join(outside, "linked")
	if err := os.Symlink(filepath.Join(root, "bin"), link); err != nil {
		t.Fatal(err)
	}
	goLink := filepath.Join(outside, "golink")
	if err := os.MkdirAll(goLink, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(root, "bin", "go"), filepath.Join(goLink, "go")); err != nil {
		t.Fatal(err)
	}
	for name, path := range map[string]string{
		"a relative entry":             "bin",
		"an empty entry":               "",
		"a dot":                        ".",
		"an entry under the root":      filepath.Join(root, "bin"),
		"a link to an entry in a root": link,
		"a go that is a link into one": goLink,
	} {
		if command, _, err := goOutside(path, root); !errors.Is(err, errGoNotFound) {
			t.Errorf("%s: goOutside = %q, %v; want %v", name, command, err, errGoNotFound)
		}
	}
}

func TestAnEntryThatIsOutsideTheRootsButNamesNoGoIsKeptInThePath(t *testing.T) {
	outside, tools := t.TempDir(), t.TempDir()
	first := installGo(t, filepath.Join(outside, "bin"))

	command, trusted, err := goOutside(strings.Join([]string{tools, filepath.Join(outside, "bin")}, ":"), t.TempDir())

	if err != nil || command != first || !strings.HasPrefix(trusted, tools+":") {
		t.Fatalf("goOutside = %q, %q, %v; want %q found after %q, which stays on the PATH", command, trusted, err, first, tools)
	}
}
