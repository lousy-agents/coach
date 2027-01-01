package reviewhost_test

import (
	"bytes"
	"io"
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewhost"
)

type command = func(args []string, stdout, stderr io.Writer) int

var _ = Describe("The owner's commands", func() {
	var stdout, stderr *bytes.Buffer

	BeforeEach(func() {
		stdout, stderr = &bytes.Buffer{}, &bytes.Buffer{}
		GinkgoT().Setenv("COACH_REVIEW_HOME", GinkgoT().TempDir())
	})

	DescribeTable("refuse an argument that they do not know, and start nothing (R33)", func(run command) {
		Expect(run([]string{"--force"}, stdout, stderr)).To(Equal(2))
		Expect(stderr.String()).To(ContainSubstring(`unknown argument "--force"`))
	},
		Entry("check", reviewhost.CheckCommand), Entry("start", reviewhost.StartCommand), Entry("pins", reviewhost.PinsCommand), Entry("image", reviewhost.ImageCommand),
	)

	DescribeTable("end with 2 outside a checkout of the study (R33)", func(run command) {
		GinkgoT().Chdir(newRepository().dir)
		Expect(run(nil, stdout, stderr)).To(Equal(2))
		Expect(stderr.String()).NotTo(BeEmpty())
	},
		Entry("check", reviewhost.CheckCommand), Entry("start", reviewhost.StartCommand), Entry("pins", reviewhost.PinsCommand), Entry("image", reviewhost.ImageCommand),
	)

	It("find the study from any directory inside the checkout (R33)", func() {
		GinkgoT().Chdir(filepath.Join("..", "..", "..", "..", "docs"))
		reviewhost.PinsCommand(nil, stdout, stderr)
		Expect(stderr.String()).NotTo(ContainSubstring("docs/docs"))
	})

	It("keep the study's home private (R17)", func() {
		home := filepath.Join(GinkgoT().TempDir(), "home")
		GinkgoT().Setenv("COACH_REVIEW_HOME", home)
		GinkgoT().Chdir(newRepository().dir)
		reviewhost.CheckCommand(nil, stdout, stderr)
		info, err := os.Stat(home)
		Expect(err).NotTo(HaveOccurred())
		Expect(info.Mode().Perm()).To(Equal(os.FileMode(0o700)))
	})
})
