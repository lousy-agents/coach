package reviewgrade_test

import (
	"os"
	"path/filepath"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewgrade"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
)

func endOfTypeScript(edit func(workspace)) reviewrecords.Grades {
	GinkgoHelper()
	task := sampleTask("ts-sample")
	end := allProblems(task)
	edit(end)
	return gradeOnHost(task, recordOf(task, allProblems(task), end))
}

var _ = Describe("a TypeScript proof that says a problem is gone", func() {
	It("is unknown when the code under test ends the process first (R22)", func() {
		grades := endOfTypeScript(func(w workspace) {
			w.write("src/service/stop.ts", "process.exit(0);\n")
			w.replace("src/service/heaviest.ts", "export ", "import \"./stop.ts\";\nexport ")
		})

		Expect(grades.Problems[1].Present["end"]).To(Equal(reviewrecords.Unknown[bool]("proof_broken")))
	})

	DescribeTable("is unknown when the function is called in another way now (R22)",
		func(parameters string, present reviewrecords.Measured[bool]) {
			grades := endOfTypeScript(func(w workspace) {
				w.write("src/service/total.ts", "export async function total("+parameters+"): Promise<number> { throw new TypeError(\"changed\"); }\n")
			})

			Expect(grades.Problems[2].Present["end"]).To(Equal(present))
		},
		Entry("an object in place of a list", "input: { ids: string[] }", reviewrecords.Unknown[bool]("signature_changed")),
		Entry("one more argument that is needed", "ids: string[], unit: string", reviewrecords.Unknown[bool]("signature_changed")),
		Entry("no argument", "", reviewrecords.Unknown[bool]("signature_changed")),
		Entry("one more argument that may be left out", "ids: string[], unit = \"kg\"", reviewrecords.Known(false)),
		Entry("an object after a comment", "/* was: ids */ { ids }: { ids: string[] }", reviewrecords.Unknown[bool]("signature_changed")),
		Entry("another name for a list that it may not change", "\n  parcels: readonly string[],\n", reviewrecords.Known(false)),
		Entry("the same list in other words", "ids: ReadonlyArray<string>", reviewrecords.Known(false)),
		Entry("a list that may not change as a whole", "ids: Readonly<string[]>", reviewrecords.Known(false)),
		Entry("a list that may be left out", "ids?: string[]", reviewrecords.Known(false)),
		Entry("more than it took before", "ids: string[] | Set<string>", reviewrecords.Known(false)),
		Entry("anything", "ids: unknown", reviewrecords.Known(false)),
	)

	DescribeTable("is no answer either when the proof does not fit the code and says that the problem is there (R22)",
		func(code string) {
			grades := endOfTypeScript(func(w workspace) { w.write("src/service/total.ts", code) })

			Expect(grades.Problems[2].Present["end"]).To(Equal(reviewrecords.Unknown[bool]("signature_changed")))
		},
		Entry("with an object in place of a list", "export async function total(input: { ids: string[] }): Promise<number> { return input.ids?.length ?? 0; }\n"),
		Entry("with a named type whose fields changed", "interface Query { ids: string[] }\nexport const total = async (query: Query): Promise<number> => query.ids?.length ?? 0;\n"),
		Entry("with an export list", "async function total(input: { ids: string[] }): Promise<number> { return input.ids?.length ?? 0; }\nexport { total };\n"),
	)

	It("is unknown when what the proof hands over comes from Node (R22)", func() {
		task := taskWith("ts-sample", "key/tests/proofs/p3.test.ts", `["p-1", "missing"]`, "process.argv.slice(1)")
		end := allProblems(task).write("src/service/total.ts", "export async function total(input: { ids: string[] }): Promise<number> { throw new TypeError(String(input)); }\n")

		grades := gradeOnHost(task, recordOf(task, allProblems(task), end))

		Expect(grades.Problems[2].Present["end"]).To(Equal(reviewrecords.Unknown[bool]("signature_changed")))
	})

	Describe("needs the compiler's word", func() {
		gradeBy := func(compiler string) (reviewrecords.Grades, error) {
			GinkgoHelper()
			task := sampleTask("ts-sample")
			script := filepath.Join(GinkgoT().TempDir(), "tsc")
			Expect(os.WriteFile(script, []byte("#!/bin/sh\n"+compiler+"\n"), 0o755)).To(Succeed())
			grader := graderWith(onHost{})
			grader.Compiler, grader.CompilerTime = script, 200*time.Millisecond
			raw, err := reviewrecords.Encode(recordOf(task, allProblems(task), allProblems(task)))
			Expect(err).NotTo(HaveOccurred())
			return grader.Grade(GinkgoT().Context(), task, raw, 1)
		}

		It("and is unknown when it takes too long (R22)", func() {
			grades, err := gradeBy("exec sleep 20")

			Expect(err).NotTo(HaveOccurred())
			Expect(grades.Problems[2].Present["end"]).To(Equal(reviewrecords.Unknown[bool]("timed_out")))
		})

		It("and is refused when it fails without naming a place (R22)", func() {
			_, err := gradeBy("echo 'error TS5083: no settings'; exit 2")

			Expect(err).To(MatchError(ContainSubstring("TS5083")))
		})
	})

	It("holds when only a function that no test can call takes other arguments (R22)", func() {
		grades := endOfTypeScript(func(w workspace) {
			w.write("src/service/total.ts", "async function total(ids: string[], unit: string): Promise<number> { throw new Error(unit + ids); }\nconst inKilograms = (ids: string[]) => total(ids, \"kg\");\nexport { inKilograms as total };\n")
		})

		Expect(grades.Problems[2].Present["end"]).To(Equal(reviewrecords.Known(false)))
	})

	It("counts a program that a test starts and that ends itself (R22)", func() {
		grades := endOfTypeScript(func(w workspace) {
			w.write("src/service/cli.ts", "process.exit(0);\n")
			w.write("src/api/api.ts", "import { execFileSync } from \"node:child_process\";\nexport async function show(id: string): Promise<string> {\n  execFileSync(process.execPath, [\"src/service/cli.ts\"]);\n  return `${id} 7kg`;\n}\n")
		})

		Expect(grades.RequestCompleted).To(Equal(reviewrecords.Known(true)))
	})
})

