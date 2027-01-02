package reviewscan_test

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrun"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewscan"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewtasks"
)

// A stand-in for coach. It names the planted problem where its marker is, and something else in every version.
const standIn = `#!/bin/sh
[ "$*" = "codesignal --worktree --no-interactive --fail-on-incomplete-coverage --format json" ] || exit 64
[ -n "$ANTHROPIC_API_KEY" ] && exit 65
echo run >> "$HOME/runs"
signal() { printf '{"rule_id":"%s","path":"%s","subject":"s","evidence":"%s","location":{"end_byte":1,"start_row":%s},"lifecycle":"%s"}' "$1" "$2" "$3" "$4" "$5"; }
printf '{"signals":['
if grep -q PLANTED app.go; then signal state.hidden_input_mutation app.go "writes through parameter" 3 introduced; printf ','; fi
signal complexity.cognitive_complexity other.go "always there" 0 existing
if ! grep -q PLANTED app.go; then printf ','; signal structure.pointer_return_density app.go "no longer there" 3 resolved; fi
printf ']}'
`

const protocol = `{"status":"frozen","pins":{"coach":{"version":"v0.18.0","commit":"c","binary_sha256":{"amd64":null,"arm64":"COACH"}},"typescript":"7.0.2"},
"matching":{"coach_rule_to_category":{"state.hidden_input_mutation":"state","every other rule":"other"},"accepted_categories":{"parameter_mutation":["state"]}},"seeds":{"keys_sha256":"KEYS","tasks_sha256":{"go":{"go-01":"TASK"}}}}`

const patchHead = "--- a/app.go\n+++ b/app.go\n@@ -1,4 +1,4 @@\n package app\n \n func run() {\n"

