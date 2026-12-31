package recordedblocks_test

import (
	"os"
	"path/filepath"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewanalysis"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewanalysis/recordedblocks"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
)

var allArms = []string{"none", "blind", "coach_hook", "coach_hook_then_blind", "coach_tool", "coach_tool_then_blind"}

func plan() recordedblocks.Plan {
	posted := began.Add(-time.Hour)
	return recordedblocks.Plan{
		Phase: "confirmatory", Arms: allArms, ProtocolSHA256: protocolHash,
		Posted: &recordedblocks.Posted{CreatedAt: posted, UpdatedAt: posted, SHA256: protocolHash},
	}
}

func load(dir string, plan recordedblocks.Plan) recordedblocks.Study {
	GinkgoHelper()
	study, err := recordedblocks.Load(dir, plan)
	Expect(err).NotTo(HaveOccurred())
	return study
}

var _ = Describe("reading the raw records into arms", func() {
	var dir string
	BeforeEach(func() { dir = GinkgoT().TempDir() })

	arm := func(block map[string]graded, name string) reviewanalysis.Result {
		GinkgoHelper()
		save(dir, block)
		study := load(dir, plan())
		Expect(study.Blocks).To(HaveLen(1))
		return study.Blocks[0].Arms[name]
	}

	DescribeTable("(R31) takes what each arm added from the records", func(name string, milliseconds, uncached, total float64, placed, inCategory []string) {
		result := arm(blockOf("go-001"), name)

		Expect(result.Milliseconds).To(HaveValue(Equal(milliseconds)))
		Expect(result.UncachedTokens).To(HaveValue(Equal(uncached)))
		Expect(result.TotalTokens).To(HaveValue(Equal(total)))
		var byPlace, byCategory []string
		for _, problem := range result.Problems {
			if problem.NamedByPlace {
				byPlace = append(byPlace, problem.ID)
			}
			if problem.NamedByCategory {
				byCategory = append(byCategory, problem.ID)
			}
		}
		Expect(byPlace).To(ConsistOf(placed))
		Expect(byCategory).To(ConsistOf(inCategory))
	},
		Entry("none adds nothing and names nothing", "none", 0.0, 0.0, 0.0, []string{}, []string{}),
		// Review 300+3000+400, and the author's part after the copy point: 50+500+100.
		Entry("blind is the review, the hand-over and the response", "blind", 300_000.0, 4350.0, 21350.0, []string{"p2"}, []string{}),
		Entry("coach_hook is everything from the hook's first start", "coach_hook", 60_000.0, 120.0, 4120.0, []string{"p1"}, []string{"p1"}),
		Entry("coach_hook_then_blind adds both", "coach_hook_then_blind", 120_000.0, 134.0, 4140.0, []string{"p1", "p2"}, []string{"p1", "p2"}),
		Entry("coach_tool is the author's second look", "coach_tool", 30_000.0, 180.0, 4180.0, []string{"p1"}, []string{"p1"}),
		Entry("coach_tool_then_blind adds both", "coach_tool_then_blind", 60_000.0, 186.0, 4188.0, []string{"p1"}, []string{"p1"}),
	)

	It("(R31) keeps where each problem was, and whether it was still there", func() {
		problems := arm(blockOf("go-001"), "blind").Problems

		Expect(problems[0].Inside).To(BeTrue())
		Expect(problems[1].Inside).To(BeFalse())
		Expect(problems[0].AtReview).To(HaveValue(BeTrue()))
		Expect(problems[0].AtEnd).To(HaveValue(BeFalse()))
		Expect(problems[1].AtEnd).To(HaveValue(BeTrue()))
	})

	It("(R31) leaves unknown tokens unknown, and still counts the time and the gaps", func() {
		block := blockOf("go-001")
		block["blind"].record.Processes[1].Usage[0].SessionTotal.Output = reviewrecords.Unknown[int64]("killed")
		result := arm(block, "blind")

		Expect(result.UncachedTokens).To(BeNil())
		Expect(result.TotalTokens).To(BeNil())
		Expect(result.Milliseconds).To(HaveValue(Equal(300_000.0)))
	})

	It("(R31) leaves the hook's tokens unknown when the calls do not add up to the session's total", func() {
		block := blockOf("go-001")
		block["author_with_hook"].record.Processes[0].Usage[0].SessionTotal.Output = count(260)

		Expect(arm(block, "coach_hook").UncachedTokens).To(BeNil())
	})

	It("(R31) uses the highest grading of a record", func() {
		block := blockOf("go-001")
		save(dir, block)
		data, err := reviewrecords.Encode(block["blind"].record)
		Expect(err).NotTo(HaveOccurred())
		again := gradesOf(named{"p1", true})
		again.Grading = 2
		saveGrades(dir, block["blind"].record.Name(), reviewrecords.SHA256(data), again)

		problems := load(dir, plan()).Blocks[0].Arms["blind"].Problems
		Expect(problems[0].NamedByPlace).To(BeTrue())
		Expect(problems[1].NamedByPlace).To(BeFalse())
	})

	It("(R31) counts a method's own failure as its result", func() {
		block := blockOf("go-001")
		failed := block["blind"]
		failed.record.Exit.Reason = "timeout"
		failed.record.Findings = reviewrecords.Unknown[[]reviewrecords.Finding]("timeout")
		failed.record.Processes = failed.record.Processes[:1]
		failed.grades = gradesOf()
		block["blind"] = failed
		result := arm(block, "blind")

		Expect(result.Exit).To(Equal("timeout"))
		Expect(result.Problems[1].NamedByPlace).To(BeFalse())
		Expect(result.Milliseconds).To(HaveValue(Equal(200_000.0)))
	})
})

