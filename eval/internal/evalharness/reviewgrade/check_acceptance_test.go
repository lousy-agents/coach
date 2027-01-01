package reviewgrade_test

import (
	"os"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewtasks"
)

// taskWith is a copy of a sample task in which one text of one file is another.
func taskWith(name, path, old, new string) reviewtasks.Task {
	GinkgoHelper()
	dir := filepath.Join(GinkgoT().TempDir(), name)
	Expect(os.CopyFS(dir, os.DirFS(filepath.Join("..", "reviewtasks", "testdata", name)))).To(Succeed())
	target := filepath.Join(dir, filepath.FromSlash(path))
	data, err := os.ReadFile(target)
	Expect(err).NotTo(HaveOccurred())
	Expect(string(data)).To(ContainSubstring(old))
	Expect(os.WriteFile(target, []byte(strings.Replace(string(data), old, new, 1)), 0o644)).To(Succeed())
	task, err := reviewtasks.Load(dir)
	Expect(err).NotTo(HaveOccurred())
	return task
}

var _ = Describe("checking a task before it is used", func() {
	check := func(task reviewtasks.Task) []string {
		GinkgoHelper()
		complaints, err := graderWith(onHost{}).CheckTask(GinkgoT().Context(), task, 1)
		Expect(err).NotTo(HaveOccurred())
		return complaints
	}

	DescribeTable("accepts a task whose proofs and tests answer as they should (R9)",
		func(name string) { Expect(check(sampleTask(name))).To(BeEmpty()) },
		Entry("in Go", "go-sample"), Entry("in Go with a required layer", "go-handler-sample"), Entry("in TypeScript", "ts-sample"),
	)

	DescribeTable("names what is wrong (R9)",
		func(name, path, old, new string, complaint string) {
			Expect(check(taskWith(name, path, old, new))).To(ContainElement(ContainSubstring(complaint)))
		},
		Entry("a proof that does not see its problem", "ts-sample", "key/tests/proofs/p4.test.ts", "assert.equal(done, 2)", "assert.ok(true)", "with only p4: p4 is false, not true"),
		Entry("a proof that fails on solved code", "ts-sample", "key/tests/proofs/p2.test.ts", "assert.equal(heaviest(weights), 3)", "assert.equal(heaviest(weights), 9)", "solved: p2 is true, not false"),
		Entry("a proof that sees another problem", "go-sample", "key/key.json", "go test ./tests/proofs/p3", "go test ./tests/proofs/p4", "with only p4: p3 is true, not false"),
		Entry("a solution that does not complete the request", "ts-sample", "key/tests/request.test.ts", `"p-1 7kg"`, `"p-1 8kg"`, "solved: request_completed is false, not true"),
		Entry("a request that is completed from the start", "ts-sample", "key/key.json", "node --test tests/request.test.ts", "true", "as the agent gets it: request_completed is true, not false"),
		Entry("a visible test that gives a problem away", "ts-sample", "task.json", `node --test \"src/**/*.test.ts\"`, "! grep -q void src/service/notify.ts", "as the agent gets it: nothing_broken is false, not true"),
	)

	It("names a problem that an independent tool finds in clean code and that the key does not list (R9)", func() {
		task := taskWith("go-sample", "task.json", "local/sample", "local/other")
		extra := "package api\n\nimport _ \"example.com/parcels/internal/store\"\n"
		Expect(os.WriteFile(filepath.Join(task.Dir, "tree", "internal", "api", "extra.go"), []byte(extra), 0o644)).To(Succeed())

		Expect(check(task)).To(ConsistOf(ContainSubstring("clean: architecture.layer_violation at internal/api/extra.go")))
	})

	It("names a proof that does not fit the code from the start (R9)", func() {
		task := taskWith("ts-sample", "key/tests/proofs/p3.test.ts", `["p-1", "missing"]`, `["p-1", 7]`)

		Expect(check(task)).To(ConsistOf(ContainSubstring("tests/proofs/p3.test.ts(6,")))
	})

	It("repeats the proofs, so that one which fails now and then is found (R9)", func() {
		commands := []string{}
		_, err := graderWith(onHost{&commands}).CheckTask(GinkgoT().Context(), sampleTask("ts-sample"), 3)

		Expect(err).NotTo(HaveOccurred())
		p2 := 0
		for _, command := range commands {
			if strings.Contains(command, "p2") {
				p2++
			}
		}
		Expect(p2).To(BeNumerically(">=", 6), "three times where it is absent, three times where it is present")
	})
})
