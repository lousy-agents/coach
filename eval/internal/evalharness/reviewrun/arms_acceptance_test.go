package reviewrun_test

import (
	"slices"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrun"
)

var _ = Describe("The arms of a block", func() {
	var all *block

	BeforeEach(func() {
		all = newBlock(newDiligent().work).run()
		Expect(all.err).NotTo(HaveOccurred())
	})

	// visits of one step, found by the session files that its processes had.
	roles := func(step string) []string {
		var roles []string
		for _, process := range all.records[step].Processes {
			roles = append(roles, process.Role)
		}
		return roles
	}

	DescribeTable("run the processes of the design, each in its own kind of box (R27)", func(step string, want ...string) {
		Expect(roles(step)).To(HaveExactElements(want))
	},
		Entry("author", "author", "author"),
		Entry("author with the hook", "author_with_hook", "author"),
		Entry("none", "none"),
		Entry("coach_hook", "coach_hook"),
		Entry("blind", "blind", "review", "act"),
		Entry("coach_hook_then_blind", "coach_hook_then_blind", "review", "act"),
		Entry("coach_tool", "coach_tool", "review_and_act"),
		Entry("coach_tool_then_blind", "coach_tool_then_blind", "review", "act"),
	)

	It("gives a new box to every process and closes each one (R27)", func() {
		Expect(all.sandbox.opened).To(Equal(9))
		Expect(all.sandbox.closed).To(Equal(9))
	})

	It("starts each act from its own arm's tree and session, with that session's kind of box (R27)", func() {
		kinds := map[string][]string{}
		for _, v := range all.sandbox.visits {
			switch v.role() {
			case "act":
				Expect(v.files["/work/session/projects/log.jsonl"]).To(Equal("transcript of "+v.resume), "the session copied is the one continued")
				_, usedTool := v.files["/work/repo/review_and_act.txt"]
				kind := string(v.kind)
				if usedTool {
					kind += " after the tool"
				}
				kinds["act"] = append(kinds["act"], kind)
			case "review_and_act":
				Expect(v.files["/work/repo/author.txt"]).To(Equal("by " + v.resume))
				kinds["tool"] = append(kinds["tool"], string(v.kind))
			case "author":
				Expect(v.resume).To(BeEmpty())
				kinds["author"] = append(kinds["author"], string(v.kind))
			}
		}
		Expect(kinds["act"]).To(ConsistOf("plain", "hook", "coach after the tool"))
		Expect(kinds["tool"]).To(ConsistOf("coach"))
		Expect(kinds["author"]).To(ConsistOf("plain", "hook"))
	})

	It("turns the hook on by settings in the hook's sessions only (R27)", func() {
		for _, v := range all.sandbox.visits {
			Expect(slices.Contains(v.args, "--settings")).To(Equal(v.kind == reviewrun.WithHook), "%s in a %s box", v.role(), v.kind)
		}
	})

	It("starts every arm of one session from the same tree (R27)", func() {
		end := all.records["author"].Trees[0].SHA256
		Expect(all.records["none"].Trees[0].SHA256).To(Equal(end))
		Expect(all.records["blind"].Trees[0].SHA256).To(Equal(end))
		Expect(all.records["coach_tool"].Trees[0].SHA256).To(Equal(end))
		Expect(all.records["blind"].Trees[1].SHA256).NotTo(Equal(end), "acting changed the tree")
	})

	It("keeps Coach, the hook, the policy and the author's words from a blind reviewer (R28)", func() {
		reviews := 0
		for _, v := range all.sandbox.visits {
			if v.role() != "review" {
				continue
			}
			reviews++
			Expect(v.kind).To(Equal(reviewrun.Plain))
			Expect(v.resume).To(BeEmpty())
			for name := range v.files {
				Expect(name).NotTo(ContainSubstring(".lousy-agents"))
				Expect(name).NotTo(HavePrefix("/work/session/"))
				Expect(name).NotTo(HavePrefix("/work/out/"))
			}
			Expect(strings.ToLower(strings.Join(v.args, " ") + v.prompt)).NotTo(ContainSubstring("coach"))
		}
		Expect(reviews).To(Equal(3))
	})

	It("has the policy file in every author's tree (R28)", func() {
		for _, v := range all.sandbox.visits {
			if v.role() != "review" {
				Expect(v.files).To(HaveKey("/work/repo/.lousy-agents/coach.json"), v.role())
			}
		}
	})

	It("stops the block when a box is not what its process may have (R28)", func() {
		refused := newBlock(newDiligent().work)
		refused.sandbox.refuse = reviewrun.Plain
		Expect(refused.run().broken().Error()).To(ContainSubstring("not what a"))
		for _, v := range refused.sandbox.visits {
			Expect(v.kind).NotTo(Equal(reviewrun.Plain))
		}
	})

	It("uses equal model, effort, tools and limits everywhere, with no web tools and no subagents (R27)", func() {
		differs := []string{"--settings", "--resume", "--fork-session"}
		var first []string
		for _, v := range all.sandbox.visits {
			var common []string
			for i := 0; i < len(v.args); i++ {
				if slices.Contains(differs, v.args[i]) {
					if v.args[i] != "--fork-session" {
						i++
					}
					continue
				}
				common = append(common, v.args[i])
			}
			if first == nil {
				first = common
			}
			Expect(common).To(Equal(first))
		}
		Expect(first).To(ContainElements("--model", model, "--effort", "high", "--max-turns", "80"))
		Expect(first).To(ContainElements("--disallowedTools", "Bash(git commit:*),Bash(git * commit),Bash(git * commit *)"), "a commit would hide the change from Coach alone")
		tools := first[slices.Index(first, "--tools")+1]
		Expect(strings.Split(tools, ",")).To(ConsistOf("Bash", "Edit", "Glob", "Grep", "Read", "Write"))
	})

	It("runs only the arms that the protocol names, and the sessions they need (R27)", func() {
		some := newBlock(newDiligent().work)
		some.settings.Arms = []string{"none", "blind", "coach_tool"}
		Expect(some.run().err).NotTo(HaveOccurred())
		Expect(some.order).To(ConsistOf("author", "none", "blind", "coach_tool"))
	})

	It("counts nine agent processes in a full block and five without the combined arms (R27)", func() {
		Expect(reviewrun.ModelRuns(allArms)).To(Equal(9))
		Expect(reviewrun.ModelRuns([]string{"none", "blind", "coach_hook", "coach_tool"})).To(Equal(5))
	})

	It("refuses a name that is not an arm", func() {
		for _, name := range []string{"author", "author_with_hook", "self_review"} {
			_, err := reviewrun.StepOrder([]string{name}, "seed", "block")
			Expect(err).To(MatchError(ContainSubstring("not an arm")), name)
		}
	})
})

