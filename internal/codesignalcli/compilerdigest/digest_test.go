//go:build unix

package compilerdigest

import (
	"testing"
)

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
