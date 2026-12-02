package main

import (
	"bytes"
	"crypto/sha512"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

func fetchTarball(pkg lockPackage) ([]byte, error) {
	client := &http.Client{Timeout: 5 * time.Minute}
	response, err := client.Get(pkg.Resolved)
	if err != nil {
		return nil, err
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s", pkg.Resolved, response.Status)
	}
	tarball, err := io.ReadAll(io.LimitReader(response.Body, 512<<20))
	if err != nil {
		return nil, err
	}
	if err := verifyIntegrity(tarball, pkg.Integrity); err != nil {
		return nil, err
	}
	return tarball, nil
}

// verifyIntegrity is the check npm makes before it unpacks a tarball: the sha512 the lockfile records.
func verifyIntegrity(tarball []byte, integrity string) error {
	encoded, found := strings.CutPrefix(integrity, "sha512-")
	if !found {
		return fmt.Errorf("integrity %q is not sha512", integrity)
	}
	want, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return err
	}
	got := sha512.Sum512(tarball)
	if !bytes.Equal(got[:], want) {
		return fmt.Errorf("the tarball does not match the integrity %s of the lockfile", integrity)
	}
	return nil
}
