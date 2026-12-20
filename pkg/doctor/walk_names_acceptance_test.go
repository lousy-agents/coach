package doctor_test

import (
	"strings"
	"testing/fstest"
	"unicode/utf8"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func notUTF8(path string, count int) doctor.Notice {
	return notice(doctor.NoticeNameNotUTF8, path, false, doctor.NoticeDetail{Count: count})
}

func nonUTF8Folder(path string) doctor.Notice {
	return notice(doctor.NoticeUnreadableDirectory, path, true, reason(doctor.ReasonNonUTF8Name))
}

var _ = Describe("doctor.Run's walk over names that are not valid UTF-8", func() {
	When("a directory holds files whose names differ only in bytes that are not UTF-8", func() {
		It("admits neither, and names the directory once in a name-not-utf8 notice with their count, which leaves the run complete", func() {
			tree := fstest.MapFS{"docs/ok.md": &fstest.MapFile{}, "docs/a\xff.md": &fstest.MapFile{}, "docs/a\xfe.md": &fstest.MapFile{}}

			report := runListing(doctor.Input{FS: tree})

			Expect(report.Facts.Files).To(Equal([]string{"docs/ok.md"}))
			Expect(report.Facts.FileCount).To(Equal(1))
			expectNotices(report, notUTF8("docs", 2))
			Expect(report.Complete).To(BeTrue())
		})

		It("writes a report that is valid UTF-8 with no replacement character in any path (AC-5.1, DR-5)", func() {
			tree := fstest.MapFS{"docs/a\xff.md": &fstest.MapFile{}, "docs/a\xfe.md": &fstest.MapFile{}, "x\xff": link("docs")}

			body := reportJSON(runListing(doctor.Input{FS: tree}))

			Expect(utf8.Valid(body)).To(BeTrue())
			Expect(strings.Contains(string(body), "\uFFFD")).To(BeFalse())
		})
	})

	When("such a name is a directory, or matches an agent file's path", func() {
		DescribeTable("names the listing directory in an unreadable-directory notice with reason non_utf8_name, which marks the run incomplete",
			func(tree fstest.MapFS, want doctor.Notice) {
				report := runListing(doctor.Input{FS: tree})

				expectNotices(report, want)
				Expect(report.Complete).To(BeFalse())
				Expect(report.Facts.AgentFiles).To(BeEmpty())
			},
			Entry("a directory that could hold an AGENTS.md", fstest.MapFS{"\xff/AGENTS.md": &fstest.MapFile{}}, nonUTF8Folder(".")),
			Entry("a Claude rules file", fstest.MapFS{".claude/rules/\xff.md": &fstest.MapFile{}}, nonUTF8Folder(".claude/rules")),
			Entry("a Copilot scoped instruction file", fstest.MapFS{".github/instructions/\xff.instructions.md": &fstest.MapFile{}},
				nonUTF8Folder(".github/instructions")),
		)
	})

	When("such names fill the entry limit", func() {
		It("counts them toward max_entries", func() {
			tree := fstest.MapFS{"a\xff.md": &fstest.MapFile{}, "b\xff.md": &fstest.MapFile{}, "c.md": &fstest.MapFile{}}

			report := runListing(doctor.Input{FS: tree, Limits: doctor.Limits{MaxEntries: 2}})

			Expect(report.Facts.Files).To(BeEmpty())
			Expect(report.Notices).To(ContainElements(limitReached(".", "max_entries", 2), notUTF8(".", 2)))
		})
	})
})
