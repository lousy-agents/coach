package doctor_test

import (
	"fmt"
	"math/rand/v2"
	"slices"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("The folders in which several patterns of claudeMdExcludes together would leave out other files (second round of the review of coach PR 1481, R2-M1)", func() {
	paths := []string{"CLAUDE.md", "AGENTS.md", "app/CLAUDE.md", "app/b/CLAUDE.md", "b/.claude/rules/r.md"}

	It("are all found for several patterns that share letters of a folder's name", func() {
		random := rand.New(rand.NewPCG(27, 14))
		folders := foldersNamed("a", "b", "ab", "ac", "bc", "cc", "abab", "acac", "bcc", "c")
		for range 1_500 {
			patterns := randomExcludesTogether(random)
			answers, known := doctor.ExcludeAnswers(patterns, paths)
			Expect(known).To(BeTrue(), "%q", patterns)
			for range 60 {
				expectAnswerIn(answers, patterns, folders[random.IntN(len(folders))], paths)
			}
		}
	})

	DescribeTable("are found in a folder where one pattern goes on otherwise than another that ends the same way",
		func(folder string, patterns ...string) {
			answers, _ := doctor.ExcludeAnswers(patterns, paths)

			Expect(doctor.ExcludedIn(patterns, folder, paths)[:2]).To(Equal([]bool{true, true}))
			Expect(answers).To(ContainElement(doctor.ExcludedIn(patterns, folder, paths)))
		},
		Entry("with another class of characters", "/b/cc", "**/a/[ab]c/CLAUDE.md", "**/b/[bc]c/CLAUDE.md", "**/cc/AGENTS.md"),
		Entry("through more than one folder", "/b/x/c", "**/a/*/CLAUDE.md", "**/b/**/CLAUDE.md", "**/x/c/AGENTS.md"),
		Entry("with another group that repeats", "/b/dcdc", "**/a/+(bc)/CLAUDE.md", "**/b/+(dc)/CLAUDE.md", "**/dcdc/AGENTS.md"),
	)

	DescribeTable("are no more than those that a folder there is gives, for several patterns, though each alone gives two",
		func(patterns ...string) {
			more := append(paths, "b/CLAUDE.md", "x/CLAUDE.md", "home/CLAUDE.md")
			answers, known := doctor.ExcludeAnswers(patterns, more)

			given := [][]bool{doctor.ExcludedIn(patterns, "/other/folder", more)}
			for _, place := range foldersNamed("app", "b", "ab", "x", "home", ".claude") {
				given = append(given, doctor.ExcludedIn(patterns, place, more))
			}
			Expect(known).To(BeTrue())
			Expect(given).To(ContainElements(answers))
		},
		Entry("packages of the repository by its own name", "**/ab/app/CLAUDE.md", "**/ab/b/CLAUDE.md", "**/ab/x/CLAUDE.md", "**/ab/home/CLAUDE.md"),
		Entry("packages by the path from the disk's root", "/home/ab/app/CLAUDE.md", "/home/ab/b/CLAUDE.md", "/home/ab/x/CLAUDE.md", "/home/ab/home/CLAUDE.md"),
		Entry("folders of different names", "**/app/CLAUDE.md", "**/b/AGENTS.md", "**/x/app/CLAUDE.md"),
		Entry("one turned round", "**/ab/app/CLAUDE.md", "!**/b/**"),
		Entry("one that no folder changes among them", "**/ab/app/CLAUDE.md", "**/AGENTS.md", "**/x/b/CLAUDE.md"),
	)

	DescribeTable("are two for fifty patterns that differ by the name of one folder, however many of those folders the repository lies in",
		func(below string) {
			const inTeam = "/home/team7-x/team7"
			patterns := []string{}
			for i := range 50 {
				patterns = append(patterns, fmt.Sprintf("**/team%d%s", i, below))
			}

			answers, known := doctor.ExcludeAnswers(patterns, paths)

			Expect(known).To(BeTrue())
			Expect(answers).To(ConsistOf(doctor.ExcludedIn(patterns, "/home/me", paths), doctor.ExcludedIn(patterns, inTeam, paths)))
		},
		Entry("all below it", "/**"),
		Entry("the memory files anywhere below it", "/**/{CLAUDE,AGENTS}.md"),
		Entry("one file below it", "/**/b/.claude/rules/r.md"),
		Entry("with any end to its name", "-*/**"),
	)
})

// expectAnswerIn expects the answer of patterns in a repository at folder to be one of answers. ContainElement takes
// seconds for as many as the rows above ask about.
func expectAnswerIn(answers [][]bool, patterns []string, folder string, paths []string) {
	wanted := doctor.ExcludedIn(patterns, folder, paths)
	found := slices.ContainsFunc(answers, func(answer []bool) bool { return slices.Equal(answer, wanted) })
	Expect(found).To(BeTrue(), "%q in %s", patterns, folder)
}
