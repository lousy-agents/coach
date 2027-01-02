package npmpackages_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const (
	noshowCheckTested = "../../js/noshow-scan/scripts/check-tested.mjs"
	testedCommit      = "0123456789ab0123456789ab0123456789ab0123"
	testedVersion     = "0.0.0-test.g0123456789ab"
)

var testedInto string

// noshowTested packs once per run the set that the Mac and Windows installs would have tested.
var noshowTested = sync.OnceValue(func() string {
	GinkgoHelper()
	out, err := os.MkdirTemp("", "noshow-tested-*")
	Expect(err).NotTo(HaveOccurred())
	testedInto = out
	result := run(exec.Command("node", noshowPackScript, "--tag", "v"+testedVersion, "--out", out))
	Expect(result.exitCode).To(BeZero(), result.stderr)
	return out
})

func copyTarballs(from string) string {
	GinkgoHelper()
	to := GinkgoT().TempDir()
	names, err := filepath.Glob(filepath.Join(from, "*.tgz"))
	Expect(err).NotTo(HaveOccurred())
	for _, name := range names {
		content, err := os.ReadFile(name)
		Expect(err).NotTo(HaveOccurred())
		Expect(os.WriteFile(filepath.Join(to, filepath.Base(name)), content, 0o644)).To(Succeed())
	}
	return to
}

// repack changes what one tarball holds.
func repack(tarball string, change func(directory string)) {
	GinkgoHelper()
	directory := GinkgoT().TempDir()
	Expect(run(exec.Command("tar", "-xpzf", tarball, "-C", directory)).exitCode).To(BeZero())
	change(filepath.Join(directory, "package"))
	Expect(run(exec.Command("tar", "-czf", tarball, "-C", directory, "package")).exitCode).To(BeZero())
}

func edit(path string, change func(content string) string) {
	GinkgoHelper()
	content, err := os.ReadFile(path)
	Expect(err).NotTo(HaveOccurred())
	Expect(os.WriteFile(path, []byte(change(string(content))), 0o644)).To(Succeed())
}

var _ = Describe("the release's noshow-scan packages against the ones that were tested (#1611)", func() {
	var tested, released string

	BeforeEach(func() {
		tested = copyTarballs(noshowTested())
		noshowPacked()
		released = copyTarballs(noshowPackedInto)
	})

	check := func(commit string) scriptResult {
		GinkgoHelper()
		return run(exec.Command("node", noshowCheckTested, "--tested", tested, "--packages", released, "--tag", noshowTag, "--commit", commit))
	}

	linux := func(folder, version string) string {
		return filepath.Join(folder, "lousy-agents-noshow-scan-linux-x64-"+version+".tgz")
	}

	It("packs programs that name no commit or tag, so a later tag cannot change their bytes", func() {
		for _, target := range noshowTargets {
			packed := noshowPacked().packages[noshowPlatformPackage(target)]
			Expect(string(packed.files[executableName(target)].body)).NotTo(ContainSubstring("vcs.revision"), target)
		}
	})

	It("are the same files, but for the version", func() {
		result := check(testedCommit)

		Expect(result.exitCode).To(BeZero(), result.stderr)
		Expect(result.stdout).To(ContainSubstring("all 7 packages"))
	})

	DescribeTable("are refused",
		func(change func(), says string) {
			change()

			result := check(testedCommit)

			Expect(result.exitCode).To(Equal(1), result.stdout)
			Expect(result.stderr).To(ContainSubstring(says))
		},
		Entry("when a program differs", func() {
			repack(linux(released, "1.2.3"), func(directory string) {
				edit(filepath.Join(directory, "bin", "noshow-scan"), func(content string) string { return content + "x" })
			})
		}, "bin/noshow-scan differs"),
		Entry("when a manifest differs in more than its version", func() {
			repack(linux(released, "1.2.3"), func(directory string) {
				edit(filepath.Join(directory, "package.json"), func(content string) string {
					return strings.Replace(content, "BSD-2-Clause", "MIT", 1)
				})
			})
		}, "package.json differs"),
		Entry("when a program has another mode", func() {
			repack(linux(released, "1.2.3"), func(directory string) {
				Expect(os.Chmod(filepath.Join(directory, "bin", "noshow-scan"), 0o644)).To(Succeed())
			})
		}, "bin/noshow-scan differs"),
		Entry("when the release holds a file that was not tested", func() {
			repack(linux(released, "1.2.3"), func(directory string) {
				Expect(os.WriteFile(filepath.Join(directory, "extra.js"), nil, 0o644)).To(Succeed())
			})
		}, "extra.js"),
		Entry("when a tested package is missing", func() {
			Expect(os.Remove(linux(tested, testedVersion))).To(Succeed())
		}, "lousy-agents-noshow-scan-linux-x64"),
		Entry("when the release holds a package more", func() {
			Expect(os.WriteFile(filepath.Join(released, "other.tgz"), nil, 0o644)).To(Succeed())
		}, "other.tgz"),
	)

	It("are refused when the tested set is of another commit", func() {
		result := check(strings.Repeat("f", 40))

		Expect(result.exitCode).To(Equal(1), result.stdout)
		Expect(result.stderr).To(ContainSubstring("0.0.0-test.gffffffffffff"))
	})
})