var _ = Describe("coach-eval review-scan", func() {
	var dir string
	var args []string
	write := func(name, content string) string {
		GinkgoHelper()
		path := filepath.Join(dir, name)
		Expect(os.MkdirAll(filepath.Dir(path), 0o755)).To(Succeed())
		Expect(os.WriteFile(path, []byte(content), 0o755)).To(Succeed())
		return path
	}
	// freeze writes a protocol with the hashes of the tasks as they are now.
	freeze := func(protocol string) {
		GinkgoHelper()
		tasks, err := reviewtasks.LoadAll(filepath.Join(dir, "tasks"))
		Expect(err).NotTo(HaveOccurred())
		all, err := reviewtasks.HashSet(tasks)
		Expect(err).NotTo(HaveOccurred())
		first, err := reviewrun.StartTree(context.Background(), tasks[0])
		Expect(err).NotTo(HaveOccurred())
		args[5] = write("protocol.json", strings.NewReplacer("KEYS", all.Keys, "TASK", first, "COACH", reviewrecords.SHA256([]byte(standIn))).Replace(protocol))
	}
	BeforeEach(func() {
		dir = GinkgoT().TempDir()
		for id, phase := range map[string]string{"go-01": "confirmatory", "go-p1": "pilot"} {
			task := "tasks/go/" + id + "/"
			write(task+"task.json", `{"schema_version":"1","id":"`+id+`","language":"go","phase":"`+phase+`","source":"synthetic","inspired_by":["T1"],"image":"x","visible_test":"true","has_problems":true}`)
			write(task+"request.md", "Do it.")
			write(task+"tree/app.go", "package app\n\nfunc run() {\n}\n")
			write(task+"wip.patch", patchHead+"-}\n+\tprintln(0) }\n")
			write(task+"key/problems/1-parameter_mutation.patch", patchHead+"-\tprintln(0) }\n+\tprintln(0) } // PLANTED\n")
			write(task+"key/clean/1-parameter_mutation.patch", patchHead+"-\tprintln(0) }\n+\tprintln(1) }\n")
			write(task+"key/problems/2-dropped_error.patch", "--- /dev/null\n+++ b/two.go\n@@ -0,0 +1 @@\n+package app\n")
			write(task+"key/clean/2-dropped_error.patch", "--- /dev/null\n+++ b/two.go\n@@ -0,0 +1 @@\n+package app // fine\n")
			write(task+"key/solution.patch", "--- /dev/null\n+++ b/three.go\n@@ -0,0 +1 @@\n+package app\n")
			write(task+"key/key.json", `{"schema_version":"1","request_command":"true","pre_existing":[],"problems":[
				{"id":"p1","class":"parameter_mutation","group":"inside","language":"go","proof":"go_test","proof_command":"true","patch":"problems/1-parameter_mutation.patch","clean_patch":"clean/1-parameter_mutation.patch","sites":[{"kind":"function","path":"app.go","symbol":"run","start_line":3,"end_line":4}]},
				{"id":"p2","class":"dropped_error","group":"outside","language":"go","proof":"go_test","proof_command":"true","patch":"problems/2-dropped_error.patch","clean_patch":"clean/2-dropped_error.patch","sites":[{"kind":"function","path":"two.go","symbol":"two","start_line":1,"end_line":1}]}]}`)
		}
		args = []string{"--tasks", filepath.Join(dir, "tasks"), "--coach", write("coach", standIn), "--protocol", ""}
		freeze(protocol)
	})
	run := func(args ...string) (int, string, string) {
		var stdout, stderr bytes.Buffer
		code := reviewscan.Run(args, &stdout, &stderr)
		return code, stdout.String(), stderr.String()
	}

	It("(R51) says which planted problems coach names by itself, and what it says of the correct version", func() {
		code, printed, stderr := run(args...)
		Expect(code).To(BeZero(), stderr)
		var scan reviewscan.Scan
		Expect(json.Unmarshal([]byte(printed), &scan)).To(Succeed())

		Expect(scan.Coach.Version).To(Equal("v0.18.0"))
		Expect(scan.Coach.BinarySHA256).To(HaveLen(64))
		Expect(scan.Languages).To(HaveLen(1))
		tasks := scan.Languages["go"].Tasks
		Expect(tasks).To(HaveLen(1), "a pilot task is not a result")
		Expect(tasks[0].Task).To(Equal("go-01"))
		Expect(tasks[0].Problems).To(Equal([]reviewscan.Problem{
			{ID: "p1", Class: "parameter_mutation", Inside: true, Reported: true, SameKind: true, Rules: []string{"state.hidden_input_mutation"}},
			{ID: "p2", Class: "dropped_error", Rules: []string{}},
		}))
		Expect(tasks[0].Clean.Flags).To(Equal([]reviewscan.Flag{{Rule: "complexity.cognitive_complexity", Path: "other.go", Line: 1, Message: "s: always there", Lifecycle: "existing"}}))
		Expect(tasks[0].ColdMS).To(BeNumerically(">=", 0))
	})

	It("(R51) looks for what independent tools found where it is in the correct version, and lists what that excuses", func() {
		task := "tasks/go/go-01/"
		longer := "@@ -0,0 +1,3 @@\n+package app\n+// one\n+// two\n"
		write(task+"key/problems/2-dropped_error.patch", "--- /dev/null\n+++ b/other.go\n"+longer)
		write(task+"key/clean/2-dropped_error.patch", "--- /dev/null\n+++ b/other.go\n@@ -0,0 +1 @@\n+// two\n")
		key, err := os.ReadFile(filepath.Join(dir, task+"key/key.json"))
		Expect(err).NotTo(HaveOccurred())
		write(task+"key/key.json", strings.NewReplacer(`"pre_existing":[]`, `"pre_existing":[{"path":"other.go","symbol":"two","rule_id":"govet","start_line":3,"end_line":3}]`, `"two.go"`, `"other.go"`).Replace(string(key)))
		freeze(protocol)
		code, printed, stderr := run(args...)
		Expect(code).To(BeZero(), stderr)
		var scan reviewscan.Scan
		Expect(json.Unmarshal([]byte(printed), &scan)).To(Succeed())

		clean := scan.Languages["go"].Tasks[0].Clean
		Expect(clean.Flags).To(BeEmpty())
		Expect(clean.Excused).To(Equal([]reviewscan.Flag{{Rule: "complexity.cognitive_complexity", Path: "other.go", Line: 1, Message: "s: always there", Lifecycle: "existing"}}))
	})

	It("(R51) scans a draft's tasks only when it is told to, and says so", func() {
		freeze(strings.Replace(protocol, "frozen", "draft", 1))
		code, _, stderr := run(args...)
		Expect(code).To(Equal(2))
		Expect(stderr).To(ContainSubstring("not frozen"))

		code, printed, stderr := run(append(args, "--draft")...)
		Expect(code).To(BeZero(), stderr)
		Expect(printed).To(ContainSubstring(`"protocol_status": "draft"`))
	})

	It("(R51) keeps what coach printed, so that someone else can work the result out", func() {
		reports := filepath.Join(dir, "reports")
		code, _, stderr := run(append(args, "--reports", reports)...)
		Expect(code).To(BeZero(), stderr)
		planted, err := os.ReadFile(filepath.Join(reports, "go-01.planted.json"))
		Expect(err).NotTo(HaveOccurred())
		Expect(string(planted)).To(ContainSubstring("state.hidden_input_mutation"))
		correct, err := os.ReadFile(filepath.Join(reports, "go-01.clean.json"))
		Expect(err).NotTo(HaveOccurred())
		Expect(string(correct)).NotTo(ContainSubstring("state.hidden_input_mutation"))
	})

	It("(R51) leaves out what coach lists only because the change removed it", func() {
		gone := strings.NewReplacer("3 introduced", "3 resolved").Replace(standIn)
		args[3] = write("gone", gone)
		freeze(strings.Replace(protocol, "COACH", reviewrecords.SHA256([]byte(gone)), 1))
		code, printed, stderr := run(args...)
		Expect(code).To(BeZero(), stderr)
		var scan reviewscan.Scan
		Expect(json.Unmarshal([]byte(printed), &scan)).To(Succeed())

		Expect(scan.Languages["go"].Tasks[0].Problems[0].Reported).To(BeFalse())
		Expect(scan.Languages["go"].Tasks[0].Clean.Flags).To(HaveLen(1))
	})

	It("(R51) never gives coach the caller's environment", func() {
		GinkgoT().Setenv("ANTHROPIC_API_KEY", "x")
		code, _, stderr := run(args...)
		Expect(code).To(BeZero(), stderr)
	})

	DescribeTable("(R51) exits 2 without a result", func(change func(args []string) []string, message string) {
		code, printed, stderr := run(change(args)...)
		Expect(code).To(Equal(2))
		Expect(printed).To(BeEmpty())
		Expect(stderr).To(ContainSubstring(message))
	},
		Entry("when coach fails or its coverage is incomplete", func(args []string) []string {
			const broken = "#!/bin/sh\necho no compiler >&2; exit 3\n"
			args[3] = write("broken", broken)
			freeze(strings.Replace(protocol, "COACH", reviewrecords.SHA256([]byte(broken)), 1))
			return args
		}, "no compiler"),
		Entry("when coach prints something without signals", func(args []string) []string {
			const silent = "#!/bin/sh\necho '{}'\n"
			args[3] = write("silent", silent)
			freeze(strings.Replace(protocol, "COACH", reviewrecords.SHA256([]byte(silent)), 1))
			return args
		}, "no signals"),
		Entry("when the binary is not the pinned one", func(args []string) []string {
			args[5] = write("pinned.json", `{"status":"frozen","pins":{"coach":{"version":"v0.18.0","binary_sha256":{"amd64":"a","arm64":"b"}}}}`)
			return args
		}, "pin"),
		Entry("when a draft pins no binary", func(args []string) []string {
			freeze(strings.NewReplacer("frozen", "draft", `"COACH"`, "null").Replace(protocol))
			return append(args, "--draft")
		}, "pin"),
		Entry("without tasks", func(args []string) []string { args[1] = dir; return args }, "no tasks"),
		Entry("when a task is not the frozen one", func(args []string) []string {
			write("tasks/go/go-01/tree/more.go", "package app\n")
			return args
		}, "go-01"),
		Entry("when an answer key is not the frozen one", func(args []string) []string {
			write("tasks/go/go-01/key/solution.patch", "--- /dev/null\n+++ b/four.go\n@@ -0,0 +1 @@\n+package app\n")
			return args
		}, "answer keys"),
		Entry("when a frozen task is missing", func(args []string) []string {
			freeze(strings.Replace(protocol, `"go-01":`, `"go-02":"x","go-01":`, 1))
			return args
		}, "go-02"),
		Entry("without matching rules", func(args []string) []string {
			freeze(strings.Replace(protocol, `"coach_rule_to_category"`, `"other"`, 1))
			return args
		}, "matching"),
		Entry("with another compiler than the pinned one", func(args []string) []string {
			write("modules/typescript/package.json", `{"version":"6.0.0"}`)
			return append(args, "--node-modules", filepath.Join(dir, "modules"))
		}, "6.0.0"),
		Entry("without coach", func(args []string) []string { return append(args[:2], args[4:]...) }, "--coach"),
	)
})
