package doctor_test

import (
	"io/fs"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("doctor.Run's links at the edges the review found (review round 2)", func() {
	When("a link that leads nowhere sits where a harness would load agent files below it (R2-M2, R2-M3, Q9)", func() {
		DescribeTable("names it in a symlink-unresolved notice, which marks the run incomplete",
			func(tree fstest.MapFS, path string) {
				report := runListing(doctor.Input{FS: tree})

				expectNotices(report, unresolved(path, doctor.ReasonNotExist))
				Expect(report.Complete).To(BeFalse())
			},
			Entry("Codex's .codex", fstest.MapFS{".codex": link("gone")}, ".codex"),
			Entry("Gemini's .gemini", fstest.MapFS{".gemini": link("gone")}, ".gemini"),
			Entry("a package's .claude", fstest.MapFS{"pkg/.claude": link("../gone")}, "pkg/.claude"),
			Entry("a package's .claude/rules", fstest.MapFS{"pkg/.claude/rules": link("../../gone")}, "pkg/.claude/rules"),
			Entry("a folder in a package's .claude/rules", fstest.MapFS{"pkg/.claude/rules/team": link("../../../gone")}, "pkg/.claude/rules/team"),
		)

		It("still calls the same link symlink-dangling where nothing below it would be an agent file", func() {
			report := runListing(doctor.Input{FS: fstest.MapFS{"pkg/.claudex": link("../gone")}})

			expectNotices(report, dangling("pkg/.claudex", doctor.ReasonNotExist))
		})
	})

	When("a link whose name is not UTF-8 leads to a folder (R2-M4, Q14)", func() {
		It("counts it as a folder that could hold an agent file, so the run is incomplete", func() {
			tree := fstest.MapFS{"\xff": link("docs"), "docs/AGENTS.md": {}}

			report := runListing(doctor.Input{FS: tree})

			Expect(report.Notices).To(ContainElement(nonUTF8Folder(".")))
			Expect(report.Notices).NotTo(ContainElement(notUTF8(".", 1)))
			Expect(report.Complete).To(BeFalse())
		})

		It("counts it the same in a folder a copy reaches", func() {
			tree := fstest.MapFS{"docs/v": link("../node_modules/pkg"), "node_modules/pkg/\xff": link("../y"), "node_modules/y/AGENTS.md": {}}

			report := runListing(doctor.Input{FS: tree})

			expectNotices(report, nonUTF8Folder("docs/v"))
		})
	})

	When("a link's text passes through a name that is not UTF-8 (R2-M6, Q14)", func() {
		It("refuses it with reason non_utf8_name before it looks, whatever order the links and the folder are met in", func() {
			tree := fstest.MapFS{"0.md": link(`a/` + "\xff" + `/../b.md`), "z.md": link(`a/` + "\xff" + `/../b.md`), "a/\xff/x": {}, "a/b.md": {}}

			report := runListing(doctor.Input{FS: tree})

			expectNotices(report, unresolved("0.md", doctor.ReasonNonUTF8Name), nonUTF8Folder("a"), unresolved("z.md", doctor.ReasonNonUTF8Name))
			Expect(runListing(doctor.Input{FS: reversedListingFS{tree}})).To(Equal(report))
		})

		It("refuses both links the same way through a folder that holds no such name, after the walk listed that folder (review round 3, R3-M2)", func() {
			tree := fstest.MapFS{"0.md": link(`a/` + "\xff" + `/../b.md`), "z.md": link(`a/` + "\xff" + `/../b.md`), "a/b.md": {}}

			report := runListing(doctor.Input{FS: tree})

			expectNotices(report, unresolved("0.md", doctor.ReasonNonUTF8Name), unresolved("z.md", doctor.ReasonNonUTF8Name))
		})
	})

	When("a copy reaches a folder the walk never listed, holding what the walk reports (R2-M11)", func() {
		It("reports each at the first path the copy reaches it", func() {
			tree := failingPathsFS{
				tree: fstest.MapFS{
					"docs/v": link("../node_modules/pkg"), "node_modules/pkg/d": link("gone"),
					"node_modules/pkg/o": link("/etc/hosts"), "node_modules/pkg/p": {Mode: fs.ModeNamedPipe},
					"node_modules/pkg/u": link(""), "node_modules/pkg/sub/x.md": {},
				},
				failing: map[string]error{"readdir:node_modules/pkg/sub": fs.ErrPermission},
			}

			report := runListing(doctor.Input{FS: tree})

			Expect(report.Notices).To(ConsistOf(
				dangling("docs/v/d", doctor.ReasonNotExist), outsideRoot("docs/v/o", doctor.ReasonAbsolute),
				notice(doctor.NoticeSpecialFile, "docs/v/p", false, reason(doctor.ReasonNamedPipe)),
				unresolved("docs/v/u", doctor.ReasonInvalid),
				notice(doctor.NoticeUnreadableDirectory, "docs/v/sub", true, reason(doctor.ReasonPermission)),
			))
		})
	})

	When("max_link_copies runs out inside the copy of a nested link (R2-M11)", func() {
		It("names the nested link in the limit-reached notice", func() {
			tree := fstest.MapFS{
				".claude/skills/a": link("../../node_modules/A"), "node_modules/A/n": link("../B"),
				"node_modules/B/1.md": {}, "node_modules/B/2.md": {}, "node_modules/B/3.md": {},
			}

			report := runListing(doctor.Input{FS: tree, Limits: doctor.Limits{MaxLinkCopies: 3}})

			Expect(limitNotices(report)).To(Equal([]doctor.Notice{copyLimit(".claude/skills/a/n", 3)}))
		})
	})

	When("a nested link leads back to its own target, deeper than the link the walk met (R2-M11)", func() {
		It("reports the cycle at that link and copies the target once", func() {
			tree := fstest.MapFS{
				".claude/skills/a": link("../../node_modules/A"), "node_modules/A/n": link("../B"),
				"node_modules/B/SKILL.md": {}, "node_modules/B/back": link("."),
			}

			report := runListing(doctor.Input{FS: tree})

			Expect(report.Facts.AgentFiles).To(Equal([]string{".claude/skills/a/n/SKILL.md"}))
			expectNotices(report, cycle(".claude/skills/a/n/back"), notChecked(".claude/skills/a/n/SKILL.md"))
		})
	})
	When("a nested link leads above the folder a copy is inside, into a folder the walk skips (R2-L2)", func() {
		It("copies it, because the copy reaches it by a new path, and stops at the link that comes back down", func() {
			tree := fstest.MapFS{"x": link("node_modules/p"), "node_modules/p/up": link(".."), "node_modules/other/AGENTS.md": {}}

			report := runListing(doctor.Input{FS: tree})

			Expect(report.Facts.AgentFiles).To(Equal([]string{"x/up/other/AGENTS.md"}))
			expectNotices(report, cycle("x/up/p/up"), notChecked("x/up/other/AGENTS.md"))
		})
	})
})
