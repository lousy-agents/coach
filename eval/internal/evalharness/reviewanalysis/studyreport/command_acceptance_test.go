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

const (
	hashA = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"

	protocol = `{
  "schema_version": "1", "status": "frozen", "protocol_id": "coach-vs-blind-review", "alpha_two_sided": 0.05,
  "experiments": {
    "A1": {"language": "go", "treatment": "coach_hook", "comparator": "blind"},
    "B1": {"language": "go", "treatment": "coach_tool", "comparator": "blind"},
    "A2": {"language": "typescript", "treatment": "coach_hook", "comparator": "blind"}
  },
  "arms": ["none", "blind", "coach_hook", "coach_hook_then_blind", "coach_tool", "coach_tool_then_blind"],
  "claims": {
    "speed": {"must_agree": ["task_source", "missing_measurements"]},
    "tokens": {"must_agree": ["added_total_tokens", "task_source", "missing_measurements"]},
    "gap_rate": {"weights": {"inside": 0.5, "outside": 0.5}, "bug_kinds": {"go": {"wrong_boundary_condition_or_argument": 31, "missing_validation_or_permission": 14, "shared_state_or_missing_await": 8, "dropped_error": 4, "unreleased_resource": 2, "check_then_act": 1}, "typescript": {"wrong_boundary_condition_or_argument": 59, "missing_validation_or_permission": 52, "shared_state_or_missing_await": 21, "dropped_error": 5}}, "must_agree": ["place_and_category", "matcher_error", "bug_weighted_gap_rate", "problems_left", "task_source", "missing_measurements"]}
  },
  "labels": {"fewest_tasks": 5, "most_left_out": 0.1},
  "sample": {"tasks_per_language": 4},
  "seeds": {"order": 7, "tasks_sha256": {
    "go": {"go-01": "` + hashA + `", "go-02": "` + hashA + `", "go-03": "` + hashA + `", "go-04": "` + hashA + `"},
    "typescript": {"ts-01": "` + hashA + `", "ts-02": "` + hashA + `", "ts-03": "` + hashA + `"}
  }},
  "pins": {
    "coach": {"version": "v0.18.0", "commit": "9999999999999999999999999999999999999999", "binary_sha256": {"amd64": "` + hashA + `", "arm64": "` + hashA + `"}},
    "hook_script_sha256": "` + hashA + `", "typescript": "7.0.2", "cli_version": "1", "model": "m", "effort": "high", "generator_version": "1",
    "images": {"go": "` + hashA + `", "typescript": "` + hashA + `"}, "prompts_sha256": {"act": "` + hashA + `"},
    "detectors": {"linter": "1"}
  }
}`
)

func tried(rawHash string) string {
	return `{"schema_version":"1","phase":"confirmatory","records_sha256":"` + rawHash + `","blocks":[
		{"block_id":"go-01","status":"finished","attempts":[{"outcome":"finished","step":""}]},
		{"block_id":"go-02","status":"finished","attempts":[{"outcome":"finished","step":""}]},
		{"block_id":"go-03","status":"finished","attempts":[{"outcome":"finished","step":""}]}]}`
}

