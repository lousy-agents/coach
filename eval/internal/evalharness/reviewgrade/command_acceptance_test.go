package reviewgrade_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewgrade"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
)

// runInMount is a stand-in docker that runs the command on this machine, in the directory that would be mounted.
const runInMount = `for last; do :; done; cd "$(echo "$*" | sed 's/.*source=\([^,]*\),.*/\1/')" && { sh -c "$last"; exit $(($? + 10)); }`

type commandRun struct {
	code           int
	stdout, stderr string
}

func runCommand(command func([]string, *bytes.Buffer, *bytes.Buffer) int, args ...string) commandRun {
	var stdout, stderr bytes.Buffer
	code := command(args, &stdout, &stderr)
	return commandRun{code, stdout.String(), stderr.String()}
}

func reviewCheck(args []string, stdout, stderr *bytes.Buffer) int {
	return reviewgrade.CheckCommand(args, stdout, stderr)
}

func reviewGrade(args []string, stdout, stderr *bytes.Buffer) int {
	return reviewgrade.GradeCommand(args, stdout, stderr)
}

func tasksRoot() string {
	GinkgoHelper()
	root := GinkgoT().TempDir()
	task := filepath.Join(root, "typescript", "ts-sample")
	Expect(os.CopyFS(task, os.DirFS("../reviewtasks/testdata/ts-sample"))).To(Succeed())
	workspace{task}.replace("task.json", "local/sample", "sample@sha256:"+sampleHash)
	return root
}

// openProtocol has the study's rules without its pinned answer keys, which are not the sample's.
func openProtocol() string {
	GinkgoHelper()
	data, err := os.ReadFile("../../../../docs/evaluation/review-study/protocol.draft.json")
	Expect(err).NotTo(HaveOccurred())
	var document map[string]any
	Expect(json.Unmarshal(data, &document)).To(Succeed())
	document["seeds"].(map[string]any)["keys_sha256"] = nil
	data, err = json.MarshalIndent(document, "", "  ")
	Expect(err).NotTo(HaveOccurred())
	path := filepath.Join(GinkgoT().TempDir(), "protocol.json")
	Expect(os.WriteFile(path, data, 0o600)).To(Succeed())
	return path
}

func common(tasks string) []string {
	return []string{"--tasks", tasks, "--protocol", openProtocol(), "--eval-module", "../../..", "--image", "sample@sha256:" + sampleHash}
}

var _ = Describe("coach-eval review-check", func() {
	It("says ok for a usable task (R9)", func() {
		standInDocker(runInMount)

		got := runCommand(reviewCheck, append(common(tasksRoot()), "--repeats", "1")...)

		Expect(got).To(Equal(commandRun{stdout: "ok ts-sample\n"}))
	})

	It("fails and names what is wrong with a task (R9)", func() {
		standInDocker("exit 10")

		got := runCommand(reviewCheck, append(common(tasksRoot()), "--repeats", "1")...)

		Expect(got.code).To(Equal(reviewgrade.CommandFailed))
		Expect(got.stderr).To(ContainSubstring("FAIL ts-sample solved with only p2: p2 is false, not true"))
	})

	DescribeTable("refuses input that it cannot use (R9)", func(edit func([]string) []string, reason string) {
		got := runCommand(reviewCheck, edit(common(tasksRoot()))...)

		Expect(got.code).To(Equal(reviewgrade.CommandInput))
		Expect(got.stderr).To(ContainSubstring(reason))
	},
		Entry("no tasks there", func(args []string) []string { args[1] = "testdata"; return args }, "no task"),
		Entry("no protocol", func(args []string) []string { args[3] = "missing.json"; return args }, "missing.json"),
		Entry("a protocol without matching rules", func(args []string) []string { args[3] = "../reviewtasks/testdata/ts-sample/key/key.json"; return args }, "matching"),
		Entry("a task that is not there", func(args []string) []string { return append(args, "--only", "ts-99") }, "ts-99"),
	)
})

var _ = Describe("coach-eval review-grade", func() {
	type records struct{ dir, held string }
	// saved stores one record of the TypeScript sample, as the runner does.
	savedFor := func(protocol string) records {
		GinkgoHelper()
		at := records{filepath.Join(GinkgoT().TempDir(), "raw"), filepath.Join(GinkgoT().TempDir(), "held")}
		task := sampleTask("ts-sample")
		tree := allProblems(task)
		record := recordOf(task, tree, tree, perfectReview(task)...)
		record.Protocol.SHA256 = protocol
		_, err := reviewrecords.Store{Dir: at.dir, HeldDir: at.held, Known: []string{"sample-host"}}.Write(record)
		Expect(err).NotTo(HaveOccurred())
		return at
	}
	saved := func() records {
		GinkgoHelper()
		protocol, err := os.ReadFile(common("")[3])
		Expect(err).NotTo(HaveOccurred())
		return savedFor(reviewrecords.SHA256(protocol))
	}
	grade := func(at records, more ...string) commandRun {
		return runCommand(reviewGrade, append(append(common(tasksRoot())[:6], "--records", at.dir, "--held", at.held), more...)...)
	}
	const name = "block-1.blind.study_prompt.1.1"

	It("writes the grades beside each record, and leaves a graded record alone (R22)", func() {
		standInDocker(runInMount)
		at := saved()

		first := grade(at)
		Expect(first).To(Equal(commandRun{stdout: "graded " + name + " (grading 1)\n"}))
		data, err := os.ReadFile(filepath.Join(at.dir, name+".grades.1.json"))
		Expect(err).NotTo(HaveOccurred())
		grades, err := reviewrecords.DecodeGrades(data)
		Expect(err).NotTo(HaveOccurred())
		Expect(gapRate(grades, true)).To(BeZero())

		Expect(grade(at)).To(Equal(commandRun{}))
		Expect(grade(at, "--again").stdout).To(ContainSubstring("(grading 2)"))
	})

	It("fails, naming the record, and grades the others when one cannot be graded (R22)", func() {
		standInDocker(runInMount)
		at := saved()
		Expect(os.WriteFile(filepath.Join(at.dir, "a-broken-one.json"), []byte("{}"), 0o644)).To(Succeed())

		got := grade(at)

		Expect(got.code).To(Equal(reviewgrade.CommandFailed))
		Expect(got.stderr).To(ContainSubstring("a-broken-one"))
		Expect(got.stdout).To(ContainSubstring("graded " + name))
	})

	It("does not grade a record of another protocol (R22)", func() {
		got := grade(savedFor(sampleHash))

		Expect(got.code).To(Equal(reviewgrade.CommandFailed))
		Expect(got.stderr).To(ContainSubstring("another protocol"))
	})

	It("refuses a directory without records (R22)", func() {
		got := grade(records{GinkgoT().TempDir(), GinkgoT().TempDir()})

		Expect(got.code).To(Equal(reviewgrade.CommandInput))
		Expect(got.stderr).To(ContainSubstring("no raw record"))
	})
})
