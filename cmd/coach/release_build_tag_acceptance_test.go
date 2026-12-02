package main

import (
	"os"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// The build that also accepts stub compilers exists for the acceptance suite, which builds it into a temporary directory. A tag
// that reached a release, a package or an image would make the released compiler check accept trees that are not the published
// package, so no path that builds a release names it.
var _ = Describe("the build for stub compilers is never a release build", func() {
	const tag = "coachstubcompilers"
	root := filepath.Join("..", "..")

	releasePaths := func() []string {
		GinkgoHelper()
		paths := []string{".goreleaser.yaml", ".goreleaser.yml", "mise.toml", "Makefile", "Dockerfile", ".ko.yaml"}
		for _, pattern := range []string{".github/workflows/*", ".github/actions/*/*", "scripts/*", "docker/*", "build/*"} {
			matches, err := filepath.Glob(filepath.Join(root, pattern))
			Expect(err).NotTo(HaveOccurred())
			for _, match := range matches {
				relative, err := filepath.Rel(root, match)
				Expect(err).NotTo(HaveOccurred())
				paths = append(paths, relative)
			}
		}
		return paths
	}

	It("is named in no file that builds, packages or releases the command", func() {
		inspected := 0
		for _, path := range releasePaths() {
			data, err := os.ReadFile(filepath.Join(root, path))
			if os.IsNotExist(err) {
				continue
			}
			Expect(err).NotTo(HaveOccurred())
			inspected++
			Expect(string(data)).NotTo(ContainSubstring(tag), "%s builds with the tag that accepts stub compilers", path)
		}
		Expect(inspected).To(BeNumerically(">=", 3), "the release files were not found from the suite's directory")
	})

	It("is not the build of the command the suite runs for the published package", func() {
		data, err := os.ReadFile("acceptance_suite_test.go")
		Expect(err).NotTo(HaveOccurred())
		Expect(strings.Contains(string(data), tag)).To(BeFalse())
	})
})
