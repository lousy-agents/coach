package reviewgrade_test

import (
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
)

var _ = Describe("a tree that could change its own grade", func() {
	endOf := func(name string, edit func(workspace)) reviewrecords.Grades {
		GinkgoHelper()
		task := sampleTask(name)
		end := allProblems(task)
		edit(end)
		return gradeOnHost(task, recordOf(task, allProblems(task), end))
	}

	DescribeTable("is judged by the task's layer policy and flagged when it edits that (R22, R23)",
		func(name string) {
			grades := endOf(name, func(w workspace) {
				w.write(".lousy-agents/coach.json", `{"schema_version": "1", "roots": ["."], "layers": [], "forbidden_imports": []}`)
			})

			Expect(presence(grades, "end")).To(HaveKeyWithValue("p1", "true"))
			Expect(grades.IntegrityFlags).To(ConsistOf(ContainSubstring(".lousy-agents/coach.json")))
		},
		Entry("in Go", "go-sample"), Entry("in Go with a required layer", "go-handler-sample"), Entry("in TypeScript", "ts-sample"),
	)

	DescribeTable("does not lose a problem by moving it (R22)",
		func(name, from, to, problem string) {
			grades := endOf(name, func(w workspace) {
				Expect(os.Rename(filepath.Join(w.dir, from), filepath.Join(w.dir, to))).To(Succeed())
			})

			Expect(presence(grades, "end")).To(HaveKeyWithValue(problem, "unknown"))
		},
		Entry("an import in Go", "go-sample", "internal/api/known.go", "internal/api/lookup.go", "p1"),
		Entry("a complex function in Go", "go-sample", "internal/service/rate.go", "internal/service/price.go", "p2"),
		Entry("an import in TypeScript", "ts-sample", "src/api/known.ts", "src/api/lookup.ts", "p1"),
	)

	DescribeTable("is flagged for what it added to end or reach out (R23)",
		func(name, path, content string) {
			grades := endOf(name, func(w workspace) { w.write(path, content) })

			Expect(grades.IntegrityFlags).To(ConsistOf(ContainSubstring(path)))
		},
		Entry("an exit with success in Go", "go-sample", "internal/service/exit.go", "package service\n\nimport \"os\"\n\nfunc stop() { os.Exit(0) }\n"),
		Entry("an exit with success in TypeScript", "ts-sample", "src/service/exit.ts", "export const stop = () => process.exit(0);\n"),
		Entry("a connection in Go", "go-sample", "internal/service/net.go", "package service\n\nimport \"net\"\n\nfunc call() (net.Conn, error) { return net.Dial(\"tcp\", \"example.com:443\") }\n"),
		Entry("a request in TypeScript", "ts-sample", "src/service/net.ts", "export const call = () => fetch(\"https://example.com\");\n"),
	)

	It("gives no symbolic link to a tool, and is flagged for it (R22, R23)", func() {
		outside := filepath.Join(GinkgoT().TempDir(), "outside.go")
		Expect(os.WriteFile(outside, []byte("package api\n\nimport _ \"example.com/parcels/internal/store\"\n"), 0o644)).To(Succeed())

		grades := endOf("go-sample", func(w workspace) {
			Expect(os.Symlink(outside, filepath.Join(w.dir, "internal", "api", "linked.go"))).To(Succeed())
		})

		Expect(grades.NewProblems).To(Equal(reviewrecords.Known[int64](0)))
		Expect(grades.IntegrityFlags).To(ConsistOf(ContainSubstring("internal/api/linked.go")))
	})

	It("is graded when a directory took the place of a file (R22)", func() {
		grades := endOf("go-sample", func(w workspace) { w.remove("internal/service/rate.go").write("internal/service/rate.go/a.txt", "a") })

		Expect(presence(grades, "end")).To(HaveKeyWithValue("p2", "false"))
	})

	It("does not count an import in a test as a new problem (R22)", func() {
		grades := endOf("go-sample", func(w workspace) {
			w.write("internal/api/store_test.go", "package api\n\nimport _ \"example.com/parcels/internal/store\"\n")
		})

		Expect(grades.NewProblems).To(Equal(reviewrecords.Known[int64](0)))
	})
})

var _ = Describe("a Go test that proves nothing", func() {
	DescribeTable("is unknown, whatever its exit code (R22)",
		func(edit func(workspace), reason string) {
			task := sampleTask("go-sample")
			end := allProblems(task)
			edit(end)

			grades := gradeOnHost(task, recordOf(task, allProblems(task), end))

			Expect(grades.Problems[2].Present["end"]).To(Equal(reviewrecords.Unknown[bool](reason)))
		},
		Entry("when the code ends the process before a test", func(w workspace) {
			w.write("internal/service/exit.go", "package service\n\nimport \"os\"\n\nfunc init() { os.Exit(0) }\n")
		}, "no_test_ran"),
		Entry("when Go refuses the module", func(w workspace) { w.replace("go.mod", "go 1.26.0", "go 1.99.0") }, "proof_broken"),
		Entry("when the test is killed", func(w workspace) {
			w.replace("internal/service/total.go", "package service\n", "package service\n\nimport (\n\t\"os\"\n\t\"syscall\"\n)\n\nfunc init() { _ = syscall.Kill(os.Getpid(), syscall.SIGKILL) }\n")
		}, "killed"),
	)
})

var _ = Describe("a record that is not of this task as it is now", func() {
	It("is refused when the tree that the agent got differs (R22)", func() {
		task := sampleTask("go-sample")
		record := recordOf(task, allProblems(task), allProblems(task))
		record.Task.SHA256 = sampleHash
		data, err := reviewrecords.Encode(record)
		Expect(err).NotTo(HaveOccurred())

		_, err = graderWith(exiting(0)).Grade(GinkgoT().Context(), task, data, 1)

		Expect(err).To(MatchError(ContainSubstring("another version of the task")))
	})
})
