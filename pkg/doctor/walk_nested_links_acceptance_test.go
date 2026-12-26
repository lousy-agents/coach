package doctor_test

import (
	"context"
	"fmt"
	"io/fs"
	"slices"
	"strings"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// notCheckedAll lists the check-failed placeholder each agent file gets until a check reads it.
func notCheckedAll(paths ...string) []doctor.Notice {
	notices := make([]doctor.Notice, 0, len(paths))
	for _, p := range paths {
		notices = append(notices, notChecked(p))
	}
	return notices
}

// kLinkFarm puts k links in .claude/skills to one folder that holds k links to a second folder, which holds file, or
// nothing when file is "": the worst case the consensus panel measured for links between linked folders (Q15).
func kLinkFarm(k int, file string) fstest.MapFS {
	tree := fstest.MapFS{"g": &fstest.MapFile{Mode: fs.ModeDir}}
	if file != "" {
		tree = fstest.MapFS{"g/" + file: &fstest.MapFile{}}
	}
	for i := range k {
		tree[fmt.Sprintf(".claude/skills/l%04d", i)] = link("../../f")
		tree[fmt.Sprintf("f/m%04d", i)] = link("../g")
	}
	return tree
}

// kDanglingFarm puts k links in .claude/skills to one folder that holds k dangling links.
func kDanglingFarm(k int) fstest.MapFS {
	tree := fstest.MapFS{}
	for i := range k {
		tree[fmt.Sprintf(".claude/skills/l%04d", i)] = link("../../f")
		tree[fmt.Sprintf("f/m%04d", i)] = link("../missing")
	}
	return tree
}

// agentLinkFarm is a farm of skill folders inside .claude/skills, each holding SKILL.md and a link to every other.
func agentLinkFarm(n int) fstest.MapFS {
	farm := siblingLinkFarm(n)
	tree := fstest.MapFS{}
	for name, file := range farm {
		tree[".claude/skills/"+strings.Replace(name, "a.md", "SKILL.md", 1)] = file
	}
	return tree
}

func limitNotices(report doctor.Report) []doctor.Notice {
	return slices.DeleteFunc(slices.Clone(report.Notices), func(n doctor.Notice) bool { return n.Code != doctor.NoticeLimitReached })
}

var _ = Describe("doctor.Run's walk through links between linked folders (consensus panel Q15)", func() {
	When("a linked folder holds a link to another folder where a harness loads agent files", func() {
		DescribeTable("follows the chain by copying and admits each agent file at every path a harness sees it, with no notice but the placeholders",
			func(tree fstest.MapFS, agentFiles []string) {
				report := runListing(doctor.Input{FS: tree})

				Expect(report.Facts.AgentFiles).To(Equal(agentFiles))
				expectNotices(report, notCheckedAll(agentFiles...)...)
			},
			Entry("a skill linked into .agents/skills, which .claude/skills links to",
				fstest.MapFS{".claude/skills": link("../.agents/skills"), ".agents/skills/shared": link("../../tools/skills/shared"), "tools/skills/shared/SKILL.md": {}},
				[]string{".agents/skills/shared/SKILL.md", ".claude/skills/shared/SKILL.md"}),
			Entry("a package's .claude linked to the root's, whose rules are linked from elsewhere",
				fstest.MapFS{"packages/a/.claude": link("../../.claude"), ".claude/rules": link("../shared-rules"), "shared-rules/x.md": {}},
				[]string{".claude/rules/x.md", "packages/a/.claude/rules/x.md"}),
			Entry("docs linked to lib, where a folder holding AGENTS.override.md is linked from vendor",
				fstest.MapFS{"docs": link("lib"), "lib/x": link("../vendor/x"), "vendor/x/AGENTS.override.md": {}},
				[]string{"docs/x/AGENTS.override.md", "lib/x/AGENTS.override.md", "vendor/x/AGENTS.override.md"}),
		)
	})

	When("no file below a nested link's target would be an agent file at the link's path", func() {
		It("does not follow it and gives no notice, because no check applies there", func() {
			report := runListing(doctor.Input{FS: siblingLinkFarm(3)})

			Expect(report.Facts.Files).To(Equal([]string{
				"d0/a.md", "d0/to1/a.md", "d0/to2/a.md", "d1/a.md", "d1/to0/a.md", "d1/to2/a.md",
				"d2/a.md", "d2/to0/a.md", "d2/to1/a.md",
			}))
			expectNotices(report)
		})
	})

	When("two links lead into one folder the walk skips", func() {
		It("copies it to both links' paths, including its subfolders, and reports what is in it once", func() {
			tree := fstest.MapFS{"node_modules/pkg/a.md": {}, "node_modules/pkg/sub/b.md": {}, "node_modules/pkg/p": {Mode: fs.ModeNamedPipe},
				"v1": link("node_modules/pkg"), "v2": link("node_modules/pkg")}

			report := runListing(doctor.Input{FS: tree})

			Expect(report.Facts.Files).To(Equal([]string{"v1/a.md", "v1/sub/b.md", "v2/a.md", "v2/sub/b.md"}))
			expectNotices(report, notice(doctor.NoticeSpecialFile, "v1/p", false, reason(doctor.ReasonNamedPipe)))
		})
	})

	When("directories link to each other and the FS lists them in reverse", func() {
		It("gives the same report", func() {
			Expect(runListing(doctor.Input{FS: reversedListingFS{siblingLinkFarm(8)}})).
				To(Equal(runListing(doctor.Input{FS: siblingLinkFarm(8)})))
			Expect(runListing(doctor.Input{FS: reversedListingFS{agentLinkFarm(5)}})).
				To(Equal(runListing(doctor.Input{FS: agentLinkFarm(5)})))
		})
	})

	When("a dangling link in a folder that many links in an agent location reach", func() {
		It("gives one notice for the link, at the first path in byte order, however many paths reach it", func() {
			tree := fstest.MapFS{".claude/skills/a": link("../../f"), ".claude/skills/b": link("../../f"), "f/x.md": link("gone.md")}

			report := runListing(doctor.Input{FS: tree})

			expectNotices(report, dangling("f/x.md", doctor.ReasonNotExist), unresolved(".claude/skills/a/x.md", doctor.ReasonNotExist))
		})
	})

	When("a chain of links leads back to a folder already on it", func() {
		It("gives one symlink-cycle for the link, at the first path in byte order, which does not mark the run incomplete", func() {
			tree := fstest.MapFS{".claude/skills": link("../s"), "s/a/SKILL.md": {}, "s/a/up": link("..")}

			report := runListing(doctor.Input{FS: tree})

			expectNotices(report, notice(doctor.NoticeSymlinkCycle, ".claude/skills/a/up", false, doctor.NoticeDetail{}),
				notChecked(".claude/skills/a/SKILL.md"))
		})
	})

	When("links in an agent location would copy more than max_entries allows", func() {
		It("stops at one limit-reached notice at a fixed path, whatever order the FS lists folders in", func() {
			limits := doctor.Limits{MaxEntries: 30}

			report := runListing(doctor.Input{FS: agentLinkFarm(4), Limits: limits})
			reversed := runListing(doctor.Input{FS: reversedListingFS{agentLinkFarm(4)}, Limits: limits})

			Expect(limitNotices(report)).To(HaveLen(1))
			Expect(report.Complete).To(BeFalse())
			Expect(reversed).To(Equal(report))
		})
	})

	When("the panel's worst-case layouts are scanned", func() {
		DescribeTable("keeps notices bounded by the entries, gives the same report for reversed listings, and does work that grows with the tree",
			func(tree func() fstest.MapFS, k int) {
				report, work, _ := runCost(newIndexedFS(tree()))
				reversed := runListing(doctor.Input{FS: reversedListingFS{tree()}})

				Expect(len(report.Notices)).To(BeNumerically("<=", 2*k+2))
				Expect(reversed).To(Equal(report))
				Expect(work).To(BeNumerically("<=", workPerEntry*treeSize(tree())))
			},
			Entry("1,000 links to a folder of 1,000 links to an empty folder",
				func() fstest.MapFS { return kLinkFarm(1000, "") }, 1000),
			Entry("2,500 links to a folder of 2,500 links to an empty folder",
				func() fstest.MapFS { return kLinkFarm(2500, "") }, 2500),
			Entry("2,500 links to a folder of 2,500 dangling links", func() fstest.MapFS { return kDanglingFarm(2500) }, 2500),
		)

		It("cuts a farm whose copies are agent files at max_entries, with one notice, after work that grows with that many entries", func() {
			count := &fsCalls{}
			report, work, err := doctor.RunCountingWork(context.Background(), doctor.Input{
				FS: countingFS{fsys: kLinkFarm(1000, "SKILL.md"), count: count}, ListFiles: true, Limits: doctor.Limits{MaxEntries: 5000},
			})

			Expect(err).NotTo(HaveOccurred())
			Expect(limitNotices(report)).To(HaveLen(1))
			Expect(report.Facts.FileCount).To(BeNumerically("<=", 5000))
			Expect(work).To(BeNumerically("<=", workPerEntry*5000))
		})
	})
})
