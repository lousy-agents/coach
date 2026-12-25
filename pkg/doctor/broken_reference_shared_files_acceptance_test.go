package doctor_test

import (
	"fmt"
	"io/fs"
	"strings"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Broken references: a file that several paths lead to (panel round 19, Q2; review round 2, R2-M2)", func() {
	// .claude/agents/r.md is a Claude subagent, which is no instruction file, and comes before the Copilot agent in path order.
	shared := func(content string, more fstest.MapFS) fstest.MapFS {
		tree := fstest.MapFS{".github/agents/r.md": file(content), ".claude/agents/r.md": link("../../.github/agents/r.md")}
		for name, file := range more {
			tree[name] = file
		}
		return tree
	}

	It("puts the finding at the first path the rule reads, not at an agent file before it that is no instruction file", func() {
		found := findingsOf(runOnce(doctor.Input{FS: shared("[a](gone.md)\n", nil)}), brokenReference)

		Expect(found).To(HaveLen(1))
		Expect(found[0].Path).To(Equal(".github/agents/r.md"))
		Expect(found[0].RelatedLocations).To(BeEmpty())
		Expect(found[0].Remediation).NotTo(ContainSubstring("symbolic link"), "the finding is at the file itself")
	})

	It("does not look for a target beside an agent file that is no instruction file", func() {
		tree := shared("[a](helper.md)\n", fstest.MapFS{".claude/agents/helper.md": file("")})

		Expect(brokenIn(tree)).To(Equal([]string{"helper.md"}))
	})

	DescribeTable("cuts at max_references in the order of the paths the rule reads, whatever other path leads to a file",
		func(links string) {
			tree := fstest.MapFS{
				".claude/commands/z.md": link("../../z/CLAUDE.md"), "z/CLAUDE.md": file("[z](z.md)\n"), "a/CLAUDE.md": file(links),
			}

			report := runOnce(doctor.Input{FS: tree, Limits: doctor.Limits{MaxReferences: 1}})

			Expect(subjectsOf(report, brokenReference)).To(Equal([]string{"a.md"}))
			Expect(report.Notices).To(ContainElement(limitReached(cutPath(links), "max_references", 1)))
			Expect(report.Complete).To(BeFalse())
		},
		Entry("where the first file holds as many as it allows", "[a](a.md)\n"),
		Entry("where the first file holds more", "[a](a.md) [b](b.md) [c](c.md) [d](d.md) [e](e.md)\n"),
	)

	DescribeTable("tries a target from the folder of each path the rule reads the file at, whatever their order",
		func(target string, broken bool) {
			tree := fstest.MapFS{
				"a/AGENTS.md": link("../shared/x.md"), "b/AGENTS.md": link("../shared/x.md"), "c/AGENTS.md": link("../shared/x.md"),
				"shared/x.md": file("[a](" + target + ")\n"), "a/in-a.md": file(""), "b/in-b.md": file(""), "c/in-c.md": file(""), "shared/in-shared.md": file(""),
				".gitignore": file("/b/ignored.md\n"),
			}
			want := []string{}
			if broken {
				want = append(want, target)
			}

			Expect(brokenIn(tree)).To(Equal(want))
		},
		Entry("in the first", "in-a.md", false),
		Entry("in the second", "in-b.md", false),
		Entry("in the last", "in-c.md", false),
		Entry("beside the file itself", "in-shared.md", false),
		Entry("in none", "gone.md", true),
		Entry("missing on purpose in one", "ignored.md", false),
	)

	It("tries a folder that two paths share once", func() {
		work := func(paths ...string) int {
			tree := fstest.MapFS{"shared.md": file(strings.Repeat("[a](gone.md)\n", 1_000))}
			for _, path := range paths {
				tree[path] = link("../shared.md")
			}
			_, steps, err := doctor.RunCountingWork(GinkgoT().Context(), doctor.Input{FS: tree})
			Expect(err).NotTo(HaveOccurred())
			return steps
		}

		Expect(work("a/AGENTS.md", "a/CLAUDE.md")).To(BeNumerically("<", work("a/AGENTS.md")+500))
	})

	DescribeTable("counts its work for each of the folders it looks from",
		func(content, other string, atLeast int) {
			work := func(content string) int {
				tree := fstest.MapFS{"shared.md": file(content)}
				for i := range 500 {
					tree[fmt.Sprintf("f%d/AGENTS.md", i)] = link("../shared.md")
				}
				_, steps, err := doctor.RunCountingWork(GinkgoT().Context(), doctor.Input{FS: tree})
				Expect(err).NotTo(HaveOccurred())
				return steps
			}

			Expect(work(content) - work(other)).To(BeNumerically(">=", atLeast))
		},
		Entry("a step to list the folder and one to find it, before it looks for any link", "[a](https://x.y)\n", "[a]https://x.y)\n", 2*500),
		Entry("about a step for each 256 bytes of a target, 14 for this one", "[a](gone.md?"+strings.Repeat("x", 3_800)+")\n", "[a](gone.md?x)\n", 500*12),
	)

	It("gives a target it cannot look at from any of the folders one notice, for the first of them", func() {
		fsys := failingPathsFS{
			tree:    fstest.MapFS{"shared/x.md": file("[a](b.md)\n"), "a/AGENTS.md": link("../shared/x.md")},
			failing: map[string]error{"lstat:shared/b.md": fs.ErrPermission, "lstat:a/b.md": fs.ErrPermission},
		}

		report := runOnce(doctor.Input{FS: fsys})

		expectNoFindings(report)
		Expect(report.Notices).To(ConsistOf(checkFailed("a/AGENTS.md"), notice(doctor.NoticeUnreadableFile, "shared/b.md", true, reason(doctor.ReasonPermission))))
	})

	It("asks the FS about no path through a link when a folder that is a link leads to the file", func() {
		fsys := newImportRecordingFS(fstest.MapFS{"docs/AGENTS.md": file("[a](gone.md)\n"), "latest": link("docs")})

		Expect(subjectsOf(runOnce(doctor.Input{FS: fsys}), brokenReference)).To(Equal([]string{"gone.md"}))

		Expect(fsys.touched("latest/")).To(BeFalse())
	})
})

// cutPath is the file at which a limit of one reference cuts a run whose a/CLAUDE.md holds links and whose z/CLAUDE.md
// holds one.
func cutPath(links string) string {
	if links == "[a](a.md)\n" {
		return "z/CLAUDE.md"
	}
	return "a/CLAUDE.md"
}
