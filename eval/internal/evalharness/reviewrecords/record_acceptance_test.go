package reviewrecords_test

import (
	"encoding/json"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
)

var _ = Describe("a raw record of the review study", func() {
	DescribeTable("of each author session and arm validates and reads back unchanged (R16)", func(step string) {
		record := recordFor(step)

		data, err := reviewrecords.Encode(record)
		Expect(err).NotTo(HaveOccurred())
		decoded, err := reviewrecords.Decode(data)

		Expect(err).NotTo(HaveOccurred())
		Expect(decoded).To(Equal(record))
	},
		Entry("author", "author"), Entry("author_with_hook", "author_with_hook"), Entry("none", "none"), Entry("blind", "blind"),
		Entry("coach_hook", "coach_hook"), Entry("coach_hook_then_blind", "coach_hook_then_blind"),
		Entry("coach_tool", "coach_tool"), Entry("coach_tool_then_blind", "coach_tool_then_blind"),
	)

	DescribeTable("that breaks the format is refused, naming the place (R16)", func(step string, edit func(document), place string) {
		_, err := reviewrecords.Decode(edited(step, edit))

		Expect(err).To(MatchError(ContainSubstring(place)))
	},
		Entry("an unknown key", "author", func(d document) { d["account"] = "x" }, "account"),
		Entry("an arm the study does not have", "none", func(d document) { d["step"] = "generic_review" }, "step"),
		Entry("no repeat number", "none", func(d document) { delete(d, "repeat") }, "repeat"),
		Entry("a repeat number below one", "none", func(d document) { d["repeat"] = 0 }, "repeat"),
		Entry("cached reads left out of a token count", "author", func(d document) {
			delete(at(d, "processes", 0, "usage", 0, "session_total"), "cache_read")
		}, "cache_read"),
		Entry("a null measurement", "author", func(d document) {
			at(d, "processes", 0, "usage", 0, "session_total")["output"] = nil
		}, "output"),
		Entry("a negative measurement", "author", func(d document) { at(d, "processes", 0)["turns"] = -1 }, "turns"),
		Entry("no usage at all, which would add up to zero", "author", func(d document) {
			at(d, "processes", 0)["usage"] = []any{}
		}, "usage"),
		Entry("a finished arm that ran nothing", "blind", func(d document) { d["processes"] = []any{} }, "processes"),
		Entry("a baseline arm that ran something", "none", func(d document) {
			var other document
			Expect(json.Unmarshal(edited("author", func(document) {}), &other)).To(Succeed())
			d["processes"] = other["processes"]
		}, "processes"),
		Entry("a blind reviewer that continues a session", "blind", func(d document) {
			at(d, "processes", 0)["prompt_cache_gap_ms"] = 61000
		}, "processes[0].prompt_cache_gap_ms"),
		Entry("an act turn that continues nothing", "blind", func(d document) {
			at(d, "processes", 1)["prompt_cache_gap_ms"] = nil
		}, "processes[1].prompt_cache_gap_ms"),
		Entry("a fresh process with earlier tokens", "blind", func(d document) {
			at(d, "processes", 0, "usage", 0, "before_process")["uncached_input"] = 1
		}, "processes[0].usage[0].before_process"),
		Entry("a session total below what it was before the process", "blind", func(d document) {
			at(d, "processes", 1, "usage", 0, "before_process")["cache_read"] = 5601
		}, "processes[1].usage[0]"),
		Entry("more one-hour cache writes than cache writes", "author", func(d document) {
			at(d, "processes", 0, "usage", 0, "session_total")["cache_write_1h"] = 341
		}, "cache_write_1h"),
		Entry("a process that ends before it starts", "author", func(d document) {
			at(d, "processes", 0)["ended_at"] = "2027-02-01T08:59:59Z"
		}, "processes[0].ended_at"),
		Entry("a record that ends before it starts", "none", func(d document) {
			d["ended_at"] = "2027-02-01T08:59:59Z"
		}, "ended_at"),
		Entry("a task from an origin the study does not have", "none", func(d document) { at(d, "task")["origin"] = "generated" }, "origin"),
		Entry("a review without its act turn, though something was found", "blind", func(d document) {
			d["processes"] = d["processes"].([]any)[:1]
			d["findings"] = []any{document{"at": "2027-02-01T09:00:00Z", "text": "x"}}
		}, "processes"),
		Entry("processes in the wrong order", "blind", func(d document) {
			processes := d["processes"].([]any)
			d["processes"] = []any{processes[1], processes[0]}
		}, "processes"),
		Entry("one process too many", "blind", func(d document) {
			d["processes"] = append(d["processes"].([]any), at(d, "processes", 1))
		}, "processes"),
		Entry("a killed review in a completed step", "blind", func(d document) {
			at(d, "processes", 0, "exit")["reason"] = "killed"
		}, "processes[0].exit"),
		Entry("one model counted twice", "author", func(d document) {
			usage := at(d, "processes", 0, "usage", 0)
			at(d, "processes", 0)["usage"] = []any{usage, usage}
		}, "processes[0].usage"),
		Entry("a finished step without its end tree", "none", func(d document) { d["trees"] = []any{} }, "trees"),
		Entry("a finished review without the tree it saw", "blind", func(d document) { d["trees"] = d["trees"].([]any)[:1] }, "trees"),
		Entry("a hook run without the tree it saw", "author_with_hook", func(d document) {
			d["trees"] = d["trees"].([]any)[:1]
			at(d, "processes", 0)["coach_runs"] = []any{document{
				"trigger": "hook", "started_at": "2027-02-01T09:00:00Z", "duration_ms": 1, "exit_code": 2, "output": "x",
			}}
		}, "trees"),
		Entry("two trees of one moment", "none", func(d document) {
			d["trees"] = append(d["trees"].([]any), at(d, "trees", 0))
		}, "trees"),
		Entry("a blind review that does not say which reviewer", "blind", func(d document) { d["reviewer"] = nil }, "reviewer"),
		Entry("a reviewer in a step without a blind review", "coach_tool", func(d document) { d["reviewer"] = "study_prompt" }, "reviewer"),
		Entry("no number of hook runs to expect", "author", func(d document) {
			at(d, "processes", 0)["expected_hook_runs"] = nil
		}, "expected_hook_runs"),
		Entry("a time in the owner's time zone", "none", func(d document) { d["started_at"] = "2027-02-01T04:00:00-05:00" }, "started_at"),
		Entry("a call time nobody set", "author", func(d document) {
			at(d, "processes", 0, "calls", 0)["at"] = "0001-01-01T00:00:00Z"
		}, "calls/0/at"),
		Entry("a time nobody set", "none", func(d document) { d["started_at"] = "0001-01-01T00:00:00Z" }, "started_at"),
	)

	DescribeTable("of an arm that stopped before its first process is kept (R16)", func(reason string) {
		record := recordFor("blind")
		record.Trees = []reviewrecords.Tree{}
		record.Processes = []reviewrecords.Process{}
		record.Exit.Reason = reason

		_, err := reviewrecords.Encode(record)

		Expect(err).NotTo(HaveOccurred())
	}, Entry("by a harness error", "harness_error"), Entry("by a usage limit", "usage_limit"))

	It("keeps a malformed line of the findings list as the reviewer wrote it, so bad output cannot lose a trial (R16)", func() {
		record := recordFor("blind")
		record.Findings = reviewrecords.Known([]reviewrecords.Finding{{At: startedAt, Text: `{"file": "a.go", "line": "abo`}})

		data, err := reviewrecords.Encode(record)
		Expect(err).NotTo(HaveOccurred())
		decoded, err := reviewrecords.Decode(data)

		Expect(err).NotTo(HaveOccurred())
		Expect(decoded.Findings).To(Equal(record.Findings))
	})

	DescribeTable("keeps a completed review with nothing to act on, without an act turn (R16)", func(findings reviewrecords.Measured[[]reviewrecords.Finding]) {
		record := recordFor("blind")
		record.Processes = record.Processes[:1]
		record.Findings = findings

		_, err := reviewrecords.Encode(record)

		Expect(err).NotTo(HaveOccurred())
	},
		Entry("because it found nothing", reviewrecords.Known([]reviewrecords.Finding{})),
		Entry("because it wrote no list", reviewrecords.Unknown[[]reviewrecords.Finding]("not_written")),
	)

	It("keeps a review that crashed as a result of the method, apart from a fault of the harness (R16)", func() {
		record := recordFor("blind")
		record.Processes = record.Processes[:1]
		record.Processes[0].Exit = reviewrecords.Exit{Reason: "crashed", Code: known(1)}
		record.Exit = record.Processes[0].Exit

		_, err := reviewrecords.Encode(record)

		Expect(err).NotTo(HaveOccurred())
	})

	It("keeps a lost findings list apart from an empty one (R16)", func() {
		record := recordFor("blind")
		record.Findings = reviewrecords.Unknown[[]reviewrecords.Finding]("not_written")

		data, err := reviewrecords.Encode(record)
		Expect(err).NotTo(HaveOccurred())

		Expect(string(data)).To(ContainSubstring(`"findings":{"unknown":"not_written"}`))
		Expect(reviewrecords.Decode(data)).To(Equal(record))
	})

	It("records an unknown measurement as unknown with its reason, never as a number (R16)", func() {
		record := recordFor("blind")
		record.Processes[1].Usage[0].SessionTotal.Output = reviewrecords.Unknown[int64]("killed")

		data, err := reviewrecords.Encode(record)
		Expect(err).NotTo(HaveOccurred())
		var doc document
		Expect(json.Unmarshal(data, &doc)).To(Succeed())
		Expect(at(doc, "processes", 1, "usage", 0, "session_total")["output"]).To(Equal(document{"unknown": "killed"}))

		decoded, err := reviewrecords.Decode(data)
		Expect(err).NotTo(HaveOccurred())
		_, isKnown := decoded.Processes[1].Usage[0].SessionTotal.Output.Value()
		Expect(isKnown).To(BeFalse())
	})

	It("refuses a measurement that was never set, instead of writing zero (R16)", func() {
		record := recordFor("author")
		record.Processes[0].Turns = reviewrecords.Measured[int64]{}

		_, err := reviewrecords.Encode(record)

		Expect(err).To(MatchError(ContainSubstring("not set")))
	})
})

var _ = Describe("the prompt-cache gap in a raw record", func() {
	It("is the time since the continued session's last model call (R38)", func() {
		var doc document
		Expect(json.Unmarshal(edited("blind", func(document) {}), &doc)).To(Succeed())

		Expect(at(doc, "processes", 0)).To(HaveKeyWithValue("prompt_cache_gap_ms", BeNil()))
		Expect(at(doc, "processes", 1)).To(HaveKeyWithValue("prompt_cache_gap_ms", BeEquivalentTo(61000)))
	})

	It("cannot be left out (R38)", func() {
		_, err := reviewrecords.Decode(edited("blind", func(d document) { delete(at(d, "processes", 1), "prompt_cache_gap_ms") }))

		Expect(err).To(MatchError(ContainSubstring("prompt_cache_gap_ms")))
	})

	It("can be unknown (R38)", func() {
		record := recordFor("blind")
		unknown := reviewrecords.Unknown[int64]("not_reported")
		record.Processes[1].PromptCacheGapMS = &unknown

		data, err := reviewrecords.Encode(record)
		Expect(err).NotTo(HaveOccurred())

		Expect(reviewrecords.Decode(data)).To(Equal(record))
	})
})
