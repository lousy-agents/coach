package evalharness_test

import (
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalharness"
)

var _ = Describe("the committed hand-authored anti-pattern pack (GitHub issue #986)", func() {
	It("follows the schema the runner enforces, so that `mise run eval-antipatterns` does not exit 2 on it", func() {
		root, err := filepath.Abs(filepath.Join("..", "..", "fixtures", "antipatterns"))
		Expect(err).NotTo(HaveOccurred())
		repository, err := filepath.Abs(filepath.Join("..", "..", ".."))
		Expect(err).NotTo(HaveOccurred())

		fixtures, err := evalharness.LoadAntipatterns(root, repository)

		Expect(err).NotTo(HaveOccurred())
		Expect(fixtures).To(BeNumerically(">", 10), "the pack has more than ten fixtures")
	})
})
