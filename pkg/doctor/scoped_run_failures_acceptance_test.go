package doctor_test

import (
	"io/fs"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// refusing returns tree with every access refused that failing names, as "op:path".
func refusing(tree fstest.MapFS, failing ...string) fs.FS {
	refused := map[string]error{}
	for _, name := range failing {
		refused[name] = fs.ErrPermission
	}
	return failingPathsFS{tree: tree, failing: refused}
}

var _ = Describe("A scoped run that cannot read what it needs (Story 11)", func() {
	const broken = "@gone.md\n"

	DescribeTable("says so at the path, and is incomplete rather than clean", func(tree fs.FS, path string, want doctor.Notice) {
		report := scopedTo(tree, path)

		Expect(report.Notices).To(ContainElement(want))
		Expect(report.Complete).To(BeFalse())
	},
		Entry("the named file", refusing(fstest.MapFS{"CLAUDE.md": file(broken)}, "open:CLAUDE.md"), "CLAUDE.md",
			notice(doctor.NoticeUnreadableFile, "CLAUDE.md", true, reason(doctor.ReasonPermission))),
		Entry("a .gitignore above it", refusing(fstest.MapFS{"a/.gitignore": gitignore("x"), "a/b/CLAUDE.md": file(broken)}, "open:a/.gitignore"), "a/b/CLAUDE.md",
			notice(doctor.NoticeUnreadableFile, "a/.gitignore", true, reason(doctor.ReasonPermission))),
		Entry("what a folder above it is", refusing(fstest.MapFS{"a/CLAUDE.md": file(broken)}, "lstat:a"), "a/CLAUDE.md",
			notice(doctor.NoticeUnreadableDirectory, "a", true, reason(doctor.ReasonPermission))),
		Entry("where a link on the way leads", refusing(fstest.MapFS{"a": link("b"), "b/CLAUDE.md": file(broken)}, "readlink:a"), "a/CLAUDE.md",
			notice(doctor.NoticeSymlinkUnresolved, "a", true, reason(doctor.ReasonPermission))),
		Entry("the rules that Claude Code goes through before it", refusing(fstest.MapFS{
			"CLAUDE.local.md": file(broken), ".claude/rules/r.md": file("r"),
		}, "readdir:.claude/rules"), "CLAUDE.local.md", notice(doctor.NoticeUnreadableDirectory, ".claude/rules", true, reason(doctor.ReasonPermission))),
		Entry("the folder of a named command", refusing(fstest.MapFS{".claude/commands/c.md": file("x")}, "readdir:.claude/commands"), ".claude/commands/c.md",
			notice(doctor.NoticeUnreadableDirectory, ".claude/commands", true, reason(doctor.ReasonPermission))),
	)

	It("names the rule on unread imports for a page whose import cannot be read", func() {
		tree := refusing(fstest.MapFS{"docs/a.md": file("@b.md\n"), "docs/b.md": file("")}, "open:docs/b.md")

		report := scopedTo(tree, "docs/a.md")

		Expect(report.Notices).To(ContainElement(HaveField("Detail.RuleIDs", ContainElement("doctor/unread-claude-import"))))
	})

	It("is incomplete where max_edges cuts the load order short", func() {
		tree := fstest.MapFS{"CLAUDE.md": file("@a.md @b.md\n"), "CLAUDE.local.md": file("@gone.md\n"), "a.md": file(""), "b.md": file("")}

		report := runOnce(doctor.Input{FS: tree, Paths: []string{"CLAUDE.local.md"}, Limits: doctor.Limits{MaxEdges: 2}})

		expectNotices(report, notice(doctor.NoticeLimitReached, "CLAUDE.md", true, doctor.NoticeDetail{Limit: "max_edges", Value: 2}))
	})

	It("leaves open what a load order that max_edges cut short would decide", func() {
		tree := fstest.MapFS{"CLAUDE.md": file("@docs/a.md @b.md\n"), "docs/a.md": file("@gone.md\n"), "b.md": file("")}

		report := runOnce(doctor.Input{FS: tree, Paths: []string{"docs/a.md"}, Limits: doctor.Limits{MaxEdges: 2}})

		Expect(report.Findings).To(BeEmpty())
		Expect(report.Complete).To(BeFalse())
		Expect(report.Notices).To(ContainElement(undecided("docs/a.md", "load_status", malformed, "doctor/too-deep-claude-import")))
	})

	DescribeTable("reports what is neither a file nor a folder as the walk does", func(mode fs.FileMode, want doctor.NoticeReason) {
		tree := fstest.MapFS{"CLAUDE.md": {Mode: mode}, "AGENTS.md": link("CLAUDE.md"), "a.txt": {Mode: mode}}

		for _, path := range []string{"CLAUDE.md", "AGENTS.md"} {
			expectNotices(scopedTo(tree, path), notice(doctor.NoticeUnreadableFile, path, true, reason(doctor.ReasonNotRegular)))
		}
		expectNotices(scopedTo(tree, "a.txt"), notice(doctor.NoticeSpecialFile, "a.txt", false, reason(want)))
	},
		Entry("a pipe", fs.ModeNamedPipe, doctor.ReasonNamedPipe),
		Entry("a socket", fs.ModeSocket, doctor.ReasonSocket),
	)

	It("says that it cannot follow a link where the file system tells it no more than that one is there", func() {
		tree := allButLinksFS{fsys: fstest.MapFS{"CLAUDE.md": link("AGENTS.md"), "AGENTS.md": file(broken)}}

		report := scopedTo(tree, "CLAUDE.md")

		expectNotices(report, notice(doctor.NoticeSymlinkUnresolved, "CLAUDE.md", true, reason(doctor.ReasonNoLinkFacts)))
	})
})
