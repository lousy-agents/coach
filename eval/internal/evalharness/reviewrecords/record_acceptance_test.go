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
		Entry("S0", "S0"), Entry("S1", "S1"), Entry("none", "none"), Entry("blind", "blind"),
		Entry("coach_hook", "coach_hook"), Entry("coach_hook_then_blind", "coach_hook_then_blind"),
		Entry("coach_tool", "coach_tool"), Entry("coach_tool_then_blind", "coach_tool_then_blind"),
		Entry("self_review", "self_review"),
	)

	DescribeTable("that breaks the format is refused, naming the place (R16)", func(step string, edit func(document), place string) {
		_, err := reviewrecords.Decode(edited(step, edit))

		Expect(err).To(MatchError(ContainSubstring(place)))
	},
		Entry("an unknown key", "S0", func(d document) { d["account"] = "x" }, "account"),
		Entry("an arm the study does not have", "none", func(d document) { d["step"] = "generic_review" }, "step"),
		Entry("cached reads left out of a token count", "S0", func(d document) {
			delete(at(d, "processes", 0, "usage", 0, "cumulative"), "cache_read")
		}, "cache_read"),
		Entry("a null measurement", "S0", func(d document) {
			at(d, "processes", 0, "usage", 0, "cumulative")["output"] = nil
		}, "output"),
		Entry("a negative measurement", "S0", func(d document) { at(d, "processes", 0)["turns"] = -1 }, "turns"),
		Entry("no usage at all, which would add up to zero", "S0", func(d document) {
			at(d, "processes", 0)["usage"] = []any{}
		}, "usage"),
		Entry("an arm built from the wrong session", "blind", func(d document) { at(d, "parent")["step"] = "S1" }, "parent"),
		Entry("an arm without its parent", "blind", func(d document) { d["parent"] = nil }, "parent"),
		Entry("an author session with a parent", "S0", func(d document) {
			d["parent"] = document{"step": "S1", "attempt": 1, "snapshot_sha256": hashA}
		}, "parent"),
		Entry("a finished arm that ran nothing", "blind", func(d document) { d["processes"] = []any{} }, "processes"),
		Entry("a baseline arm that ran something", "none", func(d document) {
			var other document
			Expect(json.Unmarshal(edited("S0", func(document) {}), &other)).To(Succeed())
			d["processes"] = other["processes"]
		}, "processes"),
		Entry("a blind reviewer that continues a session", "blind", func(d document) {
			at(d, "processes", 0)["continues"] = at(d, "processes", 1)["continues"]
		}, "processes[0].continues"),
		Entry("an act turn that continues nothing", "blind", func(d document) {
			at(d, "processes", 1)["continues"] = nil
		}, "processes[1].continues"),
		Entry("a fresh process with inherited tokens", "blind", func(d document) {
			at(d, "processes", 0, "usage", 0, "inherited")["input"] = 1
		}, "processes[0].usage[0].inherited"),
		Entry("a session total below what it inherited", "blind", func(d document) {
			at(d, "processes", 1, "usage", 0, "inherited")["cache_read"] = 5601
		}, "processes[1].usage[0]"),
		Entry("more one-hour cache writes than cache writes", "S0", func(d document) {
			at(d, "processes", 0, "usage", 0, "cumulative")["cache_write_1h"] = 341
		}, "cache_write_1h"),
		Entry("a process that ends before it starts", "S0", func(d document) {
			at(d, "processes", 0)["ended_at"] = "2027-02-01T08:59:59Z"
		}, "processes[0].ended_at"),
		Entry("a record that ends before it starts", "none", func(d document) {
			d["ended_at"] = "2027-02-01T08:59:59Z"
		}, "ended_at"),
		Entry("a problem not judged on a recorded tree", "none", func(d document) {
			at(d, "grades", "problems", 0)["present"] = document{}
		}, "problems[0].present"),
		Entry("a problem judged on a tree that was not recorded", "none", func(d document) {
			at(d, "grades", "problems", 0, "present")["review"] = true
		}, "problems[0].present"),
	)

	DescribeTable("of an arm that stopped before its first process is kept (R16)", func(reason string) {
		record := recordFor("blind")
		record.Processes = []reviewrecords.Process{}
		record.Exit.Reason = reason

		_, err := reviewrecords.Encode(record)

		Expect(err).NotTo(HaveOccurred())
	}, Entry("by a harness error", "harness_error"), Entry("by a usage limit", "usage_limit"))

	It("keeps a malformed line of the findings list as the reviewer wrote it, so bad output cannot lose a trial (R16)", func() {
		record := recordFor("blind")
		record.Findings = []reviewrecords.Finding{{At: startedAt, Text: `{"file": "a.go", "line": "abo`}}

		data, err := reviewrecords.Encode(record)
		Expect(err).NotTo(HaveOccurred())
		decoded, err := reviewrecords.Decode(data)

		Expect(err).NotTo(HaveOccurred())
		Expect(decoded.Findings).To(Equal(record.Findings))
	})

	It("records an unknown measurement as unknown with its reason, never as a number (R16)", func() {
		record := recordFor("S0")
		record.Processes[1].Usage[0].Cumulative.Output = reviewrecords.Unknown[int64]("killed")

		data, err := reviewrecords.Encode(record)
		Expect(err).NotTo(HaveOccurred())
		var doc document
		Expect(json.Unmarshal(data, &doc)).To(Succeed())
		Expect(at(doc, "processes", 1, "usage", 0, "cumulative")["output"]).To(Equal(document{"unknown": "killed"}))

		decoded, err := reviewrecords.Decode(data)
		Expect(err).NotTo(HaveOccurred())
		_, isKnown := decoded.Processes[1].Usage[0].Cumulative.Output.Value()
		Expect(isKnown).To(BeFalse())
	})

	It("refuses a measurement that was never set, instead of writing zero (R16)", func() {
		record := recordFor("S0")
		record.Processes[0].Turns = reviewrecords.Measured[int64]{}

		_, err := reviewrecords.Encode(record)

		Expect(err).To(MatchError(ContainSubstring("not set")))
	})
})

