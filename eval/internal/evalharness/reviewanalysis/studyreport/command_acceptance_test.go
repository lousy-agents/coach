package studyreport_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewanalysis"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewanalysis/studyreport"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
)

const protocol = `{
  "schema_version": "1", "status": "frozen", "protocol_id": "coach-vs-blind-review",
  "experiments": {
    "A1": {"language": "go", "treatment": "coach_hook", "comparator": "blind"},
    "B1": {"language": "go", "treatment": "coach_tool", "comparator": "blind"},
    "A2": {"language": "typescript", "treatment": "coach_hook", "comparator": "blind"}
  },
  "arms": ["none", "blind", "coach_hook", "coach_hook_then_blind", "coach_tool", "coach_tool_then_blind"],
  "sample": {"tasks_per_language": 4}
}`

var _ = Describe("coach-eval review-analysis", func() {
	var dir string
	var args []string

	BeforeEach(func() {
		dir = GinkgoT().TempDir()
		write := func(name, content string) string {
			path := filepath.Join(dir, name)
			Expect(os.WriteFile(path, []byte(content), 0o600)).To(Succeed())
			return path
		}
		records := filepath.Join(dir, "records")
		Expect(os.CopyFS(records, os.DirFS("testdata/records"))).To(Succeed())
		// The fixture records name a protocol hash of their own, so the records are rewritten to name this one's.
		restamp(records, reviewrecords.SHA256([]byte(protocol)))
		args = []string{
			"--records", records, "--protocol", write("protocol.json", protocol),
			"--posted", write("posted.json", `{"url":"https://example.test/1","created_at":"2027-01-01T09:00:00Z","updated_at":"2027-01-01T09:00:00Z","sha256":"`+reviewrecords.SHA256([]byte(protocol))+`"}`),
		}
	})

	run := func(args ...string) (studyreport.Analysis, string) {
		GinkgoHelper()
		var stdout, stderr bytes.Buffer
		Expect(studyreport.Run(args, &stdout, &stderr)).To(Equal(0), stderr.String())
		var analysis studyreport.Analysis
		Expect(json.Unmarshal(stdout.Bytes(), &analysis)).To(Succeed())
		return analysis, stdout.String()
	}

	It("(R31) prints every number from the records, byte for byte the same twice", func() {
		analysis, first := run(args...)
		_, second := run(args...)

		Expect(second).To(Equal(first))
		Expect(analysis.Records.Count).To(Equal(18))
		Expect(analysis.Records.SHA256).To(HaveLen(64))
		golang := analysis.Languages["go"]
		Expect(golang.PlannedTasks).To(Equal(4))
		Expect(golang.FinishedTasks).To(Equal(3))
		Expect(golang.Experiments["A1"].Speed.Treatment).To(Equal(60_000.0))
		Expect(golang.Experiments["A1"].Speed.Comparator).To(Equal(300_000.0))
		Expect(golang.Experiments).To(HaveKey("B1"))
		Expect(golang.Tasks).To(HaveLen(3))
	})

	It("(R32) gives every arm over all tasks and per task source", func() {
		analysis, _ := run(args...)
		arms := analysis.Languages["go"].Arms

		Expect(arms["all"]).To(HaveLen(6))
		Expect(arms["synthetic"][0].Tasks).To(Equal(2))
		Expect(arms["real_commit"][0].Tasks).To(Equal(1))
	})

	It("(R32) compares each arm that ends with a blind review with the blind review alone", func() {
		analysis, _ := run(args...)
		added := analysis.Languages["go"].AddedToBlind

		Expect(added).To(HaveKey("coach_hook_then_blind"))
		Expect(added["coach_hook_then_blind"].Pair.Comparator).To(Equal("blind"))
		Expect(added["coach_hook_then_blind"].Hypothesis).To(BeEmpty())
	})

	It("(R32) leaves a language without finished tasks out of the labels", func() {
		analysis, _ := run(args...)
		Expect(analysis.Languages["typescript"].FinishedTasks).To(BeZero())
		Expect(analysis.Languages["typescript"].Experiments).To(BeEmpty())
	})

	It("(R32) says when the matcher's error was not measured, and names the check when it was", func() {
		analysis, _ := run(args...)
		Expect(analysis.MatcherErrors).To(BeNil())

		path := filepath.Join(dir, "errors.json")
		Expect(os.WriteFile(path, []byte(`{"coach_hook":{"wrong_match":0.1,"missed_match":0}}`), 0o600)).To(Succeed())
		analysis, _ = run(append(args, "--matcher-errors", path)...)
		Expect(analysis.MatcherErrors).To(HaveKeyWithValue("coach_hook", reviewanalysis.MatcherError{WrongMatch: 0.1}))
	})

	DescribeTable("(R33) exits 2 and prints nothing when the input does not hold", func(change func(args []string) []string, message string) {
		var stdout, stderr bytes.Buffer
		Expect(studyreport.Run(change(args), &stdout, &stderr)).To(Equal(2))
		Expect(stdout.String()).To(BeEmpty())
		Expect(stderr.String()).To(ContainSubstring(message))
	},
		Entry("no records directory", func(args []string) []string { return args[2:] }, "--records"),
		Entry("no protocol", func(args []string) []string { return args[:2] }, "--protocol"),
		Entry("a protocol that is not frozen", func(args []string) []string {
			draft := filepath.Join(filepath.Dir(args[3]), "draft.json")
			Expect(os.WriteFile(draft, []byte(strings.Replace(protocol, "frozen", "draft", 1)), 0o600)).To(Succeed())
			args[3] = draft
			return args
		}, "not frozen"),
		Entry("no posted comment", func(args []string) []string { return args[:4] }, "no comment"),
	)
})

func restamp(dir, protocolHash string) {
	GinkgoHelper()
	entries, err := os.ReadDir(dir)
	Expect(err).NotTo(HaveOccurred())
	hashes := map[string]string{}
	for _, graded := range []bool{false, true} {
		for _, entry := range entries {
			if strings.Contains(entry.Name(), ".grades.") != graded {
				continue
			}
			path := filepath.Join(dir, entry.Name())
			data, err := os.ReadFile(path)
			Expect(err).NotTo(HaveOccurred())
			if graded {
				grades, err := reviewrecords.DecodeGrades(data)
				Expect(err).NotTo(HaveOccurred())
				data = bytes.ReplaceAll(data, []byte(grades.RecordSHA256), []byte(hashes[grades.Record]))
			} else {
				data = bytes.ReplaceAll(data, []byte(strings.Repeat("c", 64)), []byte(protocolHash))
				hashes[strings.TrimSuffix(entry.Name(), ".json")] = reviewrecords.SHA256(data)
			}
			Expect(os.WriteFile(path, data, 0o600)).To(Succeed())
		}
	}
}
