package reviewrun_test

import (
	"context"
	"os/exec"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrun"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewtasks"
)

var _ = Describe("A task's hash for the protocol", func() {
	It("is that of the files, modes and names which the author gets, planted problems included (R33)", func() {
		task, err := reviewtasks.Load(filepath.Join("..", "reviewtasks", "testdata", "go-sample"))
		Expect(err).NotTo(HaveOccurred())
		hash, err := reviewrun.StartTree(context.Background(), task)
		Expect(err).NotTo(HaveOccurred())

		present, err := task.PresentProblems()
		Expect(err).NotTo(HaveOccurred())
		dir := GinkgoT().TempDir()
		Expect(task.Build(context.Background(), dir, reviewtasks.Variant{Problems: present})).To(Succeed())
		listing, err := exec.Command("git", "-C", dir, "ls-files", "--stage").Output()
		Expect(err).NotTo(HaveOccurred())
		Expect(hash).To(Equal(reviewrecords.SHA256(listing)))
	})
})