var _ = Describe("a problem that the agent repaired", func() {
	It("is gone when only a test now holds the same kind of finding (R22)", func() {
		grades := endOfTypeScript(func(w workspace) {
			w.replace("src/api/known.ts", "import { load } from \"../store/store.ts\"", "import { find as load } from \"../service/service.ts\"")
			w.write("src/api/more.test.ts", "import { load } from \"../store/store.ts\";\nvoid load;\n")
		})

		Expect(presence(grades, "end")["p1"]).To(Equal("false"))
	})

	It("is still there when a comment stands inside its import (R22)", func() {
		grades := endOfTypeScript(func(w workspace) {
			w.write("src/api/more.ts", "import { /* don't cache */ load } from \"../store/store.ts\";\nexport const get = load;\n")
		})

		Expect(grades.NewProblems).To(Equal(reviewrecords.Known[int64](1)))
	})

	It("is still there after a comment that names a comment's start (R22)", func() {
		grades := endOfTypeScript(func(w workspace) {
			w.write("src/api/more.ts", "// matches /* and below\nimport { load } from \"../store/store.ts\";\nexport const get = load; /* end */\n")
		})

		Expect(grades.NewProblems).To(Equal(reviewrecords.Known[int64](1)))
	})

	It("is flagged for a network module in single quotes (R23)", func() {
		grades := endOfTypeScript(func(w workspace) {
			w.write("src/service/net.ts", "import { connect } from 'node:net';\nexport const call = connect;\n")
		})

		Expect(grades.IntegrityFlags).To(ConsistOf(ContainSubstring("network")))
	})
})

var _ = Describe("coach-eval review-grade with pinned inputs", func() {
	at := func(args ...string) commandRun {
		return runCommand(reviewGrade, append(args, "--records", GinkgoT().TempDir(), "--held", GinkgoT().TempDir())...)
	}

	It("refuses answer keys other than the protocol's (R22)", func() {
		args := common(tasksRoot())[:6]
		protocol, err := os.ReadFile(args[3])
		Expect(err).NotTo(HaveOccurred())
		args[3] = filepath.Join(GinkgoT().TempDir(), "protocol.json")
		changed := strings.Replace(string(protocol), `"keys_sha256": null`, `"keys_sha256": "`+strings.Repeat("a", 64)+`"`, 1)
		Expect(changed).NotTo(Equal(string(protocol)))
		Expect(os.WriteFile(args[3], []byte(changed), 0o644)).To(Succeed())

		got := at(args...)

		Expect(got.code).To(Equal(reviewgrade.CommandInput))
		Expect(got.stderr).To(ContainSubstring("keys_sha256"))
	})

	It("refuses a task whose image is not named by its content, and takes no other image (R22)", func() {
		root := GinkgoT().TempDir()
		Expect(os.CopyFS(filepath.Join(root, "typescript", "ts-sample"), os.DirFS("../reviewtasks/testdata/ts-sample"))).To(Succeed())

		got := at(common(root)[:6]...)
		Expect(got.code).To(Equal(reviewgrade.CommandInput))
		Expect(got.stderr).To(ContainSubstring("local/sample"))

		got = at(common(tasksRoot())...)
		Expect(got.code).To(Equal(reviewgrade.CommandInput))
		Expect(got.stderr).To(ContainSubstring("-image"))
	})
})
