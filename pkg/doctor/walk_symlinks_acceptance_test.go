package doctor_test

import (
	"fmt"
	"io/fs"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func outsideRoot(path string, how doctor.NoticeReason) doctor.Notice {
	return notice(doctor.NoticeSymlinkOutsideRoot, path, false, reason(how))
}

func dangling(path string, why doctor.NoticeReason) doctor.Notice {
	return notice(doctor.NoticeSymlinkDangling, path, false, reason(why))
}

func unresolved(path string, why doctor.NoticeReason) doctor.Notice {
	return notice(doctor.NoticeSymlinkUnresolved, path, true, reason(why))
}

var _ = Describe("doctor.Run's walk over symbolic links", func() {
	When("a link leads to a file inside the tree", func() {
		It("admits the file at the link's path as well as its own", func() {
			tree := fstest.MapFS{"notes/real.md": &fstest.MapFile{Data: []byte("x")}, "alias.md": link("notes/real.md")}

			report := runListing(doctor.Input{FS: tree})

			Expect(report.Facts.Files).To(Equal([]string{"alias.md", "notes/real.md"}))
			Expect(report.Complete).To(BeTrue())
		})
	})

	When("a link leads to a directory inside the tree", func() {
		It("walks the directory again below the link's path, where a harness would load it", func() {
			tree := fstest.MapFS{"shared/skills/x/notes.md": &fstest.MapFile{Data: []byte("x")}, "docs/skills": link("../shared/skills")}

			report := runListing(doctor.Input{FS: tree})

			Expect(report.Facts.Files).To(Equal([]string{"docs/skills/x/notes.md", "shared/skills/x/notes.md"}))
		})
	})

	When("a link's target runs through another link and then '..'", func() {
		It("resolves it as the kernel does, one segment at a time, not by cleaning the text", func() {
			tree := fstest.MapFS{
				"deep/inner/x.md": &fstest.MapFile{Data: []byte("x")},
				"sub":             link("deep/inner"),
				"up":              link("sub/.."),
			}

			report := runListing(doctor.Input{FS: tree})

			Expect(report.Facts.Files).To(Equal([]string{"deep/inner/x.md", "sub/x.md", "up/inner/x.md"}))
			Expect(report.Complete).To(BeTrue())
		})
	})

	When("a link leads outside the tree", func() {
		DescribeTable("never reads its target, and emits a symlink-outside-root notice saying how it leaves, which marks the run incomplete because an agent loads what is there (AC-5.5; consensus panel round 22, Q1.9)",
			func(linkPath, target string, how doctor.NoticeReason) {
				recorded := &recordingFS{tree: fstest.MapFS{linkPath: link(target), "README.md": &fstest.MapFile{}}}

				report := runListing(doctor.Input{FS: recorded})

				expectNotices(report, outsideLoaded(linkPath, how))
				Expect(report.Complete).To(BeFalse())
				Expect(report.Facts.Files).To(Equal([]string{"README.md"}))
				Expect(recorded.accessed).NotTo(ContainElement(Not(BeElementOf(".", "docs", linkPath, "README.md"))))
			},
			Entry("climbing out of the root", "CLAUDE.md", "../shared/CLAUDE.md", doctor.ReasonAboveRoot),
			Entry("climbing out of a subdirectory", "docs/CLAUDE.md", "../../shared/CLAUDE.md", doctor.ReasonAboveRoot),
			Entry("an absolute target", "CLAUDE.md", "/etc/shared/CLAUDE.md", doctor.ReasonAbsolute),
			Entry("climbing out and back in by the root's own name, which the library never knows", "CLAUDE.md", "../repo/README.md", doctor.ReasonAboveRoot),
		)
	})

	When("a link at an agent file's path, or at a directory above a catalog path, leads to nothing", func() {
		DescribeTable("emits a symlink-dangling notice and a finding, which leave the run complete (#1392, #1496)",
			func(tree fstest.MapFS, want ...doctor.Notice) {
				report := runListing(doctor.Input{FS: tree})

				expectNotices(report, want...)
				Expect(subjectsOf(report, danglingAgentLink)).To(HaveLen(len(want)))
				Expect(report.Complete).To(BeTrue())
			},
			Entry("a link to missing settings", fstest.MapFS{".claude/settings.local.json": link("missing.json")},
				dangling(".claude/settings.local.json", doctor.ReasonNotExist)),
			Entry("a .codex link to a missing directory", fstest.MapFS{".codex": link("shared/codex")},
				dangling(".codex", doctor.ReasonNotExist)),
			Entry("a link to a missing folder of a skill", fstest.MapFS{".claude/skills/x": link("missing")},
				dangling(".claude/skills/x", doctor.ReasonNotExist)),
			Entry("a link inside a skill directory", fstest.MapFS{".claude/skills/x/forms.md": link("gone.md")},
				dangling(".claude/skills/x/forms.md", doctor.ReasonNotExist)),
			Entry("agent files linked to each other in a loop", fstest.MapFS{".claude/hooks/a.sh": link("b.sh"), ".claude/hooks/b.sh": link("a.sh")},
				dangling(".claude/hooks/a.sh", doctor.ReasonLoop), dangling(".claude/hooks/b.sh", doctor.ReasonLoop)),
		)
	})

	When("a link at any other path cannot be resolved", func() {
		DescribeTable("emits a symlink-dangling notice with the reason, which leaves the run complete, because no check applies there",
			func(target string, why doctor.NoticeReason) {
				tree := fstest.MapFS{"README.md": &fstest.MapFile{}, "docs/guide.md": &fstest.MapFile{}, "alias": link(target)}

				report := runListing(doctor.Input{FS: tree})

				expectNotices(report, dangling("alias", why))
				Expect(report.Complete).To(BeTrue())
			},
			Entry("a missing file", "gone.md", doctor.ReasonNotExist),
			Entry("a missing directory along the way", "missing/guide.md", doctor.ReasonNotExist),
			Entry("a file used as a directory", "README.md/guide.md", doctor.ReasonNotExist),
			Entry("a file used as a directory, then left with '..'", "README.md/../docs/guide.md", doctor.ReasonNotExist),
		)

		It("names each link of a loop in a symlink-dangling notice, instead of following them forever", func() {
			report := runListing(doctor.Input{FS: fstest.MapFS{"loop-a": link("loop-b"), "loop-b": link("loop-a")}})

			expectNotices(report, dangling("loop-a", doctor.ReasonLoop), dangling("loop-b", doctor.ReasonLoop))
		})
	})

	When("a link's text is empty", func() {
		It("emits a symlink-unresolved notice with reason invalid, wherever the link is", func() {
			report := runListing(doctor.Input{FS: fstest.MapFS{"alias": link("")}})

			expectNotices(report, unresolved("alias", doctor.ReasonInvalid))
		})
	})

	When("a link leads to a directory that holds it", func() {
		It("does not walk into the cycle, and names the link in a symlink-cycle notice that leaves the run complete, since every file behind it is walked at its own path", func() {
			report := runListing(doctor.Input{FS: fstest.MapFS{"docs/guide.md": &fstest.MapFile{}, "docs/up": link("..")}})

			expectNotices(report, notice(doctor.NoticeSymlinkCycle, "docs/up", false, doctor.NoticeDetail{}))
			Expect(report.Facts.Files).To(Equal([]string{"docs/guide.md"}))
			Expect(report.Complete).To(BeTrue())
		})
	})

	When("a link leads to a named pipe, socket or device", func() {
		DescribeTable("never opens it, and emits the notice its path calls for",
			func(linkPath string, want doctor.Notice) {
				recorded := &recordingFS{tree: fstest.MapFS{"pipe": {Mode: fs.ModeNamedPipe}, linkPath: link("pipe")}}

				report := runListing(doctor.Input{FS: recorded})

				Expect(report.Notices).To(ContainElement(want))
				Expect(report.Facts.Files).To(BeEmpty())
				Expect(recorded.opened()).To(BeEmpty())
			},
			Entry("at an ordinary path: special-file, which leaves the run complete", "notes.md",
				notice(doctor.NoticeSpecialFile, "notes.md", false, reason(doctor.ReasonNamedPipe))),
			Entry("at an agent file's path: unreadable-file, not_regular, which marks it incomplete", "CLAUDE.md",
				notice(doctor.NoticeUnreadableFile, "CLAUDE.md", true, reason(doctor.ReasonNotRegular))),
		)
	})

	When("a link the spec would skip by its name leads to a directory that holds it", func() {
		It("skips it as it would a directory of that name, with no notice", func() {
			report := runListing(doctor.Input{FS: fstest.MapFS{"docs/guide.md": &fstest.MapFile{}, "docs/node_modules": link("..")}})

			expectNotices(report)
			Expect(report.Complete).To(BeTrue())
		})
	})

	When("a link below the root leads to a directory that holds it", func() {
		DescribeTable("does not walk into the cycle, and names the link in a symlink-cycle notice",
			func(linkPath, target string) {
				report := runListing(doctor.Input{FS: fstest.MapFS{"a/b/x.md": &fstest.MapFile{}, linkPath: link(target)}})

				expectNotices(report, notice(doctor.NoticeSymlinkCycle, linkPath, false, doctor.NoticeDetail{}))
				Expect(report.Facts.Files).To(Equal([]string{"a/b/x.md"}))
			},
			Entry("its parent", "a/b/up", ".."),
			Entry("its own directory", "a/b/self", "."),
			Entry("a directory two levels up", "a/b/top", "../.."),
		)
	})

	When("a link's name is one the spec skips", func() {
		DescribeTable("skips it before resolving it, as it would a directory of that name, with no notice (DR-8)",
			func(name, target string) {
				report := runListing(doctor.Input{FS: fstest.MapFS{"README.md": &fstest.MapFile{}, name: link(target)}})

				expectNotices(report)
				Expect(report.Complete).To(BeTrue())
			},
			Entry("a dangling node_modules", "node_modules", "build/nm"),
			Entry("a .git that loops", ".git", ".git"),
			Entry("a dist outside the tree", "dist", "../elsewhere"),
			Entry("a fixtures link below tests", "tests/fixtures", "../shared"),
		)
	})

	When("a link's text holds backslashes or a volume name, as Windows writes a path (consensus panel Q17)", func() {
		DescribeTable("reads it literally, as the kernel on Linux and macOS does: '\\' and ':' are name characters and the text names the file of that name (DR-4, AC-5.2)",
			func(target string, present bool) {
				agent := fstest.MapFS{"CLAUDE.md": link(target)}
				ordinary := fstest.MapFS{"docs/alias": link(target)}
				if present {
					agent[target] = &fstest.MapFile{}
					ordinary["docs/"+target] = &fstest.MapFile{}
				}

				agentReport := runListing(doctor.Input{FS: agent})
				ordinaryReport := runListing(doctor.Input{FS: ordinary})

				if present {
					Expect(agentReport.Facts.Files).To(ConsistOf(target, "CLAUDE.md"))
					expectNotices(agentReport)
					Expect(ordinaryReport.Facts.Files).To(ConsistOf("docs/"+target, "docs/alias"))
					expectNotices(ordinaryReport)
					return
				}
				expectNotices(agentReport, dangling("CLAUDE.md", doctor.ReasonNotExist))
				Expect(subjectsOf(agentReport, danglingAgentLink)).To(Equal([]string{"CLAUDE.md"}))
				expectNotices(ordinaryReport, dangling("docs/alias", doctor.ReasonNotExist))
			},
			Entry("a relative name with backslashes that exists", `sub\x.md`, true),
			Entry("a relative name with backslashes that does not", `sub\x.md`, false),
			Entry("a name climbing with backslashes, which is one name here", `..\..\shared\CLAUDE.md`, false),
			Entry("a drive-letter name that exists", `C:\shared\CLAUDE.md`, true),
			Entry("a drive-letter name that does not", `C:\shared\CLAUDE.md`, false),
			Entry("a drive-relative name that exists", `c:shared`, true),
			Entry("a drive-relative name that does not", `c:shared`, false),
			Entry("a name with a leading backslash that exists", `\shared\CLAUDE.md`, true),
			Entry("a name with a leading backslash that does not", `\shared\CLAUDE.md`, false),
			Entry("a UNC name", `\\server\share\CLAUDE.md`, false),
		)

		It("still calls text with a leading '/' absolute", func() {
			report := runListing(doctor.Input{FS: fstest.MapFS{"docs/alias": link("/shared/CLAUDE.md")}})

			expectNotices(report, outsideRoot("docs/alias", doctor.ReasonAbsolute))
		})

		It("reads a link to a directory named with a backslash as that directory, not as a path through a and b", func() {
			tree := fstest.MapFS{"alias": link(`a\b`), `a\b/x.md`: {}, "a/b/y.md": {}}

			report := runListing(doctor.Input{FS: tree})

			Expect(report.Facts.Files).To(Equal([]string{`a/b/y.md`, `a\b/x.md`, "alias/x.md"}))
		})

		It("reports a backslash name that matches only a path through folders as one that leads to nothing", func() {
			tree := fstest.MapFS{".claude/hooks/a.sh": link(`docs\none.md`), "docs/none.md": {}}

			report := runListing(doctor.Input{FS: tree})

			expectNotices(report, dangling(".claude/hooks/a.sh", doctor.ReasonNotExist))
			Expect(subjectsOf(report, danglingAgentLink)).To(Equal([]string{".claude/hooks/a.sh"}))
		})
	})

	When("a link's text holds '.' segments", func() {
		DescribeTable("skips them as the kernel does",
			func(target string) {
				report := runListing(doctor.Input{FS: fstest.MapFS{"d/x.md": &fstest.MapFile{}, "alias": link(target)}})

				Expect(report.Facts.Files).To(Equal([]string{"alias", "d/x.md"}))
				expectNotices(report)
			},
			Entry("at the start", "./d/x.md"),
			Entry("in the middle", "d/./x.md"),
			Entry("doubled separators", "d//x.md"),
		)
	})

	When("a link leads through a chain of links", func() {
		DescribeTable("follows up to 40 links, as Linux does, and calls a 41st a loop",
			func(chain int, want []doctor.Notice) {
				tree := fstest.MapFS{"target.md": &fstest.MapFile{}}
				for i := 1; i < chain; i++ {
					tree[fmt.Sprintf("l%02d", i)] = link(fmt.Sprintf("l%02d", i+1))
				}
				tree[fmt.Sprintf("l%02d", chain)] = link("target.md")

				report := runListing(doctor.Input{FS: tree})

				Expect(report.Notices).To(Equal(append([]doctor.Notice{}, want...)))
			},
			Entry("40 links resolve", 40, nil),
			Entry("41 links are a loop", 41, []doctor.Notice{dangling("l01", doctor.ReasonLoop)}),
		)
	})

	When("a link's text cannot be read", func() {
		It("emits a symlink-unresolved notice with the fixed reason", func() {
			tree := fstest.MapFS{"CLAUDE.md": link("AGENTS.md"), "AGENTS.md": &fstest.MapFile{}}

			report := runListing(doctor.Input{FS: failingPathsFS{tree: tree, failing: map[string]error{"CLAUDE.md": fs.ErrPermission}}})

			Expect(report.Notices).To(ContainElement(unresolved("CLAUDE.md", doctor.ReasonPermission)))
			Expect(report.Facts.Files).To(Equal([]string{"AGENTS.md"}))
		})
	})

	When("the FS cannot read symbolic links", func() {
		It("emits a symlink-unresolved notice for each link the walk meets, which marks the run incomplete (AC-3.4)", func() {
			tree := fstest.MapFS{"README.md": &fstest.MapFile{}, "docs/alias.md": link("../README.md")}

			report := runListing(doctor.Input{FS: linklessFS{fsys: tree}})

			expectNotices(report, unresolved("docs/alias.md", doctor.ReasonNoLinkFacts))
			Expect(report.Complete).To(BeFalse())
			Expect(report.IncompleteCauses).To(Equal([]doctor.IncompleteCause{{Code: doctor.NoticeSymlinkUnresolved, Count: 1}}))
		})

		It("is complete when the tree holds no link (AC-3.4)", func() {
			report := runListing(doctor.Input{FS: linklessFS{fsys: treeOf(cleanTreeFiles...)}})

			Expect(report.Complete).To(BeTrue())
			Expect(report.Facts.Files).To(Equal(cleanTreeFiles))
		})
	})
})
