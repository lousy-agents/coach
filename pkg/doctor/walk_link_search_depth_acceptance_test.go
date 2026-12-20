package doctor_test

import (
	"fmt"
	"io/fs"
	"strings"
	"sync/atomic"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func depthCut(path string) doctor.Notice { return limitReached(path, "max_depth", 10) }

var _ = Describe("doctor.Run's search behind links, its depth and its counts", func() {
	When("a link inside a copy leads into a chain of folders far deeper than max_depth (R3-H1)", func() {
		It("follows it to the skill's file and stops the copy at one max_depth cut", func() {
			report := runListing(doctor.Input{FS: newIndexedFS(deepSearchTree(400))})

			Expect(limitNotices(report)).To(Equal([]doctor.Notice{depthCut(".claude/skills/x/l" + strings.Repeat("/a", 7))}))
		})
	})

	When("a link's target lies deeper than max_depth below the root (R4-M1)", func() {
		DescribeTable("admits it at the link's path, because max_depth counts along the path a harness sees",
			func(tree fstest.MapFS, maxDepth int, want string) {
				report := runListing(doctor.Input{FS: tree, Limits: doctor.Limits{MaxDepth: maxDepth}})

				Expect(report.Facts.AgentFiles).To(ContainElement(want))
				Expect(limitNotices(report)).NotTo(ContainElement(HaveField("Path", want)))
			},
			Entry("a CLAUDE.md that links to one 10 folders down a package tree, at the default max_depth",
				fstest.MapFS{"CLAUDE.md": link(deepPackagePath(10)), deepPackagePath(10): {}}, 0, "CLAUDE.md"),
			Entry("an AGENTS.md whose text goes down 3 folders and back up to the root, at max_depth 2",
				fstest.MapFS{"AGENTS.md": link("a/b/c/../../../x.md"), "x.md": {}, "a/b/c/keep.txt": {}}, 2, "AGENTS.md"),
		)

		It("copies a linked folder whose real path lies deeper than max_depth, where the link shows it within max_depth", func() {
			tree := fstest.MapFS{"docs": link("x/a/b/c"), "x/a/b/c/AGENTS.md": {}}

			report := runListing(doctor.Input{FS: tree, Limits: doctor.Limits{MaxDepth: 3}})

			Expect(report.Facts.AgentFiles).To(ContainElement("docs/AGENTS.md"))
		})
	})

	When("a link's text walks a chain of folders deeper than any repository holds (R3-H2, R4-M1)", func() {
		It("stops the resolution at 256 folders, with symlink-unresolved too_long at the link, whatever max_depth is", func() {
			report := runListing(doctor.Input{FS: deepTargetTree(400), Limits: doctor.Limits{MaxDepth: 500}})

			Expect(report.Notices).To(ContainElement(unresolved("l.md", doctor.ReasonTooLong)))
			Expect(report.Facts.Files).NotTo(ContainElement("l.md"))
		})

		It("resolves a link whose target lies 256 folders down", func() {
			report := runListing(doctor.Input{FS: deepTargetTree(256)})

			Expect(report.Facts.Files).To(ContainElement("l.md"))
		})
	})

	When("the only undecided entry behind a nested link was already reported at its own path (R3-M1)", func() {
		It("does not follow the link, so no file is admitted at the link's path", func() {
			tree := fstest.MapFS{"docs": link("lib"), "lib/x": link("../vendor/x"), "vendor/x/readme.md": {}, "vendor/x/bad": link("")}

			report := runListing(doctor.Input{FS: tree})

			Expect(report.Facts.Files).To(Equal([]string{"lib/x/readme.md", "vendor/x/readme.md"}))
			expectNotices(report, unresolved("vendor/x/bad", doctor.ReasonInvalid))
		})
	})

	When("a copy's entries are counted against max_entries (R3-M2)", func() {
		DescribeTable("counts them in byte order of their paths, so a cut never drops an entry that fits",
			func(maxEntries int, wantCopy bool, wantLimits []doctor.Notice) {
				report := runListing(doctor.Input{FS: selfLinkedFolderTree(50), Limits: doctor.Limits{MaxEntries: maxEntries}})

				if wantCopy {
					Expect(report.Facts.AgentFiles).To(ContainElement("a/AGENTS.md"))
				} else {
					Expect(report.Facts.AgentFiles).NotTo(ContainElement("a/AGENTS.md"))
				}
				Expect(limitNotices(report)).To(Equal(wantLimits))
			},
			Entry("one short of a/AGENTS.md, the 55th entry", 54, false, []doctor.Notice{limitReached("a", "max_entries", 54)}),
			Entry("exactly enough for it", 55, true, []doctor.Notice{limitReached("a", "max_entries", 55)}),
			Entry("one short of the last entry, a/f49.md, the 105th", 104, true, []doctor.Notice{limitReached("a", "max_entries", 104)}),
			Entry("the review's 105, which every entry fits", 105, true, []doctor.Notice{}),
		)
	})

	When("three skills link to each other and max_entries cuts the copies (conformance case link-farm-agent-limit)", func() {
		DescribeTable("pins the cut: one entry either side of the case's 31 changes the report",
			func(maxEntries int, files int, wantLimits []doctor.Notice) {
				report := runListing(doctor.Input{FS: skillFarmTree(), Limits: doctor.Limits{MaxEntries: maxEntries}})

				Expect(report.Facts.FileCount).To(Equal(files))
				Expect(limitNotices(report)).To(Equal(wantLimits))
			},
			Entry("30 cuts at d2/to1", 30, 14, []doctor.Notice{limitReached(".claude/skills/d2/to1", "max_entries", 30)}),
			Entry("31 cuts at d2/to1/to0, before its SKILL.md", 31, 14, []doctor.Notice{limitReached(".claude/skills/d2/to1/to0", "max_entries", 31)}),
			Entry("32 fits every entry", 32, 15, []doctor.Notice{}),
		)
	})

	When("a search behind a link would examine far more entries than max_entries allows (R3-M3)", func() {
		It("counts a folder's entries before it reads any of its links, and stops at the cut", func() {
			tree := fstest.MapFS{"docs": link("node_modules/a"), "node_modules/a/dep": link("../big")}
			for i := range 20000 {
				tree[fmt.Sprintf("node_modules/big/l%05d", i)] = link("../x")
			}
			reads := &atomic.Int64{}

			report := runListing(doctor.Input{FS: readLinkCountingFS{MapFS: tree, reads: reads}, Limits: doctor.Limits{MaxEntries: 10}})

			Expect(limitNotices(report)).To(Equal([]doctor.Notice{limitReached("docs", "max_entries", 10)}))
			Expect(reads.Load()).To(BeNumerically("<=", 10))
		})
	})

	When("the search behind links settles a cycle of three folders before it finds an agent file (R3-M6)", func() {
		It("settles every folder on the cycle as reaching it, so a later link into the cycle is followed", func() {
			tree := fstest.MapFS{
				".claude/skills/s1": link("../../node_modules/R"),
				"node_modules/R/m":  link("../A"), "node_modules/R/n": link("../B"),
				"node_modules/A/b": link("../B"), "node_modules/A/y": link("../Y"),
				"node_modules/B/c": link("../C"), "node_modules/C/a": link("../A"),
				"node_modules/Y/SKILL.md": {},
			}

			report := runListing(doctor.Input{FS: tree})

			Expect(report.Facts.AgentFiles).To(ContainElement(".claude/skills/s1/n/c/a/y/SKILL.md"))
		})
	})

	When("a copy goes round a cycle of three folders that the search settled from inside it (R4-L3)", func() {
		It("reports the link that closes the cycle where the copy meets it", func() {
			tree := fstest.MapFS{
				".claude/skills/s1": link("../../node_modules/R"),
				"node_modules/R/a1": link("../A"), "node_modules/R/m": link("../B"),
				"node_modules/A/b": link("../B"), "node_modules/A/z": link("../D"),
				"node_modules/B/c": link("../C"), "node_modules/C/a": link("../A"),
				"node_modules/D/SKILL.md": {},
			}

			report := runListing(doctor.Input{FS: tree})

			Expect(report.Notices).To(ContainElement(cycle(".claude/skills/s1/a1/b/c/a")))
			Expect(report.Facts.AgentFiles).To(ContainElement(".claude/skills/s1/a1/z/SKILL.md"))
		})
	})

	When("a later search reaches a folder an earlier one settled (R3-M6)", func() {
		It("uses the settled answer", func() {
			tree := fstest.MapFS{
				".claude/skills/s1": link("../../node_modules/R"),
				"node_modules/R/m":  link("../Y"), "node_modules/R/n": link("../X"),
				"node_modules/X/to": link("../Y"), "node_modules/Y/SKILL.md": {},
			}

			report := runListing(doctor.Input{FS: tree})

			Expect(report.Facts.AgentFiles).To(ConsistOf(".claude/skills/s1/m/SKILL.md", ".claude/skills/s1/n/to/SKILL.md"))
		})
	})

	When("one folder is reached through a link named for a skip pair's parent and through another (R3-M6)", func() {
		It("answers each separately, so the other link still finds the agent file the pair hides from the first", func() {
			tree := fstest.MapFS{
				"docs/v": link("../node_modules/R"), "node_modules/R/tests": link("../F"), "node_modules/R/w": link("../F"),
				"node_modules/F/fixtures/AGENTS.md": {},
			}

			report := runListing(doctor.Input{FS: tree})

			Expect(report.Facts.Files).To(Equal([]string{"docs/v/w/fixtures/AGENTS.md"}))
		})

		It("copies each with its own plan, so the pair skips fixtures under tests and nowhere else", func() {
			tree := fstest.MapFS{
				"docs/v": link("../node_modules/R"), "node_modules/R/tests": link("../F"), "node_modules/R/w": link("../F"),
				"node_modules/F/AGENTS.md": {}, "node_modules/F/fixtures/AGENTS.md": {},
			}

			report := runListing(doctor.Input{FS: tree})

			Expect(report.Facts.Files).To(Equal([]string{"docs/v/tests/AGENTS.md", "docs/v/w/AGENTS.md", "docs/v/w/fixtures/AGENTS.md"}))
		})
	})

	When("the search below a link descends into subfolders (R3-M6)", func() {
		It("works out each subfolder's own agent context, so a nested rule deep in the target is found", func() {
			tree := fstest.MapFS{"docs/v": link("../node_modules/R"), "node_modules/R/n": link("../F"), "node_modules/F/.claude/rules/x.md": {}}

			report := runListing(doctor.Input{FS: tree})

			Expect(report.Facts.AgentFiles).To(Equal([]string{"docs/v/n/.claude/rules/x.md"}))
		})

		It("applies a skip pair to a subfolder named for its parent, so it never lists the skipped child", func() {
			tree := fstest.MapFS{"docs/v": link("../node_modules/R"), "node_modules/R/n": link("../F"), "node_modules/F/tests/fixtures/AGENTS.md": {}}
			recorded := newHookedFS(tree, "", "", nil)

			report := runListing(doctor.Input{FS: recorded})

			Expect(report.Facts.Files).To(BeEmpty())
			Expect(recorded.listed).NotTo(HaveKey("node_modules/F/tests/fixtures"))
		})
	})

	When("a nested link's own name is skipped by a skip pair (R3-M6)", func() {
		It("does not follow it", func() {
			tree := fstest.MapFS{"docs/tests": link("../node_modules/R"), "node_modules/R/fixtures": link("../F"), "node_modules/F/AGENTS.md": {}}

			report := runListing(doctor.Input{FS: tree})

			Expect(report.Facts.Files).To(BeEmpty())
		})
	})

	When("a nested link leads to the root (R3-M6)", func() {
		It("reports a cycle and copies nothing below it", func() {
			tree := fstest.MapFS{".claude/skills/x": link("../../node_modules/p"), "node_modules/p/SKILL.md": {}, "node_modules/p/root": link("../..")}

			report := runListing(doctor.Input{FS: tree})

			Expect(report.Facts.Files).To(Equal([]string{".claude/skills/x/SKILL.md"}))
			Expect(report.Notices).To(ContainElement(cycle(".claude/skills/x/root")))
		})
	})

	When("a nested link's target, which the walk never listed, leaves a check undecided wherever it is copied (R3-M6)", func() {
		DescribeTable("follows it and reports what is undecided at the link's path",
			func(tree fs.FS, want doctor.Notice) {
				report := runListing(doctor.Input{FS: tree})

				Expect(report.Notices).To(ContainElement(want))
				Expect(report.Complete).To(BeFalse())
			},
			Entry("a folder whose name is not UTF-8",
				fstest.MapFS{"docs/v": link("../node_modules/R"), "node_modules/R/n": link("../B"), "node_modules/B/\xff/AGENTS.md": {}},
				nonUTF8Folder("docs/v/n")),
			Entry("a file whose name is not UTF-8 at an agent file's path",
				fstest.MapFS{".claude/skills/s": link("../../node_modules/R"), "node_modules/R/n": link("../B"), "node_modules/B/\xff.md": {}},
				nonUTF8Folder(".claude/skills/s/n")),
			Entry("a link whose text is empty",
				fstest.MapFS{"docs/v": link("../node_modules/R"), "node_modules/R/n": link("../B"), "node_modules/B/u": link("")},
				unresolved("docs/v/n/u", doctor.ReasonInvalid)),
			Entry("a listing that names an entry twice",
				repeatedNameAtFS{MapFS: fstest.MapFS{"docs/v": link("../node_modules/R"), "node_modules/R/n": link("../B"), "node_modules/B/x.md": {}}, at: "node_modules/B"},
				notice(doctor.NoticeUnreadableDirectory, "docs/v/n", true, reason(doctor.ReasonInvalid))),
		)
	})

	When("a path only looks like it lies below a catalog location (R3-M6)", func() {
		It("does not count it as an agent file", func() {
			report := runListing(doctor.Input{FS: treeOf(".codex-plugin/a.md", ".codex-pluginx/a.md")})

			Expect(report.Facts.AgentFiles).To(Equal([]string{".codex-plugin/a.md"}))
		})
	})

	When("a link's text is exactly 4096 bytes (R3-M6)", func() {
		It("resolves it", func() {
			text := strings.Repeat("d/../", 817) + "target.md"
			text = strings.Repeat("./", (4096-len(text))/2) + text
			Expect(len(text)).To(Equal(4096))
			tree := fstest.MapFS{"d/x.md": {}, "target.md": {}, "alias": link(text)}

			report := runListing(doctor.Input{FS: tree})

			Expect(report.Facts.Files).To(ContainElement("alias"))
		})
	})

	When("a link's text names a file as if it were a folder (R3-M6)", func() {
		DescribeTable("calls it dangling, as the kernel's ENOTDIR does",
			func(text string) {
				report := runListing(doctor.Input{FS: fstest.MapFS{"t.md": {}, "docs/alias": link("../" + text)}})

				expectNotices(report, dangling("docs/alias", doctor.ReasonNotExist))
			},
			Entry("a trailing slash", "t.md/"),
			Entry("a trailing '.'", "t.md/."),
		)
	})
})
