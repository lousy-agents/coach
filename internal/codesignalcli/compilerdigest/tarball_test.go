//go:build unix

package compilerdigest

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"errors"
	"testing"
)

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
