package validationtasks

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const (
	releaseArchiveSmokeScript = ".github/scripts/smoke-release-archive.sh"
	smokeFixtureBuilderScript = ".github/scripts/build-smoke-fixture.sh"
	releaseSmokeDirectory     = "testdata/release-smoke"
	linuxArchiveName          = "coach_linux_x86_64.tar.gz"
)

// repositoryPath resolves a path relative to the repository root, from the package directory the specs run in.
func repositoryPath(relative string) string {
	GinkgoHelper()
	absolute, err := filepath.Abs(filepath.Join("..", "..", relative))
	Expect(err).NotTo(HaveOccurred())
	return absolute
}

// packageArchive writes a .tar.gz the way .goreleaser.yaml lays one out: the binary at the root beside LICENSE and
// README.md. A nil binary leaves the binary out.
func packageArchive(directory string, binary []byte) string {
	GinkgoHelper()
	path := filepath.Join(directory, linuxArchiveName)
	file, err := os.Create(path)
	Expect(err).NotTo(HaveOccurred())
	defer file.Close()
	gzipWriter := gzip.NewWriter(file)
	defer gzipWriter.Close()
	tarWriter := tar.NewWriter(gzipWriter)
	defer tarWriter.Close()
	entries := map[string][]byte{"LICENSE": []byte("license\n"), "README.md": []byte("readme\n")}
	if binary != nil {
		entries["coach"] = binary
	}
	for name, content := range entries {
		mode := int64(0o644)
		if name == "coach" {
			mode = 0o755
		}
		Expect(tarWriter.WriteHeader(&tar.Header{Name: name, Mode: mode, Size: int64(len(content))})).To(Succeed())
		_, err := tarWriter.Write(content)
		Expect(err).NotTo(HaveOccurred())
	}
	return path
}

func fileDigest(path string) string {
	GinkgoHelper()
	content, err := os.ReadFile(path)
	Expect(err).NotTo(HaveOccurred())
	sum := sha256.Sum256(content)
	return hex.EncodeToString(sum[:])
}

// writeChecksums writes a checksums.txt the way GoReleaser does, one "<digest>  <name>" line per entry.
func writeChecksums(directory string, entries map[string]string) string {
	GinkgoHelper()
	var lines []string
	for name, digest := range entries {
		lines = append(lines, digest+"  "+name)
	}
	path := filepath.Join(directory, "checksums.txt")
	Expect(os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o644)).To(Succeed())
	return path
}

// copySmokeDirectory copies the committed fixture and expectations into a temporary directory, so a row can change
// one clause of them and leave the committed files alone.
func copySmokeDirectory(change func(root string)) string {
	GinkgoHelper()
	source := repositoryPath(releaseSmokeDirectory)
	target := filepath.Join(GinkgoT().TempDir(), "release-smoke")
	Expect(filepath.Walk(source, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		relative, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		destination := filepath.Join(target, relative)
		if info.IsDir() {
			return os.MkdirAll(destination, 0o755)
		}
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(destination, content, 0o644)
	})).To(Succeed())
	if change != nil {
		change(target)
	}
	return target
}
