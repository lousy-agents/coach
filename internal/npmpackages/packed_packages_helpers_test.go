package npmpackages_test

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const mainPackage = "@lousy-agents/coach"

var (
	released     packedSet
	laterRelease packedSet
)

func platformPackage(target string) string {
	return mainPackage + "-" + target
}

// packedPackage is what one npm tarball holds, with npm's leading "package/" removed from each path.
type packedPackage struct {
	manifest map[string]any
	files    map[string]archiveFile
}

type packedSet struct {
	tag       string
	archives  string
	directory string
	packages  map[string]packedPackage
}

type scriptResult struct {
	exitCode int
	stdout   string
	stderr   string
}

func runNode(arguments ...string) scriptResult {
	GinkgoHelper()
	return run(exec.Command("node", arguments...))
}

func packCommand(archives, tag, out string) *exec.Cmd {
	return exec.Command("node", packScript, "--archives", archives, "--tag", tag, "--out", out)
}

func runPack(archives, tag, out string) scriptResult {
	GinkgoHelper()
	return run(packCommand(archives, tag, out))
}

func packRelease(tag string) packedSet {
	GinkgoHelper()
	archives := writeReleaseArchives(strings.TrimPrefix(tag, "v"))
	out := filepath.Join(GinkgoT().TempDir(), "packages")
	result := runPack(archives, tag, out)
	Expect(result.exitCode).To(BeZero(), result.stderr)
	set := readPackedSet(out)
	set.tag, set.archives = tag, archives
	return set
}

func tarballsIn(directory string) []string {
	GinkgoHelper()
	tarballs, err := filepath.Glob(filepath.Join(directory, "*"))
	Expect(err).NotTo(HaveOccurred())
	return tarballs
}

func readPackedSet(directory string) packedSet {
	GinkgoHelper()
	set := packedSet{directory: directory, packages: map[string]packedPackage{}}
	for _, tarball := range tarballsIn(directory) {
		packed := readTarball(tarball)
		set.packages[packed.manifest["name"].(string)] = packed
	}
	return set
}

func readTarball(path string) packedPackage {
	GinkgoHelper()
	body, err := os.ReadFile(path)
	Expect(err).NotTo(HaveOccurred())
	compressed, err := gzip.NewReader(bytes.NewReader(body))
	Expect(err).NotTo(HaveOccurred())
	archive := tar.NewReader(compressed)
	packed := packedPackage{files: map[string]archiveFile{}}
	for {
		header, err := archive.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		Expect(err).NotTo(HaveOccurred())
		content, err := io.ReadAll(archive)
		Expect(err).NotTo(HaveOccurred())
		name, err := filepath.Rel("package", header.Name)
		Expect(err).NotTo(HaveOccurred())
		packed.files[name] = archiveFile{name: name, mode: header.Mode, body: content}
	}
	Expect(json.Unmarshal(packed.files["package.json"].body, &packed.manifest)).To(Succeed())
	return packed
}

func (packed packedPackage) paths() []string {
	var paths []string
	for path := range packed.files {
		paths = append(paths, path)
	}
	return paths
}

// tarball packs files the way npm does, under a leading "package/".
func tarball(files map[string]archiveFile) []byte {
	GinkgoHelper()
	var entries []archiveFile
	for path, file := range files {
		entries = append(entries, archiveFile{name: "package/" + path, mode: file.mode, body: file.body})
	}
	return tarred(entries)
}

// filesUnder lists every file below directory, hidden ones too.
func filesUnder(directory string) []string {
	GinkgoHelper()
	var files []string
	Expect(filepath.WalkDir(directory, func(path string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() {
			files = append(files, path)
		}
		return err
	})).To(Succeed())
	return files
}

func digestsIn(directory string) map[string]string {
	GinkgoHelper()
	digests := map[string]string{}
	for _, path := range filesUnder(directory) {
		body, err := os.ReadFile(path)
		Expect(err).NotTo(HaveOccurred())
		digests[filepath.Base(path)] = fmt.Sprintf("%x", sha256.Sum256(body))
	}
	return digests
}
