package linktarget_test

import (
	"github.com/lousy-agents/coach/cmd/noshow-scan/internal/linktarget"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("the text of a link on Windows", func() {
	const drive = "C:"

	DescribeTable("names where to start and what to walk",
		func(text, start string, segments []string) {
			got, ok := linktarget.Parse(text, drive, true)

			Expect(ok).To(BeTrue())
			Expect(got.Start).To(Equal(start))
			Expect(got.Segments).To(Equal(segments))
		},
		Entry("relative", `..\repo\a.md`, "", []string{"..", "repo", "a.md"}),
		Entry("relative with slashes", `docs/a.md`, "", []string{"docs", "a.md"}),
		Entry("absolute on the root's drive", `C:\repo\a.md`, `C:\`, []string{"repo", "a.md"}),
		Entry("the drive in another case", `c:/repo/a.md`, `C:\`, []string{"repo", "a.md"}),
		Entry("rooted with no drive", `\repo\a.md`, `C:\`, []string{"repo", "a.md"}),
	)

	DescribeTable("is not followed when looking at it could leave the machine or the drive",
		func(text string) {
			_, ok := linktarget.Parse(text, drive, true)

			Expect(ok).To(BeFalse())
		},
		Entry("a network share", `\\server\share\a.md`),
		Entry("a network share with slashes", `//server/share/a.md`),
		Entry("a device path", `\\?\C:\repo\a.md`),
		Entry("a UNC device path", `\\.\UNC\server\share`),
		Entry("an NT object path", `\??\C:\repo\a.md`),
		Entry("another drive", `D:\repo\a.md`),
		Entry("a path relative to a drive's own folder", `C:repo\a.md`),
		Entry("nothing", ``),
	)

	It("is not followed at all for a root on a network share", func() {
		_, ok := linktarget.Parse(`\repo\a.md`, `\\server\share`, true)

		Expect(ok).To(BeFalse())
	})
})

var _ = Describe("the text of a link elsewhere", func() {
	It("reads a backslash and a colon as parts of a name", func() {
		got, ok := linktarget.Parse(`/a\b/C:c`, "", false)

		Expect(ok).To(BeTrue())
		Expect(got.Start).To(Equal("/"))
		Expect(got.Segments).To(Equal([]string{`a\b`, "C:c"}))
	})
})