var _ = Describe("which blocks count", func() {
	var dir string
	BeforeEach(func() { dir = GinkgoT().TempDir() })

	It("(R31) takes the last attempt of a block that a fault broke", func() {
		first := blockOf("go-001")
		broken := first["blind"]
		broken.record.Exit.Reason = "usage_limit"
		save(dir, map[string]graded{"author": first["author"], "blind": broken})
		second := blockOf("go-001")
		for step, each := range second {
			each.record.Attempt = 2
			second[step] = each
		}
		save(dir, second)
		study := load(dir, plan())

		Expect(study.Blocks).To(HaveLen(1))
		Expect(study.Left).To(ConsistOf(recordedblocks.LeftOut{Block: "go-001", Attempt: 1, Step: "blind", Reason: "usage_limit"}))
	})

	DescribeTable("(R31) lists a block that cannot be compared, with its reason", func(change func(map[string]graded), step, reason string) {
		block := blockOf("go-001")
		change(block)
		save(dir, block)
		study := load(dir, plan())

		Expect(study.Blocks).To(BeEmpty())
		Expect(study.Left).To(ConsistOf(recordedblocks.LeftOut{Block: "go-001", Attempt: 1, Step: step, Reason: reason}))
	},
		Entry("a harness fault", func(block map[string]graded) {
			each := block["blind"]
			each.record.Exit.Reason = "harness_error"
			block["blind"] = each
		}, "blind", "harness_error"),
		Entry("a step without a record", func(block map[string]graded) { delete(block, "coach_tool") }, "coach_tool", "no_record"),
		Entry("a hook that ran less often than expected", func(block map[string]graded) {
			*block["author_with_hook"].record.Processes[0].ExpectedHookRuns = 2
		}, "author_with_hook", "hook_runs"),
	)

	It("(R31) needs only the steps of the arms in the protocol", func() {
		block := blockOf("go-001")
		delete(block, "coach_hook_then_blind")
		delete(block, "coach_tool_then_blind")
		save(dir, block)
		smaller := plan()
		smaller.Arms = []string{"none", "blind", "coach_hook", "coach_tool"}

		Expect(load(dir, smaller).Blocks[0].Arms).To(HaveLen(4))
	})

	It("(R31) keeps pilot records out of the confirmatory results", func() {
		block := blockOf("go-001")
		for step, each := range block {
			each.record.Phase = "pilot"
			block[step] = each
		}
		save(dir, block)
		Expect(load(dir, plan()).Blocks).To(BeEmpty())
	})

	It("(R31) lists a record that was held back for private data", func() {
		block := blockOf("go-001")
		delete(block, "blind")
		save(dir, block)
		notice := `{"schema_version":"1","name":"go-001.blind.study_prompt.1.1","held_back":[]}`
		Expect(os.WriteFile(filepath.Join(dir, "go-001.blind.study_prompt.1.1.held.json"), []byte(notice), 0o600)).To(Succeed())
		study := load(dir, plan())

		Expect(study.HeldBack).To(Equal([]string{"go-001.blind.study_prompt.1.1"}))
		Expect(study.Left).To(ConsistOf(recordedblocks.LeftOut{Block: "go-001", Attempt: 1, Step: "blind", Reason: "held_back"}))
	})
})

