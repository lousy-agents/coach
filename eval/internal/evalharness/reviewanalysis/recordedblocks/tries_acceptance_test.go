package recordedblocks_test

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewanalysis/recordedblocks"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
)

// triesOf lists every try in dir as the runner would: broken when one of its records says so, and finished otherwise.
func triesOf(dir, rawHash string) *recordedblocks.Tries {
	GinkgoHelper()
	outcomes := map[string]map[int]recordedblocks.Try{}
	entries, err := os.ReadDir(dir)
	Expect(err).NotTo(HaveOccurred())
	for _, entry := range entries {
		if strings.Contains(entry.Name(), ".grades.") || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		parts := strings.Split(strings.TrimSuffix(strings.TrimSuffix(entry.Name(), ".json"), ".held"), ".")
		number, err := strconv.Atoi(parts[len(parts)-1])
		Expect(err).NotTo(HaveOccurred())
		if outcomes[parts[0]] == nil {
			outcomes[parts[0]] = map[int]recordedblocks.Try{}
		}
		data, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		Expect(err).NotTo(HaveOccurred())
		record, err := reviewrecords.Decode(data)
		if err == nil && (record.Exit.Reason == "harness_error" || record.Exit.Reason == "usage_limit") {
			outcomes[parts[0]][number] = recordedblocks.Try{Outcome: record.Exit.Reason, Step: record.Step}
		} else if outcomes[parts[0]][number].Outcome == "" {
			outcomes[parts[0]][number] = recordedblocks.Try{Outcome: "finished"}
		}
	}
	tries := &recordedblocks.Tries{SHA256: hashB, RecordsSHA256: rawHash}
	for block, byNumber := range outcomes {
		listed := recordedblocks.TriedBlock{BlockID: block}
		for number := 1; number <= len(byNumber); number++ {
			listed.Attempts = append(listed.Attempts, byNumber[number])
		}
		tries.Blocks = append(tries.Blocks, listed)
	}
	return tries
}

var _ = Describe("the runner's list of tries", func() {
	var dir string
	BeforeEach(func() { dir = GinkgoT().TempDir() })

	// listing saves one whole set of records as the last try, and lists the outcomes of all tries.
	listing := func(outcomes ...string) recordedblocks.Plan {
		block := blockOf("go-001")
		for step, each := range block {
			each.record.Attempt = len(outcomes)
			block[step] = each
		}
		save(dir, block)
		hash, err := recordedblocks.RawHash(dir)
		Expect(err).NotTo(HaveOccurred())
		listed := recordedblocks.TriedBlock{BlockID: "go-001"}
		for _, outcome := range outcomes {
			listed.Attempts = append(listed.Attempts, recordedblocks.Try{Outcome: outcome, Step: "blind"})
		}
		stated := posting(dir, plan())
		stated.Tries = &recordedblocks.Tries{SHA256: hashB, RecordsSHA256: hash, Blocks: []recordedblocks.TriedBlock{listed}}
		return stated
	}

	It("(R31) takes the sixth try, and does not count those that the runner stopped itself", func() {
		study, err := recordedblocks.Load(dir, listing("harness_error", "stopped", "usage_limit", "login_refused", "", "stopped", "harness_error", "finished"))
		Expect(err).NotTo(HaveOccurred())
		Expect(study.Blocks).To(HaveLen(1))
		Expect(study.Left).To(HaveLen(7))
		Expect(study.Left[1]).To(Equal(recordedblocks.LeftOut{Block: "go-001", Attempt: 2, Step: "blind", Reason: "stopped"}))
		Expect(study.Left[4].Reason).To(Equal("runner_ended"))
	})

	It("(R31) does not say that a record of an unfinished try counts, when it has a sign of tampering", func() {
		block := blockOf("go-001")
		flagged := block["blind"]
		flagged.grades.IntegrityFlags = []string{"network"}
		block["blind"] = flagged
		save(dir, block)
		plan := posting(dir, plan())
		plan.Tries.Blocks[0].Attempts[0].Outcome = "stopped"
		study, err := recordedblocks.Load(dir, plan)
		Expect(err).NotTo(HaveOccurred())
		Expect(study.Flagged).To(BeEmpty())
	})

	It("(R31) uses no record of a try that did not finish, however whole it looks", func() {
		study, err := recordedblocks.Load(dir, listing("stopped"))
		Expect(err).NotTo(HaveOccurred())
		Expect(study.Blocks).To(BeEmpty())
		Expect(study.Unfinished).To(ContainElement("go-001"))
	})

	DescribeTable("(R31) is refused when it does not fit the records or the protocol", func(change func(*recordedblocks.Plan), message string, outcomes ...string) {
		plan := listing(outcomes...)
		change(&plan)
		_, err := recordedblocks.Load(dir, plan)
		Expect(err).To(MatchError(ContainSubstring(message)))
	},
		Entry("more than five restarts", func(*recordedblocks.Plan) {}, "more than five times",
			"harness_error", "harness_error", "harness_error", "harness_error", "harness_error", "harness_error", "finished"),
		Entry("a try that it does not have", func(plan *recordedblocks.Plan) { plan.Tries.Blocks[0].Attempts = plan.Tries.Blocks[0].Attempts[:1] }, "not in the list", "harness_error", "finished"),
		Entry("a list for other records", func(plan *recordedblocks.Plan) { plan.Tries.RecordsSHA256 = hashA }, "other records", "finished"),
		Entry("an outcome that the runner does not know", func(plan *recordedblocks.Plan) { plan.Tries.Blocks[0].Attempts[0].Outcome = "done" }, "done", "finished"),
		Entry("a list whose hash was not posted", func(plan *recordedblocks.Plan) { plan.RawPosted.TriesSHA256 = "" }, "list of tries whose hash was posted", "finished"),
		Entry("a list that was changed after its hash was posted", func(plan *recordedblocks.Plan) { plan.Tries.SHA256 = hashA }, "list of tries whose hash was posted", "finished"),
		Entry("no list", func(plan *recordedblocks.Plan) { plan.Tries = nil }, "list of tries", "finished"),
	)
})
