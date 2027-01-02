package reviewsandbox

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

var downloads = &http.Client{Timeout: 10 * time.Minute}

// fetch returns the path of a pinned file in the cache, downloading it when it is not there. A file with another hash
// is never used.
func fetch(ctx context.Context, cache string, pin pinnedFile) (string, error) {
	target := filepath.Join(cache, pin.sha256)
	if hash, err := hashFile(target); err == nil && hash == pin.sha256 {
		return target, nil
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, pin.url, nil)
	if err != nil {
		return "", err
	}
	response, err := downloads.Do(request)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("%s: %s", pin.url, response.Status)
	}
	if err := os.MkdirAll(cache, 0o755); err != nil {
		return "", err
	}
	partial, err := os.CreateTemp(cache, "partial-")
	if err != nil {
		return "", err
	}
	defer os.Remove(partial.Name())
	_, err = io.Copy(partial, response.Body)
	if err := errors.Join(err, partial.Close()); err != nil {
		return "", fmt.Errorf("%s: %w", pin.url, err)
	}
	hash, err := hashFile(partial.Name())
	if err != nil {
		return "", err
	}
	if hash != pin.sha256 {
		return "", fmt.Errorf("%s has the SHA-256 %s, not the pinned %s", pin.url, hash, pin.sha256)
	}
	return target, os.Rename(partial.Name(), target)
}

func hashFile(name string) (string, error) {
	file, err := os.Open(name)
	if err != nil {
		return "", err
	}
	defer file.Close()
	hash := sha256.New()
	_, err = io.Copy(hash, file)
	return hex.EncodeToString(hash.Sum(nil)), err
}

// place puts a pinned file where the image build expects it: a member of an archive, a whole npm package, or the file.
func place(ctx context.Context, cache string, pin pinnedFile, target string) error {
	source, err := fetch(ctx, cache, pin)
	if err != nil {
		return err
	}
	if pin.member == "" && pin.into == "" {
		return copyFile(source, target, 0o755)
	}
	file, err := os.Open(source)
	if err != nil {
		return err
	}
	defer file.Close()
	unzipped, err := gzip.NewReader(file)
	if err != nil {
		return err
	}
	return extract(tar.NewReader(unzipped), pin, target)
}

func extract(archive *tar.Reader, pin pinnedFile, target string) error {
	written := false
	for {
		header, err := archive.Next()
		if errors.Is(err, io.EOF) {
			if !written {
				return fmt.Errorf("%s holds nothing to use", pin.url)
			}
			return nil
		}
		if err != nil {
			return err
		}
		name := path.Clean(header.Name)
		if header.Typeflag != tar.TypeReg || pin.member != "" && name != pin.member {
			continue
		}
		destination := target
		if pin.into != "" {
			_, inside, _ := strings.Cut(name, "/")
			if !filepath.IsLocal(inside) {
				return fmt.Errorf("%s holds the unsafe path %q", pin.url, header.Name)
			}
			destination = filepath.Join(target, inside)
		}
		if err := writeFile(destination, archive, os.FileMode(0o644|header.Mode&0o111)); err != nil {
			return err
		}
		written = true
	}
}

func copyFile(source, target string, mode os.FileMode) error {
	file, err := os.Open(source)
	if err != nil {
		return err
	}
	defer file.Close()
	return writeFile(target, file, mode)
}

func writeFile(target string, content io.Reader, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	file, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
	if err != nil {
		return err
	}
	_, err = io.Copy(file, content)
	return errors.Join(err, file.Close())
}
