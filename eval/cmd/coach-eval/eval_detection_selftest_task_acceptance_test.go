package main_test

import (
	"os"
	"path/filepath"
	"regexp"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("the eval-detection-selftest mise task (#785)", func() {
	var task string

	BeforeEach(func() {
		config, err := os.ReadFile(filepath.Join(repositoryRoot(), "mise.toml"))
		Expect(err).NotTo(HaveOccurred())
		match := regexp.MustCompile(`(?s)\[tasks\.eval-detection-selftest\](.*?)(\n\[|\z)`).FindSubmatch(config)
		Expect(match).NotTo(BeNil(), "mise.toml defines eval-detection-selftest")
		task = string(match[1])
	})

	It("builds coach with the override tag, which the selftest cannot run without, and passes the arguments after --", func() {
		Expect(task).To(ContainSubstring("go build -tags coach_eval_override"))
		Expect(task).To(ContainSubstring(`detection-selftest --coach "$bin_dir/coach" "$@"`))
	})

	It("installs the pinned TypeScript compiler first, which the detection it runs needs", func() {
		Expect(task).To(ContainSubstring(`depends = ["js-install"]`))
	})

	It("says what each exit status means, and has no exit 3", func() {
		Expect(task).To(ContainSubstring("exit 0, 1 a mutation left H3 green, coach failed on it, or the baseline is not green, 2 the override is absent or the pack has no covered rule to mutate"))
		description := regexp.MustCompile(`description = "([^"]*)"`).FindStringSubmatch(task)
		Expect(description).NotTo(BeNil())
		Expect(description[1]).NotTo(MatchRegexp(`\b3\b`), "the design's section 10 row has three exit codes, 0, 1 and 2")
	})
})
