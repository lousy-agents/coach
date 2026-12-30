package releasetests

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha1"
	"crypto/sha512"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const (
	mainPackage = "@lousy-agents/coach"
	scripts     = "../../../js/coach/scripts/"
)

// inOrder is the order in which a release reaches npm: the main package last, because it needs the others.
var inOrder = []string{
	mainPackage + "-darwin-arm64",
	mainPackage + "-darwin-x64",
	mainPackage + "-linux-arm64",
	mainPackage + "-linux-x64",
	mainPackage + "-win32-x64",
	mainPackage,
}

func tarballOf(folder, name, version string) string {
	return filepath.Join(folder, strings.Replace(strings.TrimPrefix(name, "@"), "/", "-", 1)+"-"+version+".tgz")
}

type packedFile struct{ path, body string }

func writePackage(folder, name, version, readme string) {
	GinkgoHelper()
	writeTarball(folder, name, version,
		packedFile{"package/package.json", `{"name":"` + name + `","version":"` + version + `"}`},
		packedFile{"package/README.md", readme})
}

// writeWorkingCoach gives the main package a command that prints the version reported.
func writeWorkingCoach(folder, version, reported string) {
	GinkgoHelper()
	writeTarball(folder, mainPackage, version,
		packedFile{"package/package.json", `{"name":"` + mainPackage + `","version":"` + version + `","bin":{"coach":"coach.js"}}`},
		packedFile{"package/coach.js", "#!/usr/bin/env node\nconsole.log(\"" + reported + "\")\n"})
}

func writeTarball(folder, name, version string, files ...packedFile) {
	GinkgoHelper()
	file, err := os.Create(tarballOf(folder, name, version))
	Expect(err).NotTo(HaveOccurred())
	compressed := gzip.NewWriter(file)
	archive := tar.NewWriter(compressed)
	for _, entry := range files {
		Expect(archive.WriteHeader(&tar.Header{Name: entry.path, Mode: 0o644, Size: int64(len(entry.body))})).To(Succeed())
		_, err = archive.Write([]byte(entry.body))
		Expect(err).NotTo(HaveOccurred())
	}
	Expect(archive.Close()).To(Succeed())
	Expect(compressed.Close()).To(Succeed())
	Expect(file.Close()).To(Succeed())
}

func packagesOf(version string) string {
	GinkgoHelper()
	folder := GinkgoT().TempDir()
	for _, name := range inOrder {
		writePackage(folder, name, version, "packed for "+version)
	}
	return folder
}

func integrityOf(folder, name, version string) string {
	GinkgoHelper()
	body, err := os.ReadFile(tarballOf(folder, name, version))
	Expect(err).NotTo(HaveOccurred())
	digest := sha512.Sum512(body)
	return "sha512-" + base64.StdEncoding.EncodeToString(digest[:])
}

// shasumOf is the digest that npm shows for a staged package.
func shasumOf(folder, name, version string) string {
	GinkgoHelper()
	body, err := os.ReadFile(tarballOf(folder, name, version))
	Expect(err).NotTo(HaveOccurred())
	digest := sha1.Sum(body)
	return hex.EncodeToString(digest[:])
}

// target is a registry, and npm settings in a home folder of their own that lead to it alone.
type target struct {
	url  string
	home string
}

func targetAt(url, token string) target {
	GinkgoHelper()
	home := GinkgoT().TempDir()
	settings := "registry=" + url + "\n//" + strings.TrimPrefix(url, "http://") + ":_authToken=" + token + "\n"
	Expect(os.WriteFile(filepath.Join(home, ".npmrc"), []byte(settings), 0o644)).To(Succeed())
	return target{url: url, home: home}
}

func (to target) summaryFile() string { return filepath.Join(to.home, "summary.md") }

func (to target) command(program string, arguments ...string) *exec.Cmd {
	command := exec.Command(program, arguments...)
	command.Env = []string{
		"PATH=" + os.Getenv("PATH"),
		"HOME=" + to.home,
		"HTTPS_PROXY=http://127.0.0.1:9",
		"HTTP_PROXY=http://127.0.0.1:9",
		"NO_PROXY=127.0.0.1",
		"GITHUB_STEP_SUMMARY=" + to.summaryFile(),
	}
	return command
}

type scriptResult struct {
	exitCode int
	output   string
}

func runToEnd(command *exec.Cmd) scriptResult {
	GinkgoHelper()
	output, _ := command.CombinedOutput()
	Expect(command.ProcessState).NotTo(BeNil())
	return scriptResult{exitCode: command.ProcessState.ExitCode(), output: string(output)}
}

func (to target) script(name, packages, version string, more ...string) scriptResult {
	GinkgoHelper()
	arguments := []string{scripts + name, "--packages", packages, "--tag", "v" + version, "--registry", to.url}
	return runToEnd(to.command("node", append(arguments, more...)...))
}

func (to target) send(packages, version, with string) scriptResult {
	GinkgoHelper()
	return to.script("send-packages.mjs", packages, version, "--with", with)
}

func (to target) await(packages, version, minutes string) scriptResult {
	GinkgoHelper()
	return to.script("await-packages.mjs", packages, version, "--minutes", minutes)
}

func (to target) promote(packages, version string) scriptResult {
	GinkgoHelper()
	return to.script("promote-packages.mjs", packages, version)
}

func each(format func(name string) string) []string {
	lines := make([]string, 0, len(inOrder))
	for _, name := range inOrder {
		lines = append(lines, format(name))
	}
	return lines
}

// npmThatFirstWrites returns a folder for PATH whose npm writes a line to standard error before the real npm runs the
// named command. The registry here can't give a provenance statement, so the real npm never writes that line itself.
func npmThatFirstWrites(line, command string) string {
	GinkgoHelper()
	npm, err := exec.LookPath("npm")
	Expect(err).NotTo(HaveOccurred())
	folder := GinkgoT().TempDir()
	script := fmt.Sprintf("#!/bin/sh\n[ \"$1\" != %s ] || echo '%s' >&2\nexec '%s' \"$@\"\n", command, line, npm)
	Expect(os.WriteFile(filepath.Join(folder, "npm"), []byte(script), 0o755)).To(Succeed())
	return folder
}
