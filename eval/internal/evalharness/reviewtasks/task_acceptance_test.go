package reviewtasks_test

import (
	"os"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewtasks"
)

var _ = Describe("reading a task", func() {
	It("gives its facts, its request and the problems that it carries (R9)", func() {
		task := sample("go-sample")

		Expect(task.Language).To(Equal("go"))
		Expect(task.Request).To(Equal("Finish the request."))
		Expect(task.PresentProblems()).To(Equal([]string{"p1", "p2", "p3", "p4"}))
	})

	It("has no present problem when the task carries none, though its key lists the places (R9)", func() {
		facts := strings.Replace(fileIn("testdata/go-sample", "task.json"), `"has_problems": true`, `"has_problems": false`, 1)
		task, err := reviewtasks.Load(editedSample("go-sample", "task.json", facts))
		Expect(err).NotTo(HaveOccurred())

		Expect(task.PresentProblems()).To(BeEmpty())
	})

	DescribeTable("refuses a task that breaks the format, naming what is wrong (R9)",
		func(path string, edit func(string) string, reason string) {
			dir := filepath.Join("testdata", "go-sample")
			content := ""
			if _, err := os.Stat(filepath.Join(dir, path)); err == nil {
				content = fileIn(dir, path)
			}
			_, err := reviewtasks.Load(editedSample("go-sample", path, edit(content)))

			Expect(err).To(MatchError(ContainSubstring(reason)))
		},
		Entry("an id that is not the directory's name", "task.json", replacing(`"go-sample"`, `"go-01"`), "go-01"),
		Entry("an unknown language", "task.json", replacing(`"language": "go"`, `"language": "rust"`), "rust"),
		Entry("no visible test", "task.json", replacing(`go test ./...`, ``), "visible test"),
		Entry("an empty request", "request.md", func(string) string { return "\n" }, "request"),
		Entry("settings for the agent", "tree/.claude/settings.json", func(string) string { return "{}" }, ".claude"),
	)

	DescribeTable("refuses a key that could not be graded (R9)",
		func(old, new, reason string) {
			key := strings.Replace(fileIn("testdata/go-sample", "key/key.json"), old, new, 1)
			task, err := reviewtasks.Load(editedSample("go-sample", "key/key.json", key))
			Expect(err).NotTo(HaveOccurred())

			_, err = task.Key()

			Expect(err).To(MatchError(ContainSubstring(reason)))
		},
		Entry("no command for the request's tests", `"request_command": "go test ./tests/request"`, `"request_command": ""`, "request_command"),
		Entry("a problem listed twice", `"id": "p2"`, `"id": "p1"`, `"p1" is listed twice`),
		Entry("a proof that is not known", `"proof": "gocognit"`, `"proof": "coach"`, `"coach" is not known`),
		Entry("a test proof without its command", `"proof_command": "go test ./tests/proofs/p3"`, `"proof_command": ""`, "proof_command"),
		Entry("a field that the format does not have", `"request_command"`, `"note": "x", "request_command"`, "note"),
		Entry("a class that the study does not have", `"class": "dropped_error"`, `"class": "lost_error"`, "lost_error"),
		Entry("a site without lines", `"start_line": 6`, `"start_line": 0`, "lines"),
		Entry("another version", `"schema_version": "1"`, `"schema_version": "2"`, "schema_version"),
	)

	It("reads every task under a language directory in the order of the ids (R9)", func() {
		root := GinkgoT().TempDir()
		Expect(os.CopyFS(filepath.Join(root, "typescript", "ts-sample"), os.DirFS("testdata/ts-sample"))).To(Succeed())
		Expect(os.CopyFS(filepath.Join(root, "go", "go-sample"), os.DirFS("testdata/go-sample"))).To(Succeed())

		tasks, err := reviewtasks.LoadAll(root)

		Expect(err).NotTo(HaveOccurred())
		Expect(tasks).To(HaveExactElements(HaveField("ID", "go-sample"), HaveField("ID", "ts-sample")))
	})
})

func replacing(old, new string) func(string) string {
	return func(content string) string { return strings.Replace(content, old, new, 1) }
}

var _ = Describe("the hash of a set of tasks", func() {
	hashes := func(dir string) reviewtasks.Hashes {
		GinkgoHelper()
		task, err := reviewtasks.Load(dir)
		Expect(err).NotTo(HaveOccurred())
		hashes, err := reviewtasks.HashSet([]reviewtasks.Task{task})
		Expect(err).NotTo(HaveOccurred())
		return hashes
	}

	DescribeTable("changes with what an agent sees and with the key apart (R33)",
		func(path string, tasksChange, keysChange bool) {
			before := hashes(editedSample("go-sample", "request.md", "Finish the request.\n"))
			after := hashes(editedSample("go-sample", path, "changed\n"))

			Expect(after.Tasks != before.Tasks).To(Equal(tasksChange))
			Expect(after.Keys != before.Keys).To(Equal(keysChange))
		},
		Entry("the request", "request.md", true, false),
		Entry("a file of the tree", "tree/docs/engineering-rules.md", true, false),
		Entry("the solution", "key/solution.patch", false, true),
		Entry("a new file of the key", "key/tests/extra.txt", false, true),
	)
})
