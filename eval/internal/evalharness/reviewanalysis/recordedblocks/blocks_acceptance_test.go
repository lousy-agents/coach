package recordedblocks_test

import (
	"os"
	"path/filepath"
	"strings"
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
		Tasks: map[string]map[string]string{"go": {"go-001": hashA, "go-002": hashA}},
		Pins: recordedblocks.Pins{
			Coach: recordedblocks.CoachPin{
				Version: "v0.18.0", Commit: strings.Repeat("9", 40), BinarySHA256: map[string]string{"amd64": protocolHash, "arm64": hashA},
			},
			HookScriptSHA256: hashA, TypeScript: "7.0.2", CLIVersion: "1", Model: "m", Effort: "high", GeneratorVersion: "1",
			Images: map[string]string{"go": hashA}, Prompts: map[string]string{"act": hashA},
		},
		Posted: &recordedblocks.Posted{URL: "https://example.test/1", CreatedAt: posted, UpdatedAt: posted, SHA256: protocolHash},
	}
}

// posting adds the comment that states the hash of the raw records in dir.
func posting(dir string, plan recordedblocks.Plan) recordedblocks.Plan {
	GinkgoHelper()
	hash, err := recordedblocks.RawHash(dir)
	Expect(err).NotTo(HaveOccurred())
	ended := began.Add(2 * time.Hour)
	plan.RawPosted = &recordedblocks.Posted{URL: "https://example.test/2", CreatedAt: ended, UpdatedAt: ended, SHA256: hash}
	return plan
}

