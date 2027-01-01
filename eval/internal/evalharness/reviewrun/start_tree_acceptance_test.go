package reviewrun_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrun"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewtasks"
)

var _ = Describe("A task's hash for the protocol", func() {
	DescribeTable("is the one that the image's tree-state program makes of the files which the author gets (R33)", func(sample string) {
		task, err := reviewtasks.Load(filepath.Join("..", "reviewtasks", "testdata", sample))
		Expect(err).NotTo(HaveOccurred())
		hash, err := reviewrun.StartTree(context.Background(), task)
		Expect(err).NotTo(HaveOccurred())

		present, err := task.PresentProblems()
		Expect(err).NotTo(HaveOccurred())
		dir := GinkgoT().TempDir()
		Expect(task.Build(context.Background(), dir, reviewtasks.Variant{Problems: present})).To(Succeed())
		program, err := os.ReadFile(filepath.Join("..", "reviewsandbox", "image", "bin", "tree-state"))
		Expect(err).NotTo(HaveOccurred())
		command := exec.Command("sh", "-c", strings.Replace(string(program), "cd /work/repo", "", 1), "tree-state", "HEAD")
		command.Dir = dir
		output, err := command.Output()
		Expect(err).NotTo(HaveOccurred())
		Expect(string(output)).To(HavePrefix(hash + "\n"))
	},
		Entry("a Go task, whose unfinished work no commit holds yet", "go-sample"),
		Entry("a TypeScript task, the same", "ts-sample"),
	)
})
