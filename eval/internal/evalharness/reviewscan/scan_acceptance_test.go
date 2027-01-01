package reviewscan_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewscan"
)

// A stand-in for coach. It names the planted problem where its marker is, and something else in every version.
const standIn = `#!/bin/sh
[ "$*" = "codesignal --worktree --no-interactive --fail-on-incomplete-coverage --format json" ] || exit 64
[ -n "$ANTHROPIC_API_KEY" ] && exit 65
echo run >> "$HOME/runs"
signal() { printf '{"rule_id":"%s","path":"%s","subject":"s","evidence":"%s","location":{"end_byte":1,"start_row":%s}}' "$1" "$2" "$3" "$4"; }
printf '{"signals":['
if grep -q PLANTED app.go; then signal state.hidden_input_mutation app.go "writes through parameter" 3; printf ','; fi
signal complexity.cognitive_complexity other.go "always there" 0
printf ']}'
`

const protocol = `{"pins":{"coach":{"version":"v0.18.0","commit":"c","binary_sha256":{"amd64":null,"arm64":null}},"typescript":"7.0.2"},
"matching":{"coach_rule_to_category":{"state.hidden_input_mutation":"state","every other rule":"other"},"accepted_categories":{"parameter_mutation":["state"]}}}`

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
		args = []string{"--tasks", filepath.Join(dir, "tasks"), "--coach", write("coach", standIn), "--protocol", write("protocol.json", protocol)}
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
		Expect(tasks[0].Clean.Flags).To(Equal([]reviewscan.Flag{{Rule: "complexity.cognitive_complexity", Path: "other.go", Line: 1, Message: "s: always there"}}))
		Expect(tasks[0].ColdMS).To(BeNumerically(">=", 0))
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
			args[3] = write("broken", "#!/bin/sh\necho no compiler >&2; exit 3\n")
			return args
		}, "no compiler"),
		Entry("when the binary is not the pinned one", func(args []string) []string {
			args[5] = write("pinned.json", `{"pins":{"coach":{"version":"v0.18.0","binary_sha256":{"amd64":"a","arm64":"b"}}}}`)
			return args
		}, "pin"),
		Entry("without tasks", func(args []string) []string { args[1] = dir; return args }, "no tasks"),
		Entry("without coach", func(args []string) []string { return append(args[:2], args[4:]...) }, "--coach"),
	)
})
