package doctor_test

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strconv"

	"github.com/lousy-agents/coach/pkg/doctor"
)

// specDigestsPath is the committed, append-only record of each spec_version and the digest of the spec files it
// shipped with (AC-8.6). It lives outside spec/ so it is neither embedded nor part of the digest.
const specDigestsPath = "spec-digests.json"

type specDigestEntry struct {
	SpecVersion string `json:"spec_version"`
	SHA256      string `json:"sha256"`
}

type specDigests struct {
	Versions []specDigestEntry `json:"versions"`
}

// specDigest hashes every file under spec/ in path order. Each file contributes its path and length before its
// bytes, so moving bytes between files or renaming a file changes the digest.
func specDigest(fsys fs.FS) (string, error) {
	hash := sha256.New()
	err := fs.WalkDir(fsys, specDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		body, err := fs.ReadFile(fsys, p)
		if err != nil {
			return err
		}
		fmt.Fprintf(hash, "%s\x00%d\x00", p, len(body))
		hash.Write(body)
		return nil
	})
	return hex.EncodeToString(hash.Sum(nil)), err
}

func readSpecDigests() (specDigests, error) {
	return readSpecDigestsFile(specDigestsPath)
}

func readSpecDigestsFile(name string) (specDigests, error) {
	body, err := os.ReadFile(name)
	if err != nil {
		return specDigests{}, err
	}
	var digests specDigests
	return digests, doctor.DecodeStrict(name, body, &digests)
}

// checkSpecDigest fails when the spec files differ from the digest recorded for their spec_version, which is what a
// change without a version bump looks like, and when the record itself is not an increasing list ending at the
// current version.
func checkSpecDigest(fsys fs.FS, digests specDigests) error {
	if err := checkIncreasing(digests.Versions); err != nil {
		return err
	}
	spec, err := doctor.LoadSpec(fsys)
	if err != nil {
		return err
	}
	digest, err := specDigest(fsys)
	if err != nil {
		return err
	}
	return checkCurrentEntry(spec.Version, digest, digests.Versions)
}

func checkCurrentEntry(version, digest string, versions []specDigestEntry) error {
	addLine := fmt.Sprintf(`{"spec_version": %q, "sha256": %q}`, version, digest)
	index := slices.IndexFunc(versions, func(e specDigestEntry) bool { return e.SpecVersion == version })
	switch {
	case index == -1:
		return fmt.Errorf("spec_version %s has no entry in %s; append %s", version, specDigestsPath, addLine)
	case index != len(versions)-1:
		return fmt.Errorf("spec_version %s is older than the newest entry in %s (%s); spec_version only moves forward",
			version, specDigestsPath, versions[len(versions)-1].SpecVersion)
	case versions[index].SHA256 != digest:
		return fmt.Errorf("the spec files changed but spec_version is still %s: bump it in spec/version.json as "+
			"AC-8.5 says (see docs/doctor/spec.md), then append %s with the new version", version, strconv.Quote(digest))
	}
	return nil
}

func checkIncreasing(versions []specDigestEntry) error {
	if len(versions) == 0 {
		return fmt.Errorf("%s records no spec_version", specDigestsPath)
	}
	previous := [3]uint64{}
	for i, entry := range versions {
		parts, err := doctor.ParseSpecVersion(entry.SpecVersion)
		if err != nil {
			return fmt.Errorf("%s entry %d: %w", specDigestsPath, i, err)
		}
		if i > 0 && slices.Compare(parts[:], previous[:]) <= 0 {
			return fmt.Errorf("%s entry %d: spec_version %s does not follow %s", specDigestsPath, i,
				entry.SpecVersion, versions[i-1].SpecVersion)
		}
		previous = parts
	}
	return nil
}
