package main_test

import (
	"os"
	"path/filepath"
	"regexp"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("the eval-detection mise task (#784)", func() {
	var task string

	BeforeEach(func() {
		config, err := os.ReadFile(filepath.Join(repositoryRoot(), "mise.toml"))
		Expect(err).NotTo(HaveOccurred())
		match := regexp.MustCompile(`(?s)\[tasks\.eval-detection\](.*?)(\n\[|\z)`).FindSubmatch(config)
		Expect(match).NotTo(BeNil(), "mise.toml defines eval-detection")
		task = string(match[1])
	})

	It("builds coach from this checkout and runs coach-eval detection with it, passing the arguments after --", func() {
		Expect(task).To(ContainSubstring("go build"))
		Expect(task).To(ContainSubstring("./cmd/coach\n"))
		Expect(task).To(ContainSubstring(`detection --coach "$bin_dir/coach" "$@"`))
	})

	It("installs the pinned TypeScript compiler first, which a TypeScript fixture needs", func() {
		Expect(task).To(ContainSubstring(`depends = ["js-install"]`))
	})

	It("says what each exit status means", func() {
		for _, meaning := range []string{"exit 0", "1 a rule mismatch, a promoted known_miss or a failing pack fixture", "2 ", "3 coach non-zero"} {
			Expect(task).To(ContainSubstring(meaning))
		}
	})
})
