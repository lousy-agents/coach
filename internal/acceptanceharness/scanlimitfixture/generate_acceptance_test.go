package main

import (
	"io/fs"
	"os"
	"os/exec"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("the repository generated to measure the Go scan limits (#1498)", func() {
	const files, bytes = 120, 120 * 5000

	It("holds the requested Go files and close to the requested bytes, over several modules that build", func() {
		dir := GinkgoT().TempDir()

		Expect(generate(dir, shape{files: files, bytes: bytes, modules: 3})).To(Succeed())

		goFiles, manifests, total := 0, 0, int64(0)
		Expect(fs.WalkDir(os.DirFS(dir), ".", func(p string, entry fs.DirEntry, err error) error {
			Expect(err).NotTo(HaveOccurred())
			switch {
			case strings.HasSuffix(p, ".go"):
				info, infoErr := entry.Info()
				Expect(infoErr).NotTo(HaveOccurred())
				goFiles, total = goFiles+1, total+info.Size()
			case entry.Name() == "go.mod":
				manifests++
			}
			return nil
		})).To(Succeed())
		Expect(goFiles).To(Equal(files))
		Expect(manifests).To(Equal(3))
		Expect(total).To(BeNumerically("~", bytes, bytes/20))

		build := exec.Command("go", "vet", "./m00/...", "./m01/...", "./m02/...")
		build.Dir = dir
		output, err := build.CombinedOutput()
		Expect(err).NotTo(HaveOccurred(), "%s", output)
	})
})
