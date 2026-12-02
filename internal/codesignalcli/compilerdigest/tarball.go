package compilerdigest

import (
	"archive/tar"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"strings"
)

// OfTarball is the digest of an npm tarball's package, whose entries sit under one leading directory.
func OfTarball(compressed io.Reader) (string, error) {
	unzipped, err := gzip.NewReader(compressed)
	if err != nil {
		return "", err
	}
	defer func() { _ = unzipped.Close() }()
	reader := tar.NewReader(unzipped)
	var digest Digest
	for {
		header, err := reader.Next()
		if errors.Is(err, io.EOF) {
			return digest.Sum(), nil
		}
		if err != nil {
			return "", err
		}
		if header.Typeflag == tar.TypeDir {
			continue
		}
		if header.Typeflag != tar.TypeReg {
			return "", fmt.Errorf("%s: %w", header.Name, ErrNotAPackageTree)
		}
		_, relative, found := strings.Cut(header.Name, "/")
		if !found {
			return "", fmt.Errorf("%s: %w", header.Name, ErrNotAPackageTree)
		}
		if err := digest.Add(relative, header.Mode&0o111 != 0, reader); err != nil {
			return "", err
		}
	}
}
