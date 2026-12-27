package doctor_test

import (
	"math/rand/v2"
	"slices"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("The folders in which claudeMdExcludes would leave out other files (the maintainer, 2026-12-26)", func() {
	paths := []string{"CLAUDE.md", "AGENTS.md", "app/CLAUDE.md", "app/b/CLAUDE.md", "b/.claude/rules/r.md"}
	places := foldersNamed("app", "b", "ab", "x", "home", ".claude")

	It("are all found: whatever the folder, the answers are ones that doctor works out", func() {
		random := rand.New(rand.NewPCG(14, 27))
		differing := 0
		for range 700 {
			patterns := slices.DeleteFunc(randomExcludes(random), func(pattern string) bool { return !doctor.ReadsExclude(pattern) })
			answers, known := doctor.ExcludeAnswers(patterns, paths)
			Expect(known).To(BeTrue(), "%q", patterns)
			differing += min(len(answers)-1, 1)
			for _, place := range places {
				expectAnswerIn(answers, patterns, place, paths)
			}
		}
		Expect(differing).To(BeNumerically(">", 50))
	})

	DescribeTable("are no more than those that a folder there is gives, for one pattern",
		func(pattern string) {
			answers, _ := doctor.ExcludeAnswers([]string{pattern}, paths)

			given := [][]bool{}
			for _, place := range append(places, "/other/folder") {
				given = append(given, doctor.ExcludedIn([]string{pattern}, place, paths))
			}
			Expect(given).To(ContainElements(answers))
		},
		Entry("a name before it", "**/app/CLAUDE.md"),
		Entry("two names", "**/home/app/CLAUDE.md"),
		Entry("the root of the disk", "/*/CLAUDE.md"),
		Entry("a class", "**/[a-c]pp/CLAUDE.md"),
		Entry("a path from the root of the disk", "/home/app/**"),
		Entry("turned round", "!**/app/**"),
	)

	It("differ by every range of characters that a pattern tells apart", func() {
		answers, _ := doctor.ExcludeAnswers([]string{"**/[a-m]*/[h-z]*/CLAUDE.md"}, []string{"CLAUDE.md", "zed/CLAUDE.md"})

		Expect(answers).To(ConsistOf([]bool{false, false}, []bool{false, true}, []bool{true, false}, []bool{true, true}))
	})

	It("differ where a pattern names a character that a class of another, or its own, starts at", func() {
		for _, patterns := range [][]string{
			{"**/a*/CLAUDE.md", "**/[a-c]x/AGENTS.md"}, {"**/{a*/CLAUDE.md,[a-c]x/AGENTS.md}"},
			{"/home/[+-.]*/CLAUDE.md", "/home/[+-9]x/AGENTS.md"},
		} {
			answers, _ := doctor.ExcludeAnswers(patterns, paths)
			for _, place := range []string{"/home/a", "/home/ax", "/home/bx", "/home/.x", "/home/0x"} {
				expectAnswerIn(answers, patterns, place, paths)
			}
		}
	})

	It("are not worked out for more different answers than a run compares, which it says", func() {
		_, known := doctor.ExcludeAnswers(manyFolderPatterns(), paths)

		Expect(known).To(BeFalse())
	})
})

// manyFolderPatterns are five patterns that folders with a q, v, w, y or z in their name change, each on its own.
func manyFolderPatterns() []string {
	return []string{"**/*q*/CLAUDE.md", "**/*v*/AGENTS.md", "**/*w*/app/CLAUDE.md", "**/*y*/app/b/CLAUDE.md", "**/*z*/b/.claude/rules/r.md"}
}
