package noshow_test

import (
	"os"
	"path/filepath"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/noshow"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("What one checkout lacks and another of the same commit may have (consensus panel round 32, Q1)", func() {
	It("warns in the clone that git makes, and blocks once the submodule is checked out without the file", func() {
		isolateHome()
		tree := fstest.MapFS{
			"CLAUDE.md": file("@vendor/shared/style.md\n"), "AGENTS.md": link("vendor/shared/AGENTS.md"),
			".gitmodules": file(sharedModule + "\turl = https://example.com/shared.git\n"),
		}
		checkout := newScriptedRepo().commit(tree, "vendor/shared").checkout(false, "clone")
		blockingIn := func() map[string]bool {
			report := runOnce(noshow.Input{FS: osfsAt(checkout)})
			Expect(report.Complete).To(BeTrue())
			blocking := map[string]bool{}
			for _, finding := range report.Findings {
				blocking[finding.RuleID] = finding.Blocking
			}
			return blocking
		}

		Expect(blockingIn()).To(Equal(map[string]bool{malformedImport: false, danglingAgentLink: false}))

		Expect(os.WriteFile(filepath.Join(checkout, "vendor", "shared", ".git"), []byte("gitdir: elsewhere\n"), 0o644)).To(Succeed())

		Expect(blockingIn()).To(Equal(map[string]bool{malformedImport: true, danglingAgentLink: true}))
	})

	DescribeTable("blocks, and leaves the run incomplete, where the submodule's folder does not tell", func(at string, unreadable, malformed bool) {
		tree := fstest.MapFS{"CLAUDE.md": file("@" + at + "/a.md\n"), ".gitmodules": file("[submodule \"x\"]\n\tpath = " + at + "\n"), at: emptyFolder}
		fsys := brokenListingFS{MapFS: tree, unreadable: map[string]bool{at: unreadable}, malformed: map[string]bool{at: malformed}}

		report := runOnce(noshow.Input{FS: fsys})

		Expect(report.Findings).To(HaveLen(1))
		Expect(verdictOf(report.Findings[0])).To(Equal(blocks))
		Expect(report.Complete).To(BeFalse())
		Expect(report.Notices).To(HaveLen(1))
		Expect([]any{report.Notices[0].Code, report.Notices[0].Path}).To(Equal([]any{noshow.NoticeUnreadableDirectory, at}))
	},
		Entry("since it cannot be listed", "shared", true, false),
		Entry("since it cannot be listed, where the walk does not enter it", "node_modules/shared", true, false),
		Entry("since its listing is not one", "shared", false, true),
	)

	DescribeTable("goes by the caller's matcher for a link", func(matcher noshow.IgnoreMatcher, want verdict) {
		report := runOnce(noshow.Input{FS: fstest.MapFS{"CLAUDE.md": link("mine.md")}, Ignore: noshow.IgnoreInput{Matcher: matcher}})

		Expect(report.Findings).To(HaveLen(1))
		Expect(verdictOf(report.Findings[0])).To(Equal(want))
	},
		Entry("that it matches", fileMatcher("CLAUDE.md"), warnsLink),
		Entry("whose target it matches", fileMatcher("mine.md"), warnsLink),
		Entry("that it matches as a folder alone", folderMatcher("CLAUDE.md"), blocksLink),
		Entry("that it does not match", fileMatcher("other.md"), blocksLink),
	)

	It("warns also after a limit stopped the walk", func() {
		tree := fstest.MapFS{"CLAUDE.md": link("mine.md"), ".gitignore": file("mine.md\n"), "z/a": file(""), "z/b": file("")}

		report := runOnce(noshow.Input{FS: tree, Limits: noshow.Limits{MaxEntries: 3}})

		Expect(report.Complete).To(BeFalse())
		Expect(report.Findings).To(HaveLen(1))
		Expect(verdictOf(report.Findings[0])).To(Equal(warnsLink))
	})
})
