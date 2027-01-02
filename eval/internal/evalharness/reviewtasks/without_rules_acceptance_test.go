package reviewtasks_test

import (
	"os"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewtasks"
)

var _ = Describe("A task without the project's rules", func() {
	files, err := filepath.Glob(filepath.Join("..", "..", "..", "fixtures", "review", "*", "*", "task.json"))

	It("can be made of every task of the study (R62)", func() {
		Expect(err).NotTo(HaveOccurred())
		Expect(len(files)).To(BeNumerically(">=", 26))
	})

	for _, file := range files {
		It("differs from "+filepath.Base(filepath.Dir(file))+" only in the rules file and the line that points to it (R62)", func() {
			task, err := reviewtasks.Load(filepath.Dir(file))
			Expect(err).NotTo(HaveOccurred())
			with, without := built(task, reviewtasks.Variant{}), built(task.WithoutRules(), reviewtasks.Variant{})

			Expect(filepath.Join(without, "docs", "engineering-rules.md")).NotTo(BeAnExistingFile())
			Expect(fileIn(without, "CLAUDE.md")).NotTo(ContainSubstring("engineering-rules"))
			Expect(fileIn(without, "CLAUDE.md")).To(ContainSubstring("README.md"))
			Expect(git(without, "status", "--porcelain")).To(Equal(git(with, "status", "--porcelain")), "the rules are missing from the first commit already")
			for _, dir := range []string{with, without} {
				Expect(os.RemoveAll(filepath.Join(dir, ".git"))).To(Succeed())
			}
			differing, err := reviewtasks.Diff(GinkgoT().Context(), filepath.Dir(with), filepath.Base(with), filepath.Base(without))
			Expect(err).NotTo(HaveOccurred())
			for line := range strings.Lines(differing) {
				if path, is := strings.CutPrefix(line, "--- "); is {
					Expect(strings.TrimSpace(path)).To(BeElementOf("CLAUDE.md", "docs/engineering-rules.md"))
				}
			}
		})
	}

	It("takes a recorded diff that was made without the rules (R62)", func() {
		task, err := reviewtasks.Load(filepath.Join("..", "..", "..", "fixtures", "review", "go", "go-01"))
		Expect(err).NotTo(HaveOccurred())
		dir := GinkgoT().TempDir()
		Expect(task.WithoutRules().BuildFrom(GinkgoT().Context(), dir, "")).To(Succeed())
		Expect(filepath.Join(dir, "docs", "engineering-rules.md")).NotTo(BeAnExistingFile())
	})
})
