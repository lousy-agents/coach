//go:build unix

package compilerdigest

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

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
