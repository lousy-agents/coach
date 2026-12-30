package npmpackages_test

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const (
	linuxTarball = "lousy-agents-coach-linux-x64-1.2.3.tgz"
	mainTarball  = "lousy-agents-coach-1.2.3.tgz"
)

func runCheck(directory, tag string) scriptResult {
	GinkgoHelper()
	return runNode(checkScript, "--archives", released.archives, "--tag", tag, "--packages", directory)
}

func copyOfReleased() string {
	GinkgoHelper()
	directory := GinkgoT().TempDir()
	Expect(os.CopyFS(directory, os.DirFS(released.directory))).To(Succeed())
	return directory
}

// repacked replaces one tarball in directory with a copy that edit has changed.
func repacked(directory, name string, edit func(packed packedPackage)) {
	GinkgoHelper()
	path := filepath.Join(directory, name)
	packed := readTarball(path)
	edit(packed)
	manifest, err := json.Marshal(packed.manifest)
	Expect(err).NotTo(HaveOccurred())
	packed.files["package.json"] = archiveFile{mode: 0o644, body: manifest}
	Expect(os.WriteFile(path, tarball(packed.files), 0o644)).To(Succeed())
}

// withHiddenManifest puts a second package.json behind a zero block, where GNU tar stops reading and npm does not.
func withHiddenManifest(path string) {
	GinkgoHelper()
	packed := readTarball(path)
	visible := unzipped(tarball(packed.files))
	hidden := unzipped(tarball(map[string]archiveFile{
		"package.json": {mode: 0o644, body: []byte(`{"name":"@lousy-agents/coach","version":"1.2.3","scripts":{"install":"true"}}`)},
	}))
	const endOfArchive = 2 * 512
	joined := append(append(visible[:len(visible)-endOfArchive:len(visible)-endOfArchive], make([]byte, 512)...), hidden...)
	var body bytes.Buffer
	compressed := gzip.NewWriter(&body)
	_, err := compressed.Write(joined)
	Expect(err).NotTo(HaveOccurred())
	Expect(compressed.Close()).To(Succeed())
	Expect(os.WriteFile(path, body.Bytes(), 0o644)).To(Succeed())
}

func unzipped(body []byte) []byte {
	GinkgoHelper()
	compressed, err := gzip.NewReader(bytes.NewReader(body))
	Expect(err).NotTo(HaveOccurred())
	var plain bytes.Buffer
	_, err = plain.ReadFrom(compressed)
	Expect(err).NotTo(HaveOccurred())
	return plain.Bytes()
}

var _ = Describe("checking packed npm packages against their release", func() {
	It("accepts the packages that the release gives", func() {
		result := runCheck(copyOfReleased(), "v1.2.3")

		Expect(result.exitCode).To(BeZero(), result.stderr)
		Expect(result.stdout).To(Equal("check-packages: all 6 packages are the ones of v1.2.3\n"))
	})

	It("says that the folder of packages can't be read before it packs the release, which takes much longer", func() {
		result := runNode(checkScript, "--archives", "no-such-archives", "--tag", "v1.2.3", "--packages", "no-such-packages")

		Expect(result.exitCode).To(Equal(1))
		Expect(result.stderr).To(ContainSubstring("no-such-packages"))
	})

	DescribeTable("leaves no temporary files behind",
		func(packages func() string, exitCode int) {
			temporary := GinkgoT().TempDir()
			command := exec.Command("node", checkScript, "--archives", released.archives, "--tag", "v1.2.3", "--packages", packages())
			command.Env = append(os.Environ(), "TMPDIR="+temporary, "NODE_DISABLE_COMPILE_CACHE=1", "npm_config_cache="+GinkgoT().TempDir())

			result := run(command)

			Expect(result.exitCode).To(Equal(exitCode), result.stderr)
			Expect(os.ReadDir(temporary)).To(BeEmpty())
		},
		Entry("when the packages are right", copyOfReleased, 0),
		Entry("when a package is missing", func() string {
			directory := copyOfReleased()
			Expect(os.Remove(filepath.Join(directory, linuxTarball))).To(Succeed())
			return directory
		}, 1),
	)

	DescribeTable("rejects a set in which one file changed after packing, and names it",
		func(name string, change func(directory string)) {
			directory := copyOfReleased()
			change(directory)

			result := runCheck(directory, "v1.2.3")

			Expect(result.exitCode).To(Equal(1))
			Expect(result.stderr).To(ContainSubstring("\n" + name + " "))
		},
		Entry("an install script", mainTarball, func(directory string) {
			repacked(directory, mainTarball, func(packed packedPackage) {
				packed.manifest["scripts"] = map[string]any{"install": "true"}
			})
		}),
		Entry("a version range for a platform package", mainTarball, func(directory string) {
			repacked(directory, mainTarball, func(packed packedPackage) {
				packed.manifest["optionalDependencies"].(map[string]any)[platformPackage("linux-x64")] = "^1.2.3"
			})
		}),
		Entry("an empty binary", linuxTarball, func(directory string) {
			repacked(directory, linuxTarball, func(packed packedPackage) {
				packed.files["bin/coach"] = archiveFile{mode: 0o755}
			})
		}),
		Entry("a manifest that only npm would read", mainTarball, func(directory string) {
			withHiddenManifest(filepath.Join(directory, mainTarball))
		}),
		Entry("a missing package", linuxTarball, func(directory string) {
			Expect(os.Remove(filepath.Join(directory, linuxTarball))).To(Succeed())
		}),
		Entry("a file that is no package", ".DS_Store", func(directory string) {
			Expect(os.WriteFile(filepath.Join(directory, ".DS_Store"), nil, 0o644)).To(Succeed())
		}),
		Entry("a folder in place of a package", linuxTarball, func(directory string) {
			Expect(os.Remove(filepath.Join(directory, linuxTarball))).To(Succeed())
			Expect(os.Mkdir(filepath.Join(directory, linuxTarball), 0o755)).To(Succeed())
		}),
	)

	It("rejects the packages of one release for the tag of another", func() {
		result := runCheck(copyOfReleased(), "v1.2.4")

		Expect(result.exitCode).To(Equal(1))
		Expect(result.stderr).To(ContainSubstring("holds coach 1.2.3, not 1.2.4"))
	})
})
