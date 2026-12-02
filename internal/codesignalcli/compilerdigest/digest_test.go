//go:build unix

package compilerdigest

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func tarball(t *testing.T, files map[string]string, mode int64) *bytes.Buffer {
	t.Helper()
	var packed bytes.Buffer
	zipped := gzip.NewWriter(&packed)
	writer := tar.NewWriter(zipped)
	for name, content := range files {
		if err := writer.WriteHeader(&tar.Header{Name: "package/" + name, Mode: mode, Size: int64(len(content)), Typeflag: tar.TypeReg}); err != nil {
			t.Fatal(err)
		}
		if _, err := writer.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	if err := zipped.Close(); err != nil {
		t.Fatal(err)
	}
	return &packed
}

func directory(t *testing.T, files map[string]string, mode os.FileMode) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), mode); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(path, mode); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

var published = map[string]string{"package.json": `{"name":"x"}`, "dist/a.js": "a", "bin/tsc": "#!/bin/sh"}

func TestAnInstalledTreeAndItsTarballHaveOneDigest(t *testing.T) {
	fromTarball, err := OfTarball(tarball(t, published, 0o644))
	if err != nil {
		t.Fatal(err)
	}
	fromDirectory, err := OfDirectory(directory(t, published, 0o644), nil)
	if err != nil {
		t.Fatal(err)
	}

	if fromTarball != fromDirectory {
		t.Errorf("tarball digest %s, directory digest %s, want one", fromTarball, fromDirectory)
	}
}

func TestADigestChangesWithAFileAddedChangedOrMadeExecutable(t *testing.T) {
	base, _ := OfDirectory(directory(t, published, 0o644), nil)
	added, _ := OfDirectory(directory(t, map[string]string{"package.json": `{"name":"x"}`, "dist/a.js": "a", "bin/tsc": "#!/bin/sh", "extra": "x"}, 0o644), nil)
	changed, _ := OfDirectory(directory(t, map[string]string{"package.json": `{"name":"x"}`, "dist/a.js": "b", "bin/tsc": "#!/bin/sh"}, 0o644), nil)
	executable, _ := OfDirectory(directory(t, published, 0o755), nil)
	renamed, _ := OfDirectory(directory(t, map[string]string{"package.json": `{"name":"x"}`, "dist/b.js": "a", "bin/tsc": "#!/bin/sh"}, 0o644), nil)

	for name, digest := range map[string]string{"a file added": added, "a file changed": changed, "the executable bit": executable, "a file renamed": renamed} {
		if digest == base {
			t.Errorf("%s leaves the digest unchanged", name)
		}
	}
}

func TestATreeWithALinkOrALimitPastItIsNotAPackageTree(t *testing.T) {
	dir := directory(t, published, 0o644)
	if err := os.Symlink(filepath.Join(dir, "package.json"), filepath.Join(dir, "alias.json")); err != nil {
		t.Fatal(err)
	}

	if _, err := OfDirectory(dir, nil); !errors.Is(err, ErrNotAPackageTree) {
		t.Errorf("a tree with a link: err = %v, want ErrNotAPackageTree", err)
	}
	var digest Digest
	for index := 0; index <= MaxFiles; index++ {
		err := digest.Add("f", false, strings.NewReader(""))
		if index < MaxFiles && err != nil {
			t.Fatalf("file %d: %v", index, err)
		}
		if index == MaxFiles && !errors.Is(err, ErrNotAPackageTree) {
			t.Errorf("file %d: err = %v, want ErrNotAPackageTree", index, err)
		}
	}
}

func TestOnlyThePackageManagersShimOfTheNamedBinaryIsLeftOut(t *testing.T) {
	base, _ := OfDirectory(directory(t, published, 0o644), []string{"tsc"})
	withShim, _ := OfDirectory(directory(t, map[string]string{"package.json": `{"name":"x"}`, "dist/a.js": "a", "bin/tsc": "#!/bin/sh", "node_modules/.bin/tsc": "shim"}, 0o644), []string{"tsc"})
	otherShim, _ := OfDirectory(directory(t, map[string]string{"package.json": `{"name":"x"}`, "dist/a.js": "a", "bin/tsc": "#!/bin/sh", "node_modules/.bin/other": "shim"}, 0o644), []string{"tsc"})
	hidden, _ := OfDirectory(directory(t, map[string]string{"package.json": `{"name":"x"}`, "dist/a.js": "a", "bin/tsc": "#!/bin/sh", "node_modules/left-pad/index.js": "x"}, 0o644), []string{"tsc"})
	notAllowed, _ := OfDirectory(directory(t, map[string]string{"package.json": `{"name":"x"}`, "dist/a.js": "a", "bin/tsc": "#!/bin/sh", "node_modules/.bin/tsc": "shim"}, 0o644), nil)

	if withShim != base {
		t.Error("the shim of the named binary changes the digest, want it left out")
	}
	for name, digest := range map[string]string{"another file in .bin": otherShim, "a package under node_modules": hidden, "a shim nobody named": notAllowed} {
		if digest == base {
			t.Errorf("%s leaves the digest unchanged, want it counted", name)
		}
	}
}

func TestATarballWithAnythingButRegularFilesIsRefused(t *testing.T) {
	var packed bytes.Buffer
	zipped := gzip.NewWriter(&packed)
	writer := tar.NewWriter(zipped)
	if err := writer.WriteHeader(&tar.Header{Name: "package/link", Typeflag: tar.TypeSymlink, Linkname: "/etc/passwd"}); err != nil {
		t.Fatal(err)
	}
	_ = writer.Close()
	_ = zipped.Close()

	if _, err := OfTarball(&packed); !errors.Is(err, ErrNotAPackageTree) {
		t.Errorf("a tarball with a link: err = %v, want ErrNotAPackageTree", err)
	}
}

func TestTheExecutableBitOfATarballEntryCountsAsOfAFile(t *testing.T) {
	executable, err := OfTarball(tarball(t, published, 0o755))
	if err != nil {
		t.Fatal(err)
	}
	plain, err := OfTarball(tarball(t, published, 0o644))
	if err != nil {
		t.Fatal(err)
	}
	installedExecutable, _ := OfDirectory(directory(t, published, 0o755), nil)

	if executable == plain {
		t.Error("a tarball of executable files has the digest of one of plain files")
	}
	if executable != installedExecutable {
		t.Error("a tarball of executable files and a directory of executable files have different digests")
	}
}