func load(dir string, plan recordedblocks.Plan) recordedblocks.Study {
	GinkgoHelper()
	plan = posting(dir, plan)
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

	It("(R31) keeps the reason when nobody knows whether a problem is still there", func() {
		block := blockOf("go-001")
		block["blind"].grades.Problems[1].Present["end"] = reviewrecords.Unknown[bool]("signature_changed")
		problems := arm(block, "blind").Problems

		Expect(problems[1].AtEnd).To(BeNil())
		Expect(problems[1].EndUnknown).To(Equal("signature_changed"))
		Expect(problems[0].EndUnknown).To(BeEmpty())
	})

	It("(R31) leaves unknown tokens unknown, and still counts the time and the gaps", func() {
		block := blockOf("go-001")
		block["blind"].record.Processes[1].Usage[0].SessionTotal.Output = reviewrecords.Unknown[int64]("killed")
		result := arm(block, "blind")

		Expect(result.UncachedTokens).To(BeNil())
		Expect(result.TotalTokens).To(BeNil())
		Expect(result.Milliseconds).To(HaveValue(Equal(300_000.0)))
	})

	DescribeTable("(R31) leaves the hook's tokens unknown when the calls do not add up to the session's total", func(change func(*reviewrecords.Tokens)) {
		block := blockOf("go-001")
		change(&block["author_with_hook"].record.Processes[0].Usage[0].SessionTotal)

		Expect(arm(block, "coach_hook").Tokens).To(BeNil())
	},
		Entry("new tokens", func(total *reviewrecords.Tokens) { total.Output = count(260) }),
		Entry("cached tokens", func(total *reviewrecords.Tokens) { total.CacheRead = count(9900) }),
	)

	It("(R31) never charges the hook less than its own calls when the calls add up to more than the total", func() {
		block := blockOf("go-001")
		hooked := &block["author_with_hook"].record.Processes[0]
		// The first call is listed with 15 tokens more than the session's total leaves for it.
		hooked.Calls[0].Tokens.Output = count(215)

		Expect(arm(block, "coach_hook").UncachedTokens).To(HaveValue(Equal(120.0)))
	})

	It("(R31) charges tokens that no listed call has to the hook", func() {
		block := blockOf("go-001")
		block["author_with_hook"].record.Processes[0].Usage[0].SessionTotal.Output = count(220)

		Expect(arm(block, "coach_hook").UncachedTokens).To(HaveValue(Equal(130.0)))
	})

	It("(R31) counts from the first of several hook runs, and never from the agent's own run of coach", func() {
		block := blockOf("go-001")
		hooked := &block["author_with_hook"].record.Processes[0]
		*hooked.ExpectedHookRuns = 2
		hooked.CoachRuns = append([]reviewrecords.CoachRun{
			{Trigger: "agent", StartedAt: began.Add(20 * time.Second), DurationMS: count(1), ExitCode: count(0)},
			{Trigger: "hook", StartedAt: began.Add(140 * time.Second), DurationMS: count(1), ExitCode: count(0)},
		}, hooked.CoachRuns...)

		Expect(arm(block, "coach_hook").Milliseconds).To(HaveValue(Equal(60_000.0)))
	})

	It("(R31) adds up every model that a process used", func() {
		block := blockOf("go-001")
		review := &block["blind"].record.Processes[0]
		review.Usage = append(review.Usage, reviewrecords.ModelUsage{Model: "n", SessionTotal: spent(1000, 0, 0, 0), BeforeProcess: spent(0, 0, 0, 0)})

		Expect(arm(block, "blind").UncachedTokens).To(HaveValue(Equal(5350.0)))
	})

	It("(R31) counts a review without a findings list as a failure of that review", func() {
		block := blockOf("go-001")
		silent := block["blind"]
		silent.record.Findings = reviewrecords.Unknown[[]reviewrecords.Finding]("no_list")
		silent.grades = gradesOf()
		block["blind"] = silent

		Expect(arm(block, "blind").Exit).To(Equal("no_findings_list"))
	})

	It("(R31) counts a finished session whose hook did not run as a failure of the hook, with its cost unknown", func() {
		block := blockOf("go-001")
		hooked := block["author_with_hook"]
		hooked.record.Processes[0].CoachRuns = []reviewrecords.CoachRun{}
		hooked.grades = gradesOf()
		block["author_with_hook"] = hooked
		result := arm(block, "coach_hook")

		Expect(result.Exit).To(Equal("hook_did_not_run"))
		Expect(result.Milliseconds).To(BeNil())
		Expect(result.Problems[0].NamedByPlace).To(BeFalse())
	})

	It("(R31) counts a hook that ran, but not as often as expected, with its measured cost", func() {
		block := blockOf("go-001")
		*block["author_with_hook"].record.Processes[0].ExpectedHookRuns = 2
		result := arm(block, "coach_hook")

		Expect(result.Exit).To(Equal("completed"))
		Expect(result.Milliseconds).To(HaveValue(Equal(60_000.0)))
	})

	It("(R31) does not measure a hook that is recorded as starting after its session ended", func() {
		block := blockOf("go-001")
		block["author_with_hook"].record.Processes[0].CoachRuns[0].StartedAt = began.Add(170 * time.Second)

		Expect(arm(block, "coach_hook").Milliseconds).To(BeNil())
		Expect(arm(block, "coach_hook").Tokens).To(BeNil())
	})

	It("(R31) credits the right kind of problem from any finding, not only the last", func() {
		block := blockOf("go-001")
		both := block["blind"]
		both.grades = gradesOf(named{"p2", true}, named{"p2", false})
		block["blind"] = both

		Expect(arm(block, "blind").Problems[1].NamedByCategory).To(BeTrue())
	})

	It("(R31) accepts the planted problems in any order", func() {
		block := blockOf("go-001")
		problems := block["blind"].grades.Problems
		problems[0], problems[1] = problems[1], problems[0]

		Expect(arm(block, "blind").Problems).To(HaveLen(2))
	})

	It("(R31) shows the first failure of an arm with two steps", func() {
		block := blockOf("go-001")
		hooked := block["author_with_hook"]
		hooked.record.Exit.Reason = "timeout"
		block["author_with_hook"] = hooked

		Expect(arm(block, "coach_hook_then_blind").Exit).To(Equal("timeout"))
	})

	It("(R31) takes the state at the review from an arm's first step and the state at the end from its last", func() {
		block := blockOf("go-001")
		block["author_with_hook"].grades.Problems[0].Present["review"] = no
		block["author_with_hook"].grades.Problems[1].Present["end"] = no
		problems := arm(block, "coach_hook_then_blind").Problems

		Expect(problems[0].AtReview).To(HaveValue(BeFalse()))
		Expect(problems[1].AtEnd).To(HaveValue(BeTrue()))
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

	DescribeTable("(R31) counts a method's own failure as its result", func(reason string) {
		block := blockOf("go-001")
		failed := block["blind"]
		failed.record.Exit.Reason = reason
		failed.record.Findings = reviewrecords.Unknown[[]reviewrecords.Finding](reason)
		failed.record.Processes = failed.record.Processes[:1]
		failed.grades = gradesOf()
		block["blind"] = failed
		result := arm(block, "blind")

		Expect(result.Exit).To(Equal(reason))
		Expect(result.Problems[1].NamedByPlace).To(BeFalse())
		Expect(result.Milliseconds).To(HaveValue(Equal(200_000.0)))
	}, Entry(nil, "refused"), Entry(nil, "token_cap"), Entry(nil, "turn_cap"), Entry(nil, "timeout"), Entry(nil, "killed"), Entry(nil, "crashed"))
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

	// triedBefore saves the tries of go-001 that a fault broke and those that the runner stopped, and then a whole one.
	triedBefore := func(broken, stopped int) {
		for number := 1; number <= broken+stopped; number++ {
			author := blockOf("go-001")["author"]
			author.record.Attempt = number
			if number <= broken {
				author.record.Exit.Reason = "harness_error"
			}
			save(dir, map[string]graded{"author": author})
		}
		whole := blockOf("go-001")
		for step, each := range whole {
			each.record.Attempt = broken + stopped + 1
			whole[step] = each
		}
		save(dir, whole)
	}

	It("(R31) takes the sixth try, and does not count those that the runner stopped itself", func() {
		triedBefore(5, 2)
		study := load(dir, plan())
		Expect(study.Blocks).To(HaveLen(1))
		Expect(study.Left).To(HaveLen(7))
	})

	It("(R31) refuses a block that started again more often than the protocol allows", func() {
		triedBefore(6, 0)
		_, err := recordedblocks.Load(dir, posting(dir, plan()))
		Expect(err).To(MatchError(ContainSubstring("more than five times")))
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
		Entry("a hook that ran where none should be", func(block map[string]graded) {
			block["blind"].record.Processes[1].CoachRuns = []reviewrecords.CoachRun{{Trigger: "hook", StartedAt: began, DurationMS: count(1), ExitCode: count(0)}}
		}, "blind", "unexpected_hook"),
		Entry("a step without a record", func(block map[string]graded) { delete(block, "coach_tool") }, "coach_tool", "no_record"),
	)

	It("(R31) lists a block whose grades were held back, and still takes the posted hash of the raw records", func() {
		before := func() string {
			save(dir, blockOf("go-001"))
			return load(dir, plan()).RawSHA256
		}()
		Expect(os.Remove(filepath.Join(dir, "go-001.blind.study_prompt.1.1.grades.1.json"))).To(Succeed())
		Expect(os.WriteFile(filepath.Join(dir, "go-001.blind.study_prompt.1.1.grades.1.held.json"), []byte(`{}`), 0o600)).To(Succeed())
		study := load(dir, plan())

		Expect(study.RawSHA256).To(Equal(before))
		Expect(study.Left).To(ConsistOf(recordedblocks.LeftOut{Block: "go-001", Attempt: 1, Step: "blind", Reason: "grades_held_back"}))
	})

	It("(R31) names the records that were graded more than once", func() {
		save(dir, blockOf("go-001"))
		data, err := os.ReadFile(filepath.Join(dir, "go-001.author.1.1.json"))
		Expect(err).NotTo(HaveOccurred())
		again := gradesOf()
		again.Grading = 2
		saveGrades(dir, "go-001.author.1.1", reviewrecords.SHA256(data), again)

		Expect(load(dir, plan()).Regraded).To(Equal([]string{"go-001.author.1.1"}))
	})

	It("(R31) counts a session that ended before its hook could run", func() {
		block := blockOf("go-001")
		hooked := block["author_with_hook"]
		hooked.record.Exit.Reason = "timeout"
		hooked.record.Processes[0].Exit.Reason = "timeout"
		hooked.record.Processes[0].CoachRuns = []reviewrecords.CoachRun{}
		block["author_with_hook"] = hooked
		save(dir, block)
		study := load(dir, plan())

		Expect(study.Blocks).To(HaveLen(1))
		Expect(study.Blocks[0].Arms["coach_hook"].Milliseconds).To(BeNil())
	})

	It("(R31) lists the planned tasks that no block finished", func() {
		save(dir, blockOf("go-001"))
		Expect(load(dir, plan()).Unfinished).To(Equal([]string{"go-002"}))
	})

	It("(R31) lists records with a sign of tampering", func() {
		block := blockOf("go-001")
		flagged := block["blind"]
		flagged.grades.IntegrityFlags = []string{"network"}
		block["blind"] = flagged
		save(dir, block)

		Expect(load(dir, plan()).Flagged).To(Equal([]recordedblocks.Flagged{{Record: "go-001.blind.study_prompt.1.1", Flags: []string{"network"}}}))
	})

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
		save(dir, blockOf("go-002"))
		Expect(load(dir, plan()).Blocks).To(HaveLen(1))
	})

	It("(R31) lists a record that was held back for private data", func() {
		block := blockOf("go-001")
		delete(block, "blind")
		save(dir, block)
		notice := `{"schema_version":"1","name":"go-001.blind.study_prompt.1.1","held_back":[]}`
		Expect(os.WriteFile(filepath.Join(dir, "go-001.blind.study_prompt.1.1.held.json"), []byte(notice), 0o600)).To(Succeed())
		study := load(dir, plan())

		Expect(study.HeldBack).To(Equal([]string{"go-001.blind.study_prompt.1.1"}))
		saveGrades(dir, "go-001.blind.study_prompt.1.1", hashA, gradesOf())
		Expect(load(dir, plan()).Left).To(Equal(study.Left), "grades of a held record")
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
		changed := posting(dir, plan())
		change(&changed)
		_, err := recordedblocks.Load(dir, changed)
		Expect(err).To(MatchError(ContainSubstring(message)))
	},
		Entry("a comment without a time", func(plan *recordedblocks.Plan) { plan.Posted.CreatedAt = time.Time{} }, "url, created_at"),
		Entry("a comment without the time of its last change", func(plan *recordedblocks.Plan) { plan.Posted.UpdatedAt = time.Time{} }, "url, created_at"),
		Entry("a comment without an address", func(plan *recordedblocks.Plan) { plan.Posted.URL = "" }, "url, created_at"),
		Entry("a comment changed before it was written", func(plan *recordedblocks.Plan) {
			plan.Posted.UpdatedAt = plan.Posted.CreatedAt.Add(-time.Second)
		}, "before it was written"),
		Entry("an unknown phase", func(plan *recordedblocks.Plan) { plan.Phase = "confirmatry" }, "phase"),
		Entry("no arms", func(plan *recordedblocks.Plan) { plan.Arms = nil }, "no arms"),
		Entry("other raw records than the posted hash is for", func(plan *recordedblocks.Plan) { plan.RawPosted.SHA256 = hashA }, "not the raw records"),
		Entry("no posted hash of the raw records", func(plan *recordedblocks.Plan) { plan.RawPosted = nil }, "raw records"),
		Entry("a hash of the raw records that was posted before the last run ended", func(plan *recordedblocks.Plan) {
			plan.RawPosted.CreatedAt = began.Add(59 * time.Minute)
			plan.RawPosted.UpdatedAt = plan.RawPosted.CreatedAt
		}, "before the last run ended"),
		Entry("a comment on the raw records that was changed later", func(plan *recordedblocks.Plan) {
			plan.RawPosted.UpdatedAt = plan.RawPosted.CreatedAt.Add(time.Second)
		}, "changed"),
		Entry("a comment on the raw records without an address", func(plan *recordedblocks.Plan) { plan.RawPosted.URL = "" }, "url, created_at"),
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

		_, err = recordedblocks.Load(dir, posting(dir, plan()))
		Expect(err).To(MatchError(ContainSubstring("graded another version")))
	})

	DescribeTable("(R31) records that did not run what the protocol pins", func(change func(*reviewrecords.Versions)) {
		block := blockOf("go-002")
		for step, each := range block {
			change(&each.record.Versions)
			block[step] = each
		}
		save(dir, block)
		_, err := recordedblocks.Load(dir, posting(dir, plan()))
		Expect(err).To(MatchError(ContainSubstring("not what the protocol pins")))
	},
		Entry("coach", func(versions *reviewrecords.Versions) { versions.Coach.Version = "v0.19.0" }),
		Entry("the hook script", func(versions *reviewrecords.Versions) { versions.HookScriptSHA256 = protocolHash }),
		Entry("TypeScript", func(versions *reviewrecords.Versions) { versions.TypeScript = "7.1.2" }),
		Entry("the CLI", func(versions *reviewrecords.Versions) { versions.Solver.Version = "2" }),
		Entry("the model", func(versions *reviewrecords.Versions) { versions.Solver.Model = "n" }),
		Entry("the effort", func(versions *reviewrecords.Versions) { versions.Solver.Effort = "low" }),
		Entry("the generator", func(versions *reviewrecords.Versions) { versions.GeneratorVersion = "2" }),
		Entry("the image", func(versions *reviewrecords.Versions) { versions.ImageSHA256 = protocolHash }),
		Entry("a prompt", func(versions *reviewrecords.Versions) { versions.Prompts = map[string]string{"act": protocolHash} }),
		Entry("coach's binary", func(versions *reviewrecords.Versions) { versions.Coach.BinarySHA256 = strings.Repeat("b", 64) }),
		Entry("no prompt at all", func(versions *reviewrecords.Versions) { versions.Prompts = map[string]string{} }),
		Entry("a prompt that the protocol does not have", func(versions *reviewrecords.Versions) { versions.Prompts = map[string]string{"other": hashA} }),
	)

	It("(R31) grades from another detector than the protocol pins", func() {
		block := blockOf("go-002")
		block["blind"].grades.Detectors["linter"] = "2"
		save(dir, block)
		pinned := plan()
		pinned.Pins.Detectors = map[string]string{"linter": "1"}
		_, err := recordedblocks.Load(dir, posting(dir, pinned))
		Expect(err).To(MatchError(ContainSubstring("linter")))
	})

	It("(R31) nothing of a step that lists only the prompts it used", func() {
		pinned := plan()
		pinned.Pins.Prompts["author"] = hashA
		Expect(load(dir, pinned).Blocks).To(HaveLen(1))
	})

	DescribeTable("(R31) records that would count a task twice or mix two", func(change func(block map[string]graded), message string) {
		block := blockOf("go-001")
		change(block)
		save(dir, block)
		_, err := recordedblocks.Load(dir, posting(dir, plan()))
		Expect(err).To(MatchError(ContainSubstring(message)))
	},
		Entry("a second finished attempt", func(block map[string]graded) {
			for step, each := range block {
				each.record.Attempt = 2
				block[step] = each
			}
		}, "finished twice"),
		Entry("a second block of the same task", func(block map[string]graded) {
			for step, each := range block {
				each.record.BlockID = "go-001-again"
				block[step] = each
			}
		}, "finished twice"),
		Entry("a second reviewer", func(block map[string]graded) {
			other, blind := "code_review", block["blind"]
			blind.record.Reviewer = &other
			clear(block)
			block["blind"] = blind
		}, "recorded twice"),
		Entry("a repeat", func(block map[string]graded) {
			for step, each := range block {
				each.record.Repeat = 2
				block[step] = each
			}
		}, "recorded twice"),
	)

	DescribeTable("(R31) a block whose parts do not belong together", func(change func(*graded), message string) {
		block := blockOf("go-002")
		blind := block["blind"]
		change(&blind)
		block["blind"] = blind
		save(dir, block)
		_, err := recordedblocks.Load(dir, posting(dir, plan()))
		Expect(err).To(MatchError(ContainSubstring(message)))
	},
		Entry("a step of another task", func(blind *graded) { blind.record.Task.ID = "go-001" }, "another task"),
		Entry("a step graded for other problems", func(blind *graded) {
			blind.grades.Problems, blind.grades.Findings = blind.grades.Problems[:1], blind.grades.Findings[:0]
		}, "other problems"),
		Entry("a problem that changes groups", func(blind *graded) { blind.grades.Problems[0].CoachRules = "outside" }, "other problems"),
	)

	DescribeTable("(R31) a task that the protocol does not have", func(change func(*reviewrecords.Task)) {
		block := blockOf("go-002")
		for step, each := range block {
			change(&each.record.Task)
			block[step] = each
		}
		save(dir, block)
		_, err := recordedblocks.Load(dir, posting(dir, plan()))
		Expect(err).To(MatchError(ContainSubstring("not a task of the protocol")))
	},
		Entry("an unknown one", func(task *reviewrecords.Task) { task.ID = "go-009" }),
		Entry("one that changed", func(task *reviewrecords.Task) { task.SHA256 = protocolHash }),
		Entry("one in another language", func(task *reviewrecords.Task) { task.Language = "typescript" }),
	)

	It("(R31) a directory without any record of the study", func() {
		empty := GinkgoT().TempDir()
		_, err := recordedblocks.Load(empty, posting(empty, plan()))
		Expect(err).To(MatchError(ContainSubstring("no confirmatory records")))
	})

	It("(R31) states one hash for the raw records that grading does not change", func() {
		before := load(dir, plan())
		data, err := os.ReadFile(filepath.Join(dir, "go-001.author.1.1.json"))
		Expect(err).NotTo(HaveOccurred())
		again := gradesOf()
		again.Grading = 2
		saveGrades(dir, "go-001.author.1.1", reviewrecords.SHA256(data), again)
		after := load(dir, plan())

		Expect(after.RawSHA256).To(Equal(before.RawSHA256))
		Expect(after.RecordsSHA256).NotTo(Equal(before.RecordsSHA256))
	})

	It("(R31) a record without grades", func() {
		Expect(os.Remove(filepath.Join(dir, "go-001.author.1.1.grades.1.json"))).To(Succeed())
		_, err := recordedblocks.Load(dir, posting(dir, plan()))
		Expect(err).To(MatchError(ContainSubstring("no grades")))
	})

	It("(R31) hashes the directory the way the ledger states it", func() {
		first, second := load(dir, plan()), load(dir, plan())
		Expect(first.RecordsSHA256).To(HaveLen(64))
		Expect(first).To(Equal(second))
		Expect(first.Records).To(Equal(6))
	})
})