var _ = Describe("the cache facts in a raw record", func() {
	It("hold the prompt-cache gap, the first request's cache split and the build-cache state (R38)", func() {
		var doc document
		Expect(json.Unmarshal(edited("blind", func(document) {}), &doc)).To(Succeed())

		act := at(doc, "processes", 1)
		Expect(at(act, "continues")["gap_ms"]).To(BeEquivalentTo(61000))
		Expect(at(act, "first_request")).To(And(
			HaveKeyWithValue("input", BeEquivalentTo(12)),
			HaveKeyWithValue("cache_write", BeEquivalentTo(340)),
			HaveKeyWithValue("cache_read", BeEquivalentTo(5600)),
		))
		Expect(at(act, "build_cache")).To(Equal(document{"state": "warm", "sha256": hashA}))
	})

	DescribeTable("cannot be left out or contradict the calls (R38)", func(edit func(document), place string) {
		_, err := reviewrecords.Decode(edited("blind", func(d document) { edit(at(d, "processes", 1)) }))

		Expect(err).To(MatchError(ContainSubstring(place)))
	},
		Entry("the gap", func(p document) { delete(at(p, "continues"), "gap_ms") }, "gap_ms"),
		Entry("the first request", func(p document) { delete(p, "first_request") }, "first_request"),
		Entry("the build cache", func(p document) { delete(p, "build_cache") }, "build_cache"),
		Entry("a build-cache state outside warm, cold and unknown", func(p document) {
			at(p, "build_cache")["state"] = "lukewarm"
		}, "build_cache"),
		Entry("a warm build cache without the hash that shows arms had equal ones", func(p document) {
			delete(at(p, "build_cache"), "sha256")
		}, "build_cache"),
		Entry("a first request that is not the first call", func(p document) {
			at(p, "first_request")["cache_read"] = 1
		}, "processes[1].first_request"),
	)

	It("can be unknown (R38)", func() {
		record := recordFor("blind")
		act := &record.Processes[1]
		unknown := reviewrecords.Unknown[int64]("not_reported")
		act.Continues.GapMS = unknown
		act.FirstRequest = reviewrecords.Tokens{Input: unknown, CacheWrite: unknown, CacheWrite1h: unknown, CacheRead: unknown, Output: unknown}
		act.Calls = []reviewrecords.Call{}
		act.BuildCache = reviewrecords.BuildCache{State: "unknown"}

		_, err := reviewrecords.Encode(record)

		Expect(err).NotTo(HaveOccurred())
	})
})
