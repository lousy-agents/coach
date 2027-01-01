//go:build windows

// Package windowslauncher_test runs the packed launcher on a real Windows, which internal/npmpackages can only simulate.
package windowslauncher_test

import (
	"archive/tar"
	"compress/gzip"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const mainPackage = "@lousy-agents/coach"

// installedExecutable is where installWithFakeCoach puts coach in its folder.
var installedExecutable = filepath.Join("node_modules", mainPackage+"-win32-x64", "bin", "coach.exe")

func build(folder, name, source string) string {
	GinkgoHelper()
	program := filepath.Join(folder, name)
	output, err := exec.Command("go", "build", "-o", program, source).CombinedOutput()
	Expect(err).NotTo(HaveOccurred(), string(output))
	return program
}

// unpackLauncher puts the packed main package in node_modules, and returns its launcher and version.
func unpackLauncher(modules string) (string, string) {
	GinkgoHelper()
	tarballs, err := filepath.Glob(filepath.Join(os.Getenv(packagesVariable), "lousy-agents-coach-[0-9]*.tgz"))
	Expect(err).NotTo(HaveOccurred())
	Expect(tarballs).To(HaveLen(1))
	version := strings.TrimSuffix(strings.TrimPrefix(filepath.Base(tarballs[0]), "lousy-agents-coach-"), ".tgz")

	file, err := os.Open(tarballs[0])
	Expect(err).NotTo(HaveOccurred())
	defer file.Close()
	uncompressed, err := gzip.NewReader(file)
	Expect(err).NotTo(HaveOccurred())
	archive := tar.NewReader(uncompressed)
	folder := filepath.Join(modules, mainPackage)
	for {
		header, err := archive.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		Expect(err).NotTo(HaveOccurred())
		body, err := io.ReadAll(archive)
		Expect(err).NotTo(HaveOccurred())
		target := filepath.Join(folder, strings.TrimPrefix(header.Name, "package/"))
		Expect(os.MkdirAll(filepath.Dir(target), 0o755)).To(Succeed())
		Expect(os.WriteFile(target, body, 0o644)).To(Succeed())
	}
	return filepath.Join(folder, "bin", "coach.js"), version
}

// installWithFakeCoach installs the packed launcher beside a stand-in for coach in the folder, and returns the launcher.
func installWithFakeCoach(folder string) string {
	GinkgoHelper()
	modules := filepath.Join(folder, "node_modules")
	launcher, version := unpackLauncher(modules)
	platform := filepath.Join(modules, mainPackage+"-win32-x64")
	Expect(os.MkdirAll(filepath.Join(platform, "bin"), 0o755)).To(Succeed())
	manifest := `{"name":"` + mainPackage + `-win32-x64","version":"` + version + `"}`
	Expect(os.WriteFile(filepath.Join(platform, "package.json"), []byte(manifest), 0o644)).To(Succeed())
	build(folder, installedExecutable, "../testdata/fakecoach")
	return launcher
}