var _ = Describe("The order of a run", func() {
	parents := map[string]string{
		"none": "author", "blind": "author", "coach_tool": "author", "coach_hook": "author_with_hook",
		"coach_hook_then_blind": "author_with_hook", "coach_tool_then_blind": "coach_tool",
	}

	It("comes from the seed and the block, and a step always follows the one it continues (R30)", func() {
		orders := map[string]bool{}
		for _, seed := range []string{"a", "b", "c", "d", "e"} {
			for _, name := range []string{"one", "two", "three"} {
				order, err := reviewrun.StepOrder(allArms, seed, name)
				Expect(err).NotTo(HaveOccurred())
				again, _ := reviewrun.StepOrder(allArms, seed, name)
				Expect(again).To(Equal(order))
				for step, parent := range parents {
					Expect(slices.Index(order, step)).To(BeNumerically(">", slices.Index(order, parent)), "%s in %v", step, order)
				}
				orders[strings.Join(order, " ")] = true
			}
		}
		Expect(len(orders)).To(BeNumerically(">", 5))
	})

	It("shuffles the blocks by the seed, whatever order they were found in (R30)", func() {
		blocks := []string{"a", "b", "c", "d", "e", "f", "g", "h"}
		reversed := slices.Clone(blocks)
		slices.Reverse(reversed)
		order := reviewrun.BlockOrder(blocks, "seed")
		Expect(order).To(ConsistOf(blocks))
		Expect(reviewrun.BlockOrder(reversed, "seed")).To(Equal(order))
		Expect(reviewrun.BlockOrder(blocks, "another")).NotTo(Equal(order))
	})
})
