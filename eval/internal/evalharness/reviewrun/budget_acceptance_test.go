package reviewrun_test

import (
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrun"
)

var _ = Describe("The budget that an agent is told", func() {
	It("is the one of its own role, and the same in every arm that has the role (R53)", func() {
		b := newBlock(newDiligent().work)
		b.settings.Prompts = reviewrun.Prompts{
			"author": "AUTHOR {{steps}}", "blind-review": "REVIEW {{steps}} {{findings_list}}", "act": "ACT {{steps}}",
			"coach-tool": "TOOL {{steps}} {{findings_list}}", "findings-list": "list",
		}
		b.settings.Steps = map[string]int{"author": 25, "review": 20, "act": 12, "review_and_act": 32}
		Expect(b.run().err).NotTo(HaveOccurred())
		told := map[string]string{}
		for _, v := range b.sandbox.visits {
			if before, seen := told[v.role()]; seen {
				Expect(v.prompt).To(Equal(before))
			}
			told[v.role()] = v.prompt
		}
		Expect(told).To(Equal(map[string]string{
			"author": "AUTHOR 25", "review": "REVIEW 20 list", "act": "ACT 12", "review_and_act": "TOOL 32 list",
		}))
	})

	DescribeTable("is stated in each published prompt (R53)", func(name string) {
		data, err := os.ReadFile(filepath.Join(realPrompts(), name+".md"))
		Expect(err).NotTo(HaveOccurred())
		Expect(string(data)).To(ContainSubstring("{{steps}}"))
	},
		Entry(nil, "author"), Entry(nil, "blind-review"), Entry(nil, "act"), Entry(nil, "coach-tool"),
	)

	It("has to be there for every role before a run starts (R53)", func() {
		b := newBlock(newDiligent().work)
		b.settings.Steps = map[string]int{"author": 25, "review": 20, "act": 12}
		Expect(b.run().err).To(MatchError(ContainSubstring("review_and_act")))
		Expect(b.sandbox.opened).To(BeZero())
	})
})