var _ = Describe("coach-eval review-analysis", func() {
	var dir string
	var args []string

	// prepare writes what a run with the given protocol left, and the arguments for it.
	prepare := func(protocol string) {
		GinkgoHelper()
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
			"--raw-posted", write("raw.json", `{"url":"https://example.test/2","created_at":"2027-01-01T20:00:00Z","updated_at":"2027-01-01T20:00:00Z","sha256":"`+rawHash(records)+`","tries_sha256":"`+reviewrecords.SHA256([]byte(tried(rawHash(records))))+`"}`),
			"--tries", write("confirmatory-blocks.json", tried(rawHash(records))),
		}
	}

	BeforeEach(func() { prepare(protocol) })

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
		Expect(analysis.Unfinished).To(Equal([]string{"go-04", "ts-01", "ts-02", "ts-03"}))
		Expect(golang.FinishedTasks).To(Equal(3))
		Expect(golang.Experiments["A1"].Speed.Treatment).To(Equal(60_000.0))
		Expect(golang.Experiments["A1"].Speed.Comparator).To(Equal(300_000.0))
		Expect(golang.Experiments).To(HaveKey("B1"))
		Expect(golang.Tasks).To(HaveLen(3))
	})

	It("(R31) needs the runner's list of tries", func() {
		var stdout, stderr bytes.Buffer
		Expect(studyreport.Run(args[:len(args)-2], &stdout, &stderr)).To(Equal(2))
		Expect(stderr.String()).To(ContainSubstring("--tries"))
		Expect(stdout.String()).To(BeEmpty())
	})

	It("(R53) takes over how the pilot used its budget, from the runner's status", func() {
		path := filepath.Join(dir, "status.json")
		Expect(os.WriteFile(path, []byte(`{"state":"done","pilot_budget":{"processes":10,"at_stated":4,"near_stop":1,"larger":true}}`), 0o600)).To(Succeed())
		analysis, _ := run(append(args, "--status", path)...)
		Expect(analysis.PilotBudget).To(Equal(&studyreport.PilotBudget{Processes: 10, AtStated: 4, NearStop: 1, Larger: true}))
	})

	It("(R31) lists what was left out and what was kept back", func() {
		blind := filepath.Join(args[1], "go-02.blind.study_prompt.1.1")
		Expect(os.Remove(blind + ".grades.1.json")).To(Succeed())
		Expect(os.WriteFile(blind+".grades.1.held.json", []byte(`{}`), 0o600)).To(Succeed())
		analysis, _ := run(args...)

		Expect(analysis.Records.HeldBack).To(Equal([]string{"go-02.blind.study_prompt.1.1.grades.1"}))
		Expect(analysis.LeftOut).To(HaveLen(1))
		Expect(analysis.LeftOut[0].Reason).To(Equal("grades_held_back"))
	})

	Describe("the labels of what it takes to find a problem", func() {
		labels := func(p2 string) string {
			of := `{"p1":"one_function","p2":"` + p2 + `"}`
			path := filepath.Join(dir, "needs.json")
			Expect(os.WriteFile(path, []byte(`{"go":{"labeled_by":"a","labeled_on":"2027-01-01","knew_coach_result":false,"tasks":{"go-01":`+of+`,"go-02":`+of+`,"go-03":`+of+`}}}`), 0o600)).To(Succeed())
			return path
		}

		It("(R56) groups the problems of an experiment by them", func() {
			analysis, _ := run(append(args, "--needs", labels("time_or_design"))...)
			experiment := analysis.Languages["go"].Experiments["A1"]

			Expect(experiment.FoundByNeed).To(HaveLen(2))
			total := reviewanalysis.Overlap{}
			for _, each := range experiment.FoundByNeed {
				total = reviewanalysis.Overlap{
					Both: total.Both + each.Both, OnlyTreatment: total.OnlyTreatment + each.OnlyTreatment,
					OnlyComparator: total.OnlyComparator + each.OnlyComparator, Neither: total.Neither + each.Neither,
				}
			}
			Expect(total).To(Equal(experiment.Found))
			Expect(total).NotTo(Equal(reviewanalysis.Overlap{}))
		})

		It("(R56) are the ones that the protocol names by their hash", func() {
			path := labels("time_or_design")
			data, err := os.ReadFile(path)
			Expect(err).NotTo(HaveOccurred())
			pinned := func(hash string) string {
				return strings.Replace(protocol, `"pins": {`, `"pins": {"finding_needs_sha256": "`+hash+`",`, 1)
			}
			prepare(pinned(reviewrecords.SHA256(data)))
			run(append(args, "--needs", path)...)

			prepare(pinned(hashA))
			var stdout, stderr bytes.Buffer
			Expect(studyreport.Run(append(args, "--needs", path), &stdout, &stderr)).To(Equal(2))
			Expect(stderr.String()).To(ContainSubstring("finding_needs_sha256"))
			Expect(stdout.String()).To(BeEmpty())
		})

		It("(R56) are pinned in the study's own draft", func() {
			folder := filepath.Join("..", "..", "..", "..", "..", "docs", "evaluation", "review-study")
			data, err := os.ReadFile(filepath.Join(folder, "finding-needs.json"))
			Expect(err).NotTo(HaveOccurred())
			draft, err := os.ReadFile(filepath.Join(folder, "protocol.draft.json"))
			Expect(err).NotTo(HaveOccurred())
			Expect(string(draft)).To(ContainSubstring(`"finding_needs_sha256": "` + reviewrecords.SHA256(data) + `"`))
		})

		DescribeTable("(R56) refuses a problem without a known label", func(p2, says string) {
			var stdout, stderr bytes.Buffer
			Expect(studyreport.Run(append(args, "--needs", labels(p2)), &stdout, &stderr)).To(Equal(2))
			Expect(stderr.String()).To(And(ContainSubstring("go-01 p2"), ContainSubstring(says)))
			Expect(stdout.String()).To(BeEmpty())
		},
			Entry("an empty one", "", "no label"),
			Entry("one that the task format does not have", "luck", "luck"),
		)
	})

	It("(R31) prints numbers short enough to be the same on every processor", func() {
		_, printed := run(args...)
		Expect(printed).NotTo(MatchRegexp(`\.0*[1-9]\d{10}`))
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
		Expect(added["coach_hook_then_blind"].Speed.Label).To(BeEmpty())
		Expect(added["coach_hook_then_blind"].GapRate.Label).To(BeEmpty())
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
		Expect(os.WriteFile(path, []byte(`{"labelled":50,"disagreed":4,"arms":{"coach_hook":{"wrong_match":0.1,"missed_match":0},"coach_tool":{"wrong_match":0,"missed_match":0},"blind":{"wrong_match":0,"missed_match":0.25}}}`), 0o600)).To(Succeed())
		analysis, _ = run(append(args, "--matcher-errors", path)...)
		Expect(analysis.Labels).To(HaveValue(Equal(studyreport.Labels{Labelled: 50, Disagreed: 4})))
		Expect(analysis.MatcherErrors).To(HaveKeyWithValue("coach_hook", reviewanalysis.MatcherError{WrongMatch: 0.1}))
		// The hook named 1 of 2 in each task, and a tenth of that is wrong.
		Expect(analysis.Languages["go"].Experiments["A1"].CorrectedGapRate.Treatment).To(BeNumerically("~", 0.55, 1e-9))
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
		Entry("a rule of the analysis that the protocol states otherwise", replaced(`"alpha_two_sided": 0.05`, `"alpha_two_sided": 0.5`), "alpha_two_sided"),
		Entry("other weights", replaced(`"inside": 0.5`, `"inside": 0.9`), "weights"),
		Entry("another list of real bugs", replaced(`"dropped_error": 5`, `"dropped_error": 50`), "bug_kinds"),
		Entry("another limit for missing tasks", replaced(`"most_left_out": 0.1`, `"most_left_out": 0.5`), "most_left_out"),
		Entry("another least number of tasks", replaced(`"fewest_tasks": 5`, `"fewest_tasks": 2`), "fewest_tasks"),
		Entry("other checks", replaced(`"added_total_tokens", `, ``), "must_agree"),
		Entry("a pin that is not set", replaced(`"model": "m"`, `"model": null`), "pins"),
		Entry("no pinned image for a language", replaced(`"images": {"go": "`+hashA+`", `, `"images": {`), "pins"),
		Entry("an experiment with an arm that is not run", replaced(`"coach_tool", "coach_tool_then_blind"`, `"none"`), "coach_tool"),
		Entry("fewer tasks than the sample", replaced(`"tasks_per_language": 4`, `"tasks_per_language": 5`), "tasks_per_language"),
		Entry("matcher errors with an unknown field", matcherErrors(`{"labelled":50,"disagreed":4,"arms":{"blind":{"wrongmatch":0.1}}}`), "unknown field"),
		Entry("a matcher error for an unknown arm", matcherErrors(`{"labelled":50,"disagreed":4,"arms":{"coach-hook":{"wrong_match":0.1}}}`), "coach-hook"),
		Entry("a matcher error in percent", matcherErrors(`{"labelled":50,"disagreed":4,"arms":{"blind":{"wrong_match":10,"missed_match":0}}}`), "between 0 and 1"),
		Entry("a matcher error that was not measured", matcherErrors(`{"labelled":50,"disagreed":4,"arms":{"blind":{"wrong_match":null,"missed_match":0}}}`), "wrong_match"),
		Entry("a matcher error without one of its two numbers", matcherErrors(`{"labelled":50,"disagreed":4,"arms":{"blind":{"wrong_match":0}}}`), "missed_match"),
		Entry("matcher errors that do not say how many findings were labelled", matcherErrors(`{"arms":{}}`), "labelled"),
		Entry("no pinned detectors", replaced(`"detectors": {"linter": "1"}`, `"detectors": {}`), "pins"),
		Entry("no pinned binary for one processor", replaced(`"binary_sha256": {"amd64": "`+hashA+`", `, `"binary_sha256": {`), "pins"),
		Entry("no order of the tasks", replaced(`"order": 7`, `"order": null`), "order"),
		Entry("a language without tasks", replaced(`"go-01": "`+hashA+`", "go-02": "`+hashA+`", "go-03": "`+hashA+`", "go-04": "`+hashA+`"`, ``), "go"),
		Entry("an experiment that is turned round", replaced(`"treatment": "coach_hook", "comparator": "blind"`, `"treatment": "blind", "comparator": "coach_hook"`), "A1"),
		Entry("no posted comment", func(args []string) []string { return append(args[:4:4], args[8:]...) }, "no comment"),
		Entry("no posted hash of the raw records", func(args []string) []string { return append(args[:6:6], args[8:]...) }, "raw records"),
	)
})

