package doctor_test

import (
	"fmt"
	"io/fs"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Git-ignore rules through links and in the search behind them (consensus panel round 8, Q19)", func() {
	When("a link leads to a folder (point 1)", func() {
		It("does not apply the target's own place in the tree at the link's path, only what lies above the link", func() {
			tree := fstest.MapFS{
				".gitignore": gitignore("out/\n"), "out/x.md": {}, "build": link("out"),
			}

			report := runListing(doctor.Input{FS: tree})

			Expect(report.Facts.Files).To(Equal([]string{".gitignore", "build/x.md"}))
		})

		It("leaves a link to a folder alone for a trailing-slash pattern, as git does", func() {
			tree := fstest.MapFS{".gitignore": gitignore("build/\n"), "out/x.md": {}, "build": link("out")}

			report := runListing(doctor.Input{FS: tree})

			Expect(report.Facts.Files).To(Equal([]string{".gitignore", "build/x.md", "out/x.md"}))
		})

		It("does not follow a link a pattern without a slash ignores, and reports it at an agent location", func() {
			tree := fstest.MapFS{".gitignore": gitignore("build\n.claude\n"), "out/x.md": {}, "build": link("out"),
				"shared/rules/a.md": {}, ".claude": link("shared")}

			report := runListing(doctor.Input{FS: tree})

			Expect(report.Facts.Files).To(Equal([]string{".gitignore", "out/x.md", "shared/rules/a.md"}))
			expectNotices(report, ignoredAgentFile(".claude"), readThoughIgnored(".claude/rules/a.md"))
		})

		It("applies a .gitignore above the target's real folder only at real paths, never at the link's", func() {
			tree := fstest.MapFS{
				"pkg/.gitignore": gitignore("*.tmp\n"), "pkg/inner/a.tmp": {}, "pkg/inner/b.md": {}, "inner": link("pkg/inner"),
			}

			report := runListing(doctor.Input{FS: tree})

			Expect(report.Facts.Files).To(Equal([]string{"inner/a.tmp", "inner/b.md", "pkg/.gitignore", "pkg/inner/b.md"}))
		})
	})

	When("an ignored folder sits inside an agent location (point 2)", func() {
		It("names that folder in an ignored-agent-file notice", func() {
			tree := ignoreTree(map[string]string{".claude/rules/.gitignore": "local/\n"},
				".claude/rules/local/mine.md", ".claude/rules/team.md")

			report := runListing(doctor.Input{FS: tree})

			Expect(report.Notices).To(ContainElement(ignoredAgentFile(".claude/rules/local")))
			Expect(report.Facts.AgentFiles).NotTo(ContainElement(".claude/rules/local/mine.md"))
		})
	})

	When("a .gitignore is a link, a folder or a special file (point 3)", func() {
		It("applies nothing from a link and says so in a notice that leaves the run complete", func() {
			tree := fstest.MapFS{"sub/real": gitignore("*\n"), "sub/.gitignore": link("real"), "sub/x": {}}

			report := runListing(doctor.Input{FS: tree})

			expectNotices(report, notice(doctor.NoticeIgnoreFileNotApplied, "sub/.gitignore", false, reason(doctor.ReasonSymlink)))
			Expect(report.Facts.Files).To(Equal([]string{"sub/.gitignore", "sub/real", "sub/x"}))
			Expect(report.Complete).To(BeTrue())
		})

		It("never opens a named pipe called .gitignore and reports it only as the special file it is", func() {
			recorded := &recordingFS{tree: fstest.MapFS{".gitignore": {Mode: fs.ModeNamedPipe}, "x": {}}}

			report := runListing(doctor.Input{FS: recorded})

			expectNotices(report, notice(doctor.NoticeSpecialFile, ".gitignore", false, reason(doctor.ReasonNamedPipe)))
			Expect(recorded.opened()).To(BeEmpty())
		})

		It("walks a folder called .gitignore as any folder and reads nothing from it as patterns", func() {
			tree := treeOf(".gitignore/x", "y")

			report := runListing(doctor.Input{FS: tree})

			expectNotices(report)
			Expect(report.Facts.Files).To(Equal([]string{".gitignore/x", "y"}))
		})
	})

	When("a link inside a copy leads to a folder whose own .gitignore ignores a large folder (point 5, #1401)", func() {
		tree := func(ignored string, extra fstest.MapFS) fstest.MapFS {
			t := fstest.MapFS{
				"apps/web": link("../packages/web"), "packages/web/README.md": {}, "packages/web/lib": link("../../libs/lib"),
				"libs/lib/.gitignore": gitignore(ignored), "libs/lib/src.rs": {},
			}
			for i := range 50 {
				t[fmt.Sprintf("libs/lib/target/f%02d", i)] = &fstest.MapFile{}
			}
			for name, file := range extra {
				t[name] = file
			}
			return t
		}

		It("leaves the ignored folder out of the search, so the run stays complete within max_entries", func() {
			report := runListing(doctor.Input{FS: tree("target/\n", nil), Limits: doctor.Limits{MaxEntries: 40}})

			expectNotices(report)
			Expect(report.Complete).To(BeTrue())
		})

		It("still follows the link when what the search leaves out sits at an agent location, so the copy reports it", func() {
			report := runListing(doctor.Input{
				FS: tree("target/\n.claude/\n", fstest.MapFS{"libs/lib/.claude/rules/x.md": {}}), Limits: doctor.Limits{MaxEntries: 40},
			})

			Expect(report.Notices).To(ContainElement(ignoredAgentFile("apps/web/lib/.claude")))
		})

		It("keeps in the search what the folder's own .gitignore re-includes, so the copy finds the agent file under it (review round 4, R4-M5)", func() {
			agentFile := "libs/lib/.github/AGENTS.md"
			report := runListing(doctor.Input{
				FS: tree("*\n!.github/\n!.github/**\n", fstest.MapFS{agentFile: {}}),
			})

			Expect(report.Facts.AgentFiles).To(ContainElement("apps/web/lib/.github/AGENTS.md"))
			Expect(report.Notices).NotTo(ContainElement(HaveField("Code", doctor.NoticeIgnoredAgentFile)))
		})
	})

	It("never judges a link quiet when a copy would find an agent file, an ignored agent location or an undecided entry below it, on 400 random trees with .gitignore files (point 5, condition 6)", func() {
		for seed := range uint64(400) {
			By(fmt.Sprintf("seed %d", seed))
			expectNoQuietLinkHidesAnything(withRandomIgnores(randomLinkedTree(seed, largeRandomTree), seed))
		}
	})

	It("reaches the same verdict as ancestor-only loading at every path the walk and its copies ask about (point 6)", func() {
		for seed := range uint64(200) {
			By(fmt.Sprintf("seed %d", seed))
			linked := withRandomIgnores(randomLinkedTree(seed, largeRandomTree), seed)
			expectVerdictsMatchAncestors(linked, doctor.IgnoreInput{})
			expectVerdictsMatchAncestors(linklessFS{fsys: linked}, doctor.IgnoreInput{})
			repo := randomIgnoreRepo(seed)
			expectVerdictsMatchAncestors(repo.tree, ignoreInputOf(repo))
		}
	})
})
