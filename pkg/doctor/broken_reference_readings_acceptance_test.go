package doctor_test

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Broken references: another way to read a missing target, which can only find it (panel round 18)", func() {
	DescribeTable("finds docs/a.md",
		func(target string) {
			Expect(brokenIn(agentsTree("[a]("+target+")\n", fstest.MapFS{"docs/a.md": file("")}))).To(BeEmpty())
			Expect(brokenIn(agentsTree("[a]("+target+")\n", nil))).To(Equal([]string{target}))
		},
		Entry("a line number at its end (Q3)", "docs/a.md:12"),
		Entry("a line and a column", "docs/a.md:12:3"),
		Entry("a line number before a fragment", "docs/a.md:12#x"),
		Entry(".. after a folder that is not there (Q4)", "nope/../docs/a.md"),
		Entry(".. after a file", "AGENTS.md/../docs/a.md"),
		Entry("both", "nope/../docs/a.md:12"),
	)

	DescribeTable("does not find docs/a.md",
		func(target string) {
			Expect(brokenIn(agentsTree("[a]("+target+")\n", fstest.MapFS{"docs/a.md": file("")}))).To(Equal([]string{target}))
		},
		Entry("text after the colon that is no number", "docs/a.md:x"),
		Entry("a colon with nothing after it", "docs/a.md:"),
		Entry("three numbers", "docs/a.md:1:2:3"),
		Entry("a number after another character", "docs/a.md-12"),
	)

	It("reads a target that is only a number after a colon as a name", func() {
		Expect(brokenIn(agentsTree("[a](:12)", nil))).To(Equal([]string{":12"}))
	})

	It("finds a file whose own name ends in a number after a colon", func() {
		Expect(brokenIn(agentsTree("[a](docs/a:12)", fstest.MapFS{"docs/a:12": file("")}))).To(BeEmpty())
	})

	It("finds a file whose name holds a # when a line number follows it", func() {
		Expect(brokenIn(agentsTree("[a](c#.md:12)", fstest.MapFS{"c#.md": file("")}))).To(BeEmpty())
	})

	It("reports a target whose .. leaves the tree as text as outside, not broken", func() {
		fsys := newImportRecordingFS(agentsTree("[a](shared/../../gone.md)\n", fstest.MapFS{"shared": link("a/b"), "a/b/x.md": file("")}))

		expectNoFindings(runOnce(doctor.Input{FS: fsys}))

		Expect(fsys.touched("..")).To(BeFalse())
	})

	DescribeTable("a file reached through a link has its targets tried from the link's folder too (Q9)",
		func(target string, broken bool) {
			tree := fstest.MapFS{
				"docs/ai/memory.md": file("[a](" + target + ")\n"), "sub/CLAUDE.md": link("../docs/ai/memory.md"),
				"sub/beside-link.md": file(""), "docs/ai/beside-file.md": file(""), "docs/above.md": file(""),
			}
			want := []string{}
			if broken {
				want = append(want, target)
			}

			Expect(brokenIn(tree)).To(Equal(want))
		},
		Entry("beside the file", "beside-file.md", false),
		Entry("beside the link", "beside-link.md", false),
		Entry("beside the link, by an address", "beside%2Dlink.md:4", false),
		Entry("beside neither", "gone.md", true),
		Entry("above the file", "../above.md", false),
		Entry("above neither", "../gone.md", true),
		Entry("above the root from the link's folder, which cannot be looked at", "../../gone.md", false),
		Entry("a fragment", "#x", false),
	)

	It("reads a name longer than 255 characters, which no common file system holds, as missing without asking the FS", func() {
		long := strings.Repeat("a", 256)
		fsys := newImportRecordingFS(agentsTree("[a]("+long+") [b](docs/"+strings.Repeat("é", 255)+")\n", fstest.MapFS{"docs/a.md": file("")}))

		report := runOnce(doctor.Input{FS: fsys})

		Expect(subjectsOf(report, brokenReference)).To(HaveLen(2))
		Expect(fsys.calls("lstat:" + long)).To(BeZero())
		Expect(fsys.calls("lstat:docs/" + strings.Repeat("é", 255))).NotTo(BeZero())
	})

	It("asks the FS about no folder with such a name either (review round 2, R2-L6)", func() {
		long := strings.Repeat("a", 256)
		fsys := newImportRecordingFS(agentsTree("[a](docs/"+long+"/x.md)\n", fstest.MapFS{"docs/a.md": file("")}))

		Expect(subjectsOf(runOnce(doctor.Input{FS: fsys}), brokenReference)).To(HaveLen(1))

		Expect(fsys.touched(long)).To(BeFalse())
	})

	DescribeTable("reads a name the FS refuses as too long as missing (panel round 19, Q5)",
		func(err error, name string, broken bool, reasons ...doctor.NoticeReason) {
			notices := []doctor.Notice{}
			for _, why := range reasons {
				notices = append(notices, notice(doctor.NoticeUnreadableFile, "docs/"+name, true, reason(why)))
			}
			failing := map[string]error{"lstat:docs/" + name: err}
			fsys := failingPathsFS{tree: fstest.MapFS{"CLAUDE.md": file("[a](docs/" + name + ")\n"), "docs/a.md": file("")}, failing: failing}

			report := runOnce(doctor.Input{FS: fsys})

			Expect(findingsOf(report, brokenReference)).To(HaveLen(map[bool]int{true: 1}[broken]))
			Expect(report.Notices).To(Equal(notices))
		},
		Entry("ENAMETOOLONG", syscall.ENAMETOOLONG, strings.Repeat("字", 84)+"a.md", true),
		Entry("ENAMETOOLONG inside another error", fmt.Errorf("looking: %w", syscall.ENAMETOOLONG), strings.Repeat("字", 100), true),
		Entry("permission, for a name as long", fs.ErrPermission, strings.Repeat("字", 100), false, doctor.ReasonPermission),
		Entry("any other error, for a name of 255 bytes, which is not too long", errors.New("disk"), strings.Repeat("字", 83)+"ab.mdx", false, doctor.ReasonOther),
	)

	It("does so when a symbolic link leads to such a name too (review round 3, R3-L6)", func() {
		name := strings.Repeat("字", 100)
		fsys := failingPathsFS{tree: agentsTree("[a]("+name+")\n", fstest.MapFS{"l": link(name)}), failing: map[string]error{"lstat:" + name: syscall.ENAMETOOLONG}}

		report := runOnce(doctor.Input{FS: fsys})

		Expect(subjectsOf(report, brokenReference)).To(Equal([]string{name}))
	})

	It("reads a folder the FS refuses as too long as missing", func() {
		folder := "docs/" + strings.Repeat("字", 100)
		fsys := failingPathsFS{tree: fstest.MapFS{"CLAUDE.md": file("[a](" + folder + "/x.md)\n"), "docs/a.md": file("")},
			failing: map[string]error{"lstat:" + folder: syscall.ENAMETOOLONG}}

		report := runOnce(doctor.Input{FS: fsys})

		Expect(subjectsOf(report, brokenReference)).To(Equal([]string{folder + "/x.md"}))
		Expect(report.Complete).To(BeTrue())
	})

	It("reads such a name as missing on this machine's disk too, whatever its file system says of it", func() {
		dir := GinkgoT().TempDir()
		target := strings.Repeat("字", 100) + ".md"
		Expect(os.WriteFile(filepath.Join(dir, "CLAUDE.md"), []byte("[a]("+target+")\n"), 0o600)).To(Succeed())

		report := runOnce(doctor.Input{FS: osfsAt(dir)})

		Expect(subjectsOf(report, brokenReference)).To(Equal([]string{target}))
		Expect(report.Complete).To(BeTrue())
	})

	DescribeTable("reads a target more than 256 folders deep, where no lookup goes, as missing (review round 2, R2-L8)",
		func(depth int, ignored bool) {
			target := strings.Repeat("a/", depth) + "out.gen"
			tree := agentsTree("[a]("+target+")\n", fstest.MapFS{".gitignore": file("*.gen\n")})
			want := []string{target}
			if ignored {
				want = nil
			}

			Expect(subjectsOf(runOnce(doctor.Input{FS: tree}), brokenReference)).To(HaveLen(len(want)))
		},
		Entry("at 256, where an ignore rule still counts", 256, true),
		Entry("at 257", 257, false),
	)

	It("costs a bounded amount of work for a target of a thousand folders", func() {
		var content strings.Builder
		for i := range 4 {
			fmt.Fprintf(&content, "[a](%d/%sgone.md)\n", i, strings.Repeat("a/", 1000))
		}
		tree := agentsTree(content.String(), fstest.MapFS{".gitignore": file("**/b/**/c\n**/d/**/e\n")})

		_, steps, err := doctor.RunCountingWork(GinkgoT().Context(), doctor.Input{FS: tree})

		Expect(err).NotTo(HaveOccurred())
		Expect(steps).To(BeNumerically("<", 1_000))
	})

	DescribeTable("a slash at a target's end names a folder (panel round 19, Q10)",
		func(target string, broken bool) {
			tree := agentsTree("[a]("+target+")\n", fstest.MapFS{"docs/a.md": file("")})
			want := []string{}
			if broken {
				want = append(want, target)
			}

			Expect(brokenIn(tree)).To(Equal(want))
		},
		Entry("a file's name", "docs/a.md/", true),
		Entry("a path below a file", "docs/a.md/x.md", true),
		Entry("a folder's name", "docs/", false),
	)
})
