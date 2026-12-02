package main

import (
	"archive/tar"
	"compress/gzip"
	"errors"
	"path/filepath"

	"bytes"
	"fmt"
	"io"
	"os"
	"strings"
)

// extract unpacks the regular files of an npm tarball under dir, without its leading package/ directory.
func extract(tarball []byte, dir string) error {
	zipped, err := gzip.NewReader(bytes.NewReader(tarball))
	if err != nil {
		return err
	}
	reader := tar.NewReader(zipped)
	for {
		header, err := reader.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		if header.Typeflag != tar.TypeReg {
			continue
		}
		if err := writeEntry(dir, header, reader); err != nil {
			return err
		}
	}
}

func writeEntry(dir string, header *tar.Header, content io.Reader) error {
	target := filepath.Join(dir, filepath.FromSlash(strings.TrimPrefix(header.Name, "package/")))
	if !strings.HasPrefix(target, dir+string(filepath.Separator)) {
		return fmt.Errorf("%s leaves the directory", header.Name)
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	mode := os.FileMode(0o644)
	if header.Mode&0o111 != 0 {
		mode = 0o755
	}
	file, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(file, content)
	return errors.Join(copyErr, file.Close())
}
