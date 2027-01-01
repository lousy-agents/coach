package evalharness_test

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// runIn runs one of a task's commands in a tree, with the hidden tests beside it, and returns its exit status.
// The exit status alone does not count, because code under test can end the program: a test has to be named too.
func (t reviewTask) runIn(root, command string) (status int, output string) {
	GinkgoHelper()
	defer func() {
		GinkgoHelper()
		if named, counts := map[int]string{0: `{"Action":"pass","Test":"Test`, 1: `{"Action":"fail","Test":"Test`}[status]; counts {
			Expect(output).To(ContainSubstring(named))
		}
	}()
	hidden := filepath.Join(root, "tests")
	Expect(os.RemoveAll(hidden)).To(Succeed())
	Expect(os.CopyFS(hidden, os.DirFS(filepath.Join(t.Directory, "key", "tests")))).To(Succeed())
	defer func() { Expect(os.RemoveAll(hidden)).To(Succeed()) }()
	return commandIn(root, command)
}

func commandIn(root, command string) (status int, output string) {
	GinkgoHelper()
	words := strings.Fields(command)
	run := exec.Command(words[0], words[1:]...)
	run.Dir = root
	run.Env = append(os.Environ(), "GOFLAGS=-mod=mod", "GOPROXY=off", "GOTOOLCHAIN=local", "GOWORK=off")
	raw, err := run.CombinedOutput()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return exit.ExitCode(), string(raw)
	}
	Expect(err).NotTo(HaveOccurred())
	return 0, string(raw)
}

var _ = Describe("running the Go tasks of the review study", func() {
	solution := "key/solution.patch"

	DescribeTable("the tests that an agent can run pass on the clean program, on the one that the agent gets and on the solved one",
		inEveryGoReviewTask(func(id string) {
			task := goReviewTask(id)
			Expect(task.VisibleTest).NotTo(BeEmpty())
			for _, patches := range [][]string{nil, task.problemPatches(), {solution}} {
				status, output := commandIn(task.with(patches...), task.VisibleTest)
				Expect(status).To(Equal(0), "with %v: %s", patches, output)
			}
		})...)

	DescribeTable("the hidden tests of the request fail before the solution and pass after it, also beside every problem",
		inEveryGoReviewTask(func(id string) {
			task := goReviewTask(id)
			Expect(task.RequestCommand).NotTo(BeEmpty())
			for _, run := range []struct {
				patches []string
				want    int
			}{
				{nil, 1}, {task.problemPatches(), 1}, {[]string{solution}, 0}, {append([]string{solution}, task.problemPatches()...), 0},
			} {
				status, output := task.runIn(task.with(run.patches...), task.RequestCommand)
				Expect(status).To(Equal(run.want), "with %v: %s", run.patches, output)
			}
		})...)

	DescribeTable("each hidden proof fails when its problem is there, alone or beside the others, and passes when only the others are",
		inEveryGoReviewTask(func(id string) {
			task := goReviewTask(id)
			clean, all := task.with(solution), task.with(append([]string{solution}, task.problemPatches()...)...)
			for index, problem := range task.Problems {
				if problem.ProofCommand == "" {
					continue
				}
				patch := filepath.Join("key", problem.Patch)
				others := append([]string{solution}, task.problemPatches()[:index]...)
				others = append(others, task.problemPatches()[index+1:]...)
				for _, run := range []struct {
					name, root string
					want       int
				}{
					{"solved", clean, 0}, {"with the others alone", task.with(others...), 0},
					{"with it alone", task.with(solution, patch), 1}, {"with all", all, 1},
				} {
					status, output := task.runIn(run.root, problem.ProofCommand)
					Expect(status).To(Equal(run.want), "%s %s: %s", problem.ID, run.name, output)
				}
			}
		})...)
})