// replaced gives a protocol that differs in one place. It is checked before the records are read.
func replaced(old, with string) func([]string) []string {
	return func(args []string) []string {
		GinkgoHelper()
		Expect(protocol).To(ContainSubstring(old))
		path := filepath.Join(filepath.Dir(args[3]), "changed.json")
		Expect(os.WriteFile(path, []byte(strings.Replace(protocol, old, with, 1)), 0o600)).To(Succeed())
		args[3] = path
		return args
	}
}

func matcherErrors(content string) func([]string) []string {
	return func(args []string) []string {
		GinkgoHelper()
		path := filepath.Join(filepath.Dir(args[3]), "errors.json")
		Expect(os.WriteFile(path, []byte(content), 0o600)).To(Succeed())
		return append(args, "--matcher-errors", path)
	}
}

func rawHash(records string) string {
	GinkgoHelper()
	var stdout, stderr bytes.Buffer
	Expect(studyreport.RunRawHash([]string{"--records", records}, &stdout, &stderr)).To(Equal(0), stderr.String())
	return strings.TrimSpace(stdout.String())
}

var _ = Describe("coach-eval review-raw-hash", func() {
	It("(R33) prints the hash of ungraded records, and the same one after they are graded", func() {
		records := GinkgoT().TempDir()
		Expect(os.CopyFS(records, os.DirFS("testdata/records"))).To(Succeed())
		graded := rawHash(records)
		grades, err := filepath.Glob(filepath.Join(records, "*.grades.*"))
		Expect(err).NotTo(HaveOccurred())
		for _, path := range grades {
			Expect(os.Remove(path)).To(Succeed())
		}

		Expect(graded).To(MatchRegexp(`^[0-9a-f]{64}$`))
		Expect(rawHash(records)).To(Equal(graded))
	})

	It("(R33) exits 2 without a directory", func() {
		var stdout, stderr bytes.Buffer
		Expect(studyreport.RunRawHash(nil, &stdout, &stderr)).To(Equal(2))
		Expect(stdout.String()).To(BeEmpty())
	})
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
