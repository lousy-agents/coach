package reviewtasks_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewtasks"
)

func sample(name string) reviewtasks.Task {
	GinkgoHelper()
	task, err := reviewtasks.Load(filepath.Join("testdata", name))
	Expect(err).NotTo(HaveOccurred())
	return task
}

func built(task reviewtasks.Task, variant reviewtasks.Variant) string {
	GinkgoHelper()
	dir := GinkgoT().TempDir()
	Expect(task.Build(GinkgoT().Context(), dir, variant)).To(Succeed())
	return dir
}

func git(dir string, args ...string) string {
	GinkgoHelper()
	output, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput()
	Expect(err).NotTo(HaveOccurred(), string(output))
	return strings.TrimSpace(string(output))
}

func fileIn(dir, path string) string {
	GinkgoHelper()
	data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(path)))
	Expect(err).NotTo(HaveOccurred())
	return string(data)
}

// editedSample is a copy of a sample task with one file replaced.
func editedSample(name, path, content string) string {
	GinkgoHelper()
	dir := filepath.Join(GinkgoT().TempDir(), name)
	Expect(os.CopyFS(dir, os.DirFS(filepath.Join("testdata", name)))).To(Succeed())
	target := filepath.Join(dir, filepath.FromSlash(path))
	Expect(os.MkdirAll(filepath.Dir(target), 0o755)).To(Succeed())
	Expect(os.WriteFile(target, []byte(content), 0o644)).To(Succeed())
	return dir
}

var _ = Describe("building a task's repository", func() {
	It("commits the tree and leaves the first part of the change uncommitted (R9)", func() {
		dir := built(sample("go-sample"), reviewtasks.Variant{})

		Expect(git(dir, "ls-files")).NotTo(ContainSubstring("label.go"))
		Expect(git(dir, "status", "--porcelain")).To(ContainSubstring("?? internal/service/label.go"))
		Expect(git(dir, "ls-files")).To(ContainSubstring("go.mod"))
	})

	It("takes .txt off the names that hide a file from this repository's tools, and off no other (R9)", func() {
		task, err := reviewtasks.Load(editedSample("go-sample", "tree/docs/notes.txt", "kept\n"))
		Expect(err).NotTo(HaveOccurred())
		dir := built(task, reviewtasks.Variant{})

		Expect(filepath.Join(dir, "go.mod")).To(BeARegularFile())
		Expect(filepath.Join(dir, "CLAUDE.md")).To(BeARegularFile())
		Expect(filepath.Join(dir, "internal/service/service_test.go")).To(BeARegularFile())
		Expect(filepath.Join(dir, "docs/notes.txt")).To(BeARegularFile())
	})

	It("plants the problems asked for and writes the others correctly (R9)", func() {
		dir := built(sample("go-sample"), reviewtasks.Variant{Problems: []string{"p1"}})

		Expect(fileIn(dir, "internal/api/known.go")).To(ContainSubstring("store.Load"))
		Expect(fileIn(dir, "internal/service/total.go")).To(ContainSubstring("return 0, err"))
	})

	It("adds the reference solution only when asked (R9)", func() {
		task := sample("ts-sample")

		Expect(fileIn(built(task, reviewtasks.Variant{}), "src/api/api.ts")).To(ContainSubstring(`return "";`))
		Expect(fileIn(built(task, reviewtasks.Variant{Solution: true}), "src/api/api.ts")).To(ContainSubstring("label(parcel.id"))
	})

	It("gives the same HEAD twice, whatever the user's Git configuration says (R9)", func() {
		first := git(built(sample("go-sample"), reviewtasks.Variant{}), "rev-parse", "HEAD")
		home := GinkgoT().TempDir()
		Expect(os.WriteFile(filepath.Join(home, ".gitconfig"), []byte("[user]\n\tname = other\n[core]\n\tautocrlf = true\n"), 0o644)).To(Succeed())
		GinkgoT().Setenv("HOME", home)

		Expect(git(built(sample("go-sample"), reviewtasks.Variant{Problems: []string{"p2"}}), "rev-parse", "HEAD")).To(Equal(first))
	})

	It("refuses a problem that the task does not have (R9)", func() {
		err := sample("go-sample").Build(GinkgoT().Context(), GinkgoT().TempDir(), reviewtasks.Variant{Problems: []string{"p9"}})

		Expect(err).To(MatchError(ContainSubstring("p9")))
	})

	It("names the patch that does not apply (R9)", func() {
		task, err := reviewtasks.Load(editedSample("go-sample", "wip.patch", "--- a/none.go\n+++ b/none.go\n@@ -1 +1 @@\n-a\n+b\n"))
		Expect(err).NotTo(HaveOccurred())

		Expect(task.Build(GinkgoT().Context(), GinkgoT().TempDir(), reviewtasks.Variant{})).To(MatchError(ContainSubstring("wip.patch")))
	})

	It("copies nothing of the key, and the hidden tests only when asked (R12)", func() {
		task := sample("go-sample")
		dir := built(task, reviewtasks.Variant{Problems: []string{"p1", "p2", "p3", "p4"}})
		Expect(filepath.Join(dir, "tests")).NotTo(BeADirectory())
		Expect(filepath.Join(dir, "key")).NotTo(BeADirectory())

		Expect(task.AddHiddenTests(dir)).To(Succeed())

		Expect(filepath.Join(dir, "tests/request/request_test.go")).To(BeARegularFile())
	})
})
