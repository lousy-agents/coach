package npmpackages_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"sync"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const (
	noshowPackScript = "../../js/noshow-scan/scripts/pack.mjs"
	noshowPackage    = "@lousy-agents/noshow-scan"
	noshowTag        = "v1.2.3"
)

// noshowTargets is the list of platforms that noshow-scan must have a package for.
var noshowTargets = []string{"darwin-arm64", "darwin-x64", "linux-arm64", "linux-x64", "win32-arm64", "win32-x64"}

// noshowPacked packs once per run: it cross compiles the command for every platform.
var noshowPacked = sync.OnceValue(func() packedSet {
	GinkgoHelper()
	out, err := os.MkdirTemp("", "noshow-packages-*")
	Expect(err).NotTo(HaveOccurred())
	result := run(exec.Command("node", noshowPackScript, "--tag", noshowTag, "--out", out))
	Expect(result.exitCode).To(BeZero(), result.stderr)
	return readPackedSet(out)
})

var _ = AfterSuite(func() {
	leftovers, err := filepath.Glob(filepath.Join(os.TempDir(), "noshow-packages-*"))
	Expect(err).NotTo(HaveOccurred())
	for _, folder := range leftovers {
		Expect(os.RemoveAll(folder)).To(Succeed())
	}
})

func noshowPlatformPackage(target string) string { return noshowPackage + "-" + target }

func executableName(target string) string {
	if target == "win32-x64" || target == "win32-arm64" {
		return "bin/noshow-scan.exe"
	}
	return "bin/noshow-scan"
}

// unpack lays a packed package out as a package manager would.
func unpack(packed packedPackage, directory string) {
	GinkgoHelper()
	for name, file := range packed.files {
		path := filepath.Join(directory, name)
		Expect(os.MkdirAll(filepath.Dir(path), 0o755)).To(Succeed())
		Expect(os.WriteFile(path, file.body, os.FileMode(file.mode))).To(Succeed())
	}
}

// installNoshow puts the package called name into the node_modules folder.
func installNoshow(nodeModules, name string) string {
	GinkgoHelper()
	packed, ok := noshowPacked().packages[name]
	Expect(ok).To(BeTrue(), "no package %s was packed", name)
	directory := filepath.Join(nodeModules, filepath.FromSlash(name))
	unpack(packed, directory)
	return directory
}
