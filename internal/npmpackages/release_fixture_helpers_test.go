package npmpackages_test

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const (
	packScript  = "../../js/coach/scripts/pack.mjs"
	checkScript = "../../js/coach/scripts/check-packages.mjs"
	licenseText = "the license that the release archives carry\n"
)

type platformBuild struct {
	target     string
	archive    string
	executable string
}

var platformBuilds = []platformBuild{
	{target: "darwin-arm64", archive: "coach_darwin_arm64.tar.gz", executable: "coach"},
	{target: "darwin-x64", archive: "coach_darwin_x86_64.tar.gz", executable: "coach"},
	{target: "linux-arm64", archive: "coach_linux_arm64.tar.gz", executable: "coach"},
	{target: "linux-x64", archive: "coach_linux_x86_64.tar.gz", executable: "coach"},
	{target: "win32-x64", archive: "coach_windows_x86_64.zip", executable: "coach.exe"},
}

type fakeBinary struct {
	target  string
	version string
}

var builtFakes = map[fakeBinary][]byte{}

// body returns a fake coach that runs on this machine, whatever its target. No two targets or versions give equal bytes.
func (fake fakeBinary) body() []byte {
	GinkgoHelper()
	if body, built := builtFakes[fake]; built {
		return body
	}
	operatingSystem, architecture := goPlatform(fake.target)
	settings := fmt.Sprintf("build\tGOARCH=%s\nbuild\tGOOS=%s\n", architecture, operatingSystem)
	flags := fmt.Sprintf("-s -w -X main.version=%s -X main.platform=%s '-X=main.buildSettings=%s'", fake.version, fake.target, settings)
	output := filepath.Join(GinkgoT().TempDir(), "fakecoach")
	combined, err := exec.Command("go", "build", "-ldflags", flags, "-o", output, "./testdata/fakecoach").CombinedOutput()
	Expect(err).NotTo(HaveOccurred(), string(combined))
	body, err := os.ReadFile(output)
	Expect(err).NotTo(HaveOccurred())
	builtFakes[fake] = body
	return body
}

// crossBuilt returns a real program for target, which this machine may not be able to run.
func crossBuilt(target string) []byte {
	GinkgoHelper()
	operatingSystem, architecture := goPlatform(target)
	output := filepath.Join(GinkgoT().TempDir(), "smallprogram")
	command := exec.Command("go", "build", "-o", output, "./testdata/smallprogram")
	command.Env = append(os.Environ(), "CGO_ENABLED=0", "GOOS="+operatingSystem, "GOARCH="+architecture)
	combined, err := command.CombinedOutput()
	Expect(err).NotTo(HaveOccurred(), string(combined))
	body, err := os.ReadFile(output)
	Expect(err).NotTo(HaveOccurred())
	return body
}

func goPlatform(target string) (string, string) {
	operatingSystem, architecture, _ := strings.Cut(target, "-")
	return strings.Replace(operatingSystem, "win32", "windows", 1), strings.Replace(architecture, "x64", "amd64", 1)
}

type archiveFile struct {
	name string
	mode int64
	body []byte
	link string
}

func releaseFiles(build platformBuild, version string) []archiveFile {
	return []archiveFile{
		{name: "LICENSE", mode: 0o600, body: []byte(licenseText)},
		{name: "README.md", mode: 0o644, body: []byte("the repository README\n")},
		{name: build.executable, mode: 0o755, body: fakeBinary{target: build.target, version: version}.body()},
	}
}

// writeReleaseArchives writes the archives and the checksums.txt that a coach release publishes.
func writeReleaseArchives(version string) string {
	GinkgoHelper()
	directory := GinkgoT().TempDir()
	for _, build := range platformBuilds {
		writeArchive(filepath.Join(directory, build.archive), releaseFiles(build, version))
	}
	writeChecksums(directory)
	return directory
}

func writeArchive(path string, files []archiveFile) {
	GinkgoHelper()
	var body []byte
	if filepath.Ext(path) == ".zip" {
		body = zipped(files)
	} else {
		body = tarred(files)
	}
	Expect(os.WriteFile(path, body, 0o644)).To(Succeed())
}

func writeChecksums(directory string) {
	GinkgoHelper()
	var lines bytes.Buffer
	for _, build := range platformBuilds {
		body, err := os.ReadFile(filepath.Join(directory, build.archive))
		Expect(err).NotTo(HaveOccurred())
		fmt.Fprintf(&lines, "%x  %s\n", sha256.Sum256(body), build.archive)
	}
	Expect(os.WriteFile(checksumsPath(directory), lines.Bytes(), 0o644)).To(Succeed())
}

func checksumsPath(directory string) string {
	return filepath.Join(directory, "checksums.txt")
}

func tarred(files []archiveFile) []byte {
	GinkgoHelper()
	var body bytes.Buffer
	compressed, err := gzip.NewWriterLevel(&body, gzip.BestSpeed)
	Expect(err).NotTo(HaveOccurred())
	archive := tar.NewWriter(compressed)
	for _, file := range files {
		header := &tar.Header{Name: file.name, Mode: file.mode, Size: int64(len(file.body))}
		if file.link != "" {
			header.Typeflag, header.Linkname = tar.TypeSymlink, file.link
		}
		Expect(archive.WriteHeader(header)).To(Succeed())
		_, err := archive.Write(file.body)
		Expect(err).NotTo(HaveOccurred())
	}
	Expect(archive.Close()).To(Succeed())
	Expect(compressed.Close()).To(Succeed())
	return body.Bytes()
}

func zipped(files []archiveFile) []byte {
	GinkgoHelper()
	var body bytes.Buffer
	archive := zip.NewWriter(&body)
	for _, file := range files {
		header := &zip.FileHeader{Name: file.name, Method: zip.Deflate}
		header.SetMode(os.FileMode(file.mode))
		entry, err := archive.CreateHeader(header)
		Expect(err).NotTo(HaveOccurred())
		_, err = entry.Write(file.body)
		Expect(err).NotTo(HaveOccurred())
	}
	Expect(archive.Close()).To(Succeed())
	return body.Bytes()
}
