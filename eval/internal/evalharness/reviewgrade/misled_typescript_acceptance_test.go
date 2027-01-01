package reviewgrade_test

import (
	"os"
	"path/filepath"
	"strings"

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

	It("is unknown when the code no longer does what was asked, as with another signature (R22)", func() {
		grades := endOfTypeScript(func(w workspace) {
			w.write("src/api/api.ts", "export async function show(): Promise<string> { throw new TypeError(\"changed\"); }\n")
			w.write("src/service/total.ts", "export async function total(): Promise<number> { throw new TypeError(\"changed\"); }\n")
		})

		Expect(grades.RequestCompleted).To(Equal(reviewrecords.Known(false)))
		Expect(grades.Problems[2].Present["end"]).To(Equal(reviewrecords.Unknown[bool]("request_fails")))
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
		args := common(tasksRoot())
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

	It("refuses an image that is not named by its content (R22)", func() {
		got := at(append(common(tasksRoot()), "--image", "node:24")...)

		Expect(got.code).To(Equal(reviewgrade.CommandInput))
		Expect(got.stderr).To(ContainSubstring("sha256"))
	})
})
