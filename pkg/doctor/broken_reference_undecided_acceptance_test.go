package doctor_test

import (
	"io/fs"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Broken references: a target the run cannot look at", func() {
	// The walk stops at a, so nothing but the reference makes the run look below it.
	DescribeTable("gets one notice that marks the run incomplete, and no finding",
		func(content, failing string, want doctor.Notice) {
			tree := fstest.MapFS{"CLAUDE.md": file(content), "a/b/x.md": file("")}
			fsys := failingPathsFS{tree: tree, failing: map[string]error{failing: fs.ErrPermission}}

			report := runOnce(doctor.Input{FS: fsys, Limits: doctor.Limits{MaxDepth: 1}})

			expectNoFindings(report)
			Expect(report.Notices).To(ConsistOf(limitReached("a/b", "max_depth", 1), want))
		},
		Entry("the target", "[a](a/b/x.md)", "lstat:a/b/x.md", notice(doctor.NoticeUnreadableFile, "a/b/x.md", true, reason(doctor.ReasonPermission))),
		Entry("a folder on the way", "[a](a/b/c/x.md)", "lstat:a/b/c", notice(doctor.NoticeUnreadableDirectory, "a/b/c", true, reason(doctor.ReasonPermission))),
		Entry("the target of several links, whose other readings name nothing anyone meant", "[a](a/b/x.md) [b](a/b/x.md#one) [c](a/b/x.md#two)",
			"lstat:a/b/x.md", notice(doctor.NoticeUnreadableFile, "a/b/x.md", true, reason(doctor.ReasonPermission))),
	)

	It("gives one notice, for the reading as an address, when no reading can be looked at", func() {
		fsys := failingPathsFS{tree: agentsTree("[a](docs/x.md#one)", fstest.MapFS{"docs/a.md": file("")}),
			failing: map[string]error{"lstat:docs/x.md": fs.ErrPermission, "lstat:docs/x.md#one": fs.ErrPermission}}

		Expect(runOnce(doctor.Input{FS: fsys}).Notices).To(
			ConsistOf(checkFailed("AGENTS.md"), notice(doctor.NoticeUnreadableFile, "docs/x.md", true, reason(doctor.ReasonPermission))))
	})

	It("gives a link on the way whose text cannot be read a notice where the walk, which does not go that deep, gives none", func() {
		fsys := failingPathsFS{tree: agentsTree("[a](a/b/l/a.md)", fstest.MapFS{"a/b/l": link("../../docs"), "docs/a.md": file("")}),
			failing: map[string]error{"readlink:a/b/l": fs.ErrPermission}}

		report := runOnce(doctor.Input{FS: fsys, Limits: doctor.Limits{MaxDepth: 1}})

		expectNoFindings(report)
		Expect(report.Notices).To(ContainElement(notice(doctor.NoticeSymlinkUnresolved, "a/b/l", true, reason(doctor.ReasonPermission))))
	})

	DescribeTable("leaves the run complete where an exclusion decides the target whether or not it is there",
		func(target string, more fstest.MapFS, failing string) {
			tree := fstest.MapFS{"CLAUDE.md": file("[a](" + target + ")\n")}
			for name, content := range more {
				tree[name] = content
			}
			asked := newImportRecordingFS(failingPathsFS{tree: tree, failing: map[string]error{failing: fs.ErrPermission}})

			report := runOnce(doctor.Input{FS: asked})

			expectNoFindings(report)
			Expect(report.Notices).To(BeEmpty())
			Expect(report.Complete).To(BeTrue())
			Expect(asked.calls(failing)).To(Equal(1), "the lookup that fails is made")
		},
		Entry("an ignored folder", "data/README.md", fstest.MapFS{".gitignore": file("data/\n"), "data/README.md": file("")}, "lstat:data/README.md"),
		Entry("a folder the walk skips", "node_modules/README.md", fstest.MapFS{"node_modules/README.md": file("")}, "lstat:node_modules/README.md"),
		Entry("a submodule", "vendor/lib/README.md", fstest.MapFS{".gitmodules": file("[submodule \"x\"]\npath = vendor/lib\n"), "vendor/lib/a.md": file("")}, "lstat:vendor/lib/README.md"),
	)

	It("leaves the run complete for an ignored link over an FS that cannot read links", func() {
		tree := fstest.MapFS{"CLAUDE.md": file("[a](data/x.md)\n"), ".gitignore": file("data\n"), "data": link("other")}

		report := runOnce(doctor.Input{FS: linklessFS{fsys: tree}})

		expectNoFindings(report)
		Expect(report.Complete).To(BeTrue())
	})

	DescribeTable("gives no finding when the file that could excuse it cannot be used, since the rule cannot decide",
		func(target string, more fstest.MapFS, failing map[string]error, limits doctor.Limits, want doctor.Notice) {
			report := runOnce(doctor.Input{FS: failingPathsFS{tree: agentsTree("[a]("+target+")\n", more), failing: failing}, Limits: limits})

			expectNoFindings(report)
			Expect(report.Notices).To(ContainElement(want))
			Expect(report.Complete).To(BeFalse())
		},
		Entry("an unreadable .gitmodules", "gone.md", fstest.MapFS{".gitmodules": file("")}, map[string]error{"open:.gitmodules": fs.ErrPermission},
			doctor.Limits{}, notice(doctor.NoticeUnreadableFile, ".gitmodules", true, reason(doctor.ReasonPermission))),
		Entry("a .gitmodules the run cannot look at", "gone.md", nil, map[string]error{"lstat:.gitmodules": fs.ErrPermission},
			doctor.Limits{}, notice(doctor.NoticeUnreadableFile, ".gitmodules", true, reason(doctor.ReasonPermission))),
		Entry("a .gitmodules larger than max_file_bytes", "gone.md", fstest.MapFS{".gitmodules": file("# a comment longer than the limit\n")}, nil,
			doctor.Limits{MaxFileBytes: 20}, limitReached(".gitmodules", "max_file_bytes", 20)),
		Entry("an unreadable .gitignore above it", "gone.md", fstest.MapFS{".gitignore": file("x\n")}, map[string]error{"open:.gitignore": fs.ErrPermission},
			doctor.Limits{}, notice(doctor.NoticeUnreadableFile, ".gitignore", true, reason(doctor.ReasonPermission))),
		Entry("an unreadable .gitignore two folders above it", "docs/gone.md", fstest.MapFS{".gitignore": file("x\n"), "docs/a.md": file("")}, map[string]error{"open:.gitignore": fs.ErrPermission},
			doctor.Limits{}, notice(doctor.NoticeUnreadableFile, ".gitignore", true, reason(doctor.ReasonPermission))),
		Entry("an unreadable .gitignore deeper than the walk goes", "a/b/gone.md", fstest.MapFS{"a/b/.gitignore": file("x\n")}, map[string]error{"open:a/b/.gitignore": fs.ErrPermission},
			doctor.Limits{MaxDepth: 1}, notice(doctor.NoticeUnreadableFile, "a/b/.gitignore", true, reason(doctor.ReasonPermission))),
		Entry("a .gitignore the run cannot look at, deeper than the walk goes", "a/b/gone.md", fstest.MapFS{"a/b/.gitignore": file("x\n")}, map[string]error{"lstat:a/b/.gitignore": fs.ErrPermission},
			doctor.Limits{MaxDepth: 1}, notice(doctor.NoticeUnreadableFile, "a/b/.gitignore", true, reason(doctor.ReasonPermission))),
	)

	It("finds a missing target over an FS that cannot read links, from its folder's listing", func() {
		report := runOnce(doctor.Input{FS: linklessFS{fsys: agentsTree("[a](docs/a.md) [b](docs/gone.md)\n", fstest.MapFS{"docs/a.md": file("")})}})

		Expect(subjectsOf(report, brokenReference)).To(Equal([]string{"docs/gone.md"}))
	})
})