var _ = Describe("what the analysis refuses", func() {
	var dir string
	BeforeEach(func() {
		dir = GinkgoT().TempDir()
		save(dir, blockOf("go-001"))
	})

	DescribeTable("(R33) records that do not follow a protocol posted before them", func(change func(*recordedblocks.Plan), message string) {
		changed := plan()
		change(&changed)
		_, err := recordedblocks.Load(dir, changed)
		Expect(err).To(MatchError(ContainSubstring(message)))
	},
		Entry("no posted protocol", func(plan *recordedblocks.Plan) { plan.Posted = nil }, "no comment"),
		Entry("a trial before the post", func(plan *recordedblocks.Plan) {
			plan.Posted.CreatedAt = began.Add(time.Second)
			plan.Posted.UpdatedAt = plan.Posted.CreatedAt
		}, "started before"),
		Entry("a comment edited after the first trial", func(plan *recordedblocks.Plan) { plan.Posted.UpdatedAt = began.Add(time.Second) }, "edited"),
		Entry("a comment with another hash", func(plan *recordedblocks.Plan) { plan.Posted.SHA256 = hashA }, "another protocol"),
		Entry("records of another protocol", func(plan *recordedblocks.Plan) { plan.ProtocolSHA256 = hashA; plan.Posted.SHA256 = hashA }, "another protocol"),
	)

	It("(R31) a record that changed after it was graded", func() {
		path := filepath.Join(dir, "go-001.author.1.1.json")
		data, err := os.ReadFile(path)
		Expect(err).NotTo(HaveOccurred())
		Expect(os.WriteFile(path, append(data, '\n'), 0o600)).To(Succeed())

		_, err = recordedblocks.Load(dir, plan())
		Expect(err).To(MatchError(ContainSubstring("graded another version")))
	})

	It("(R31) records of more than one version of what is under test", func() {
		block := blockOf("go-002")
		for step, each := range block {
			each.record.Versions.Solver.Version = "2"
			block[step] = each
		}
		save(dir, block)
		_, err := recordedblocks.Load(dir, plan())
		Expect(err).To(MatchError(ContainSubstring("pinned version changed")))
	})

	It("(R31) a record without grades", func() {
		Expect(os.Remove(filepath.Join(dir, "go-001.author.1.1.grades.1.json"))).To(Succeed())
		_, err := recordedblocks.Load(dir, plan())
		Expect(err).To(MatchError(ContainSubstring("no grades")))
	})

	It("(R31) hashes the directory the way the ledger states it", func() {
		first, second := load(dir, plan()), load(dir, plan())
		Expect(first.RecordsSHA256).To(HaveLen(64))
		Expect(first).To(Equal(second))
		Expect(first.Records).To(Equal(6))
	})
})
