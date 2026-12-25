package doctor_test

import (
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Broken references: a target under a directory .gitmodules names, which a clone leaves empty", func() {
	modules := "[submodule \"vendor/lib\"]\n\tpath = vendor/lib\n\turl = https://example.com/lib.git\n" +
		"; a comment\n[submodule \"b\"] # another\n\tPATH = \"third party/b\" # why\n[submodule \"c\"]\n\tpath = \"odd;1 \"\n" +
		"[submodule \"d\"]\n\tpath = we\\\\ird\n[other]\n\tpath = docs\n"

	DescribeTable("gives no finding",
		func(target string) {
			expectNoFindings(runOnce(doctor.Input{FS: agentsTree("[a]("+target+")\n", fstest.MapFS{".gitmodules": file(modules)})}))
		},
		Entry("a file below it", "vendor/lib/README.md"),
		Entry("the directory itself", "vendor/lib"),
		Entry("a quoted path with a ; and a space at its end", "<odd;1 /x.md>"),
		Entry("a path with an escaped backslash", `we\ird/x.md`),
		Entry("a quoted path that holds a space", "<third party/b/README.md>"),
	)

	DescribeTable("still gives one elsewhere",
		func(target string) {
			Expect(brokenIn(agentsTree("[a]("+target+")\n", fstest.MapFS{".gitmodules": file(modules)}))).To(Equal([]string{target}))
		},
		Entry("a name that only starts the same", "vendor/library/README.md"),
		Entry("the folder above it", "vendor/README.md"),
		Entry("a path that another section names", "docs/gone.md"),
	)

	DescribeTable("each form git reads a path in gives no finding",
		func(content, target string) {
			expectNoFindings(runOnce(doctor.Input{FS: agentsTree("[a](<"+target+">)\n", fstest.MapFS{".gitmodules": file(content)})}))
		},
		Entry("on the section's own line", "[submodule \"x\"] path = sub\n", "sub/a.md"),
		Entry("in the old section form", "[submodule.x]\n\tpath = sub\n", "sub/a.md"),
		Entry("with no space around =", "[submodule \"x\"]\npath=sub\n", "sub/a.md"),
		Entry("over two lines", "[submodule \"x\"]\n\tpath = su\\\nb\n", "sub/a.md"),
		Entry("over two lines, CRLF", "[submodule \"x\"]\r\n\tpath = su\\\r\nb\r\n", "sub/a.md"),
		Entry("with a tab escaped", "[submodule \"x\"]\n\tpath = s\\tub\n", "s\tub/a.md"),
		Entry("with a quote in it", "[submodule \"x\"]\n\tpath = s\\\"ub\n", "s\"ub/a.md"),
		Entry("with a ] in the section's name, and its path on the same line", "[submodule \"a]b\"] path = sub\n", "sub/a.md"),
		Entry("with an escaped quote and a ] in the section's name", "[submodule \"a\\\"]b\"] path = sub\n", "sub/a.md"),
		Entry("in a section written with a capital", "[Submodule \"x\"]\n\tpath = sub\n", "sub/a.md"),
		Entry("with spaces that start a line the value goes on in", "[submodule \"x\"]\n\tpath = \\\n\t\tsub\n", "sub/a.md"),
		Entry("the same, over three lines and after quotes that hold nothing", "[submodule \"x\"]\n\tpath = \\\n \\\n \"\" sub\n", "sub/a.md"),
		Entry("with spaces inside quotes at its start", "[submodule \"x\"]\n\tpath = \" sub\"\n", " sub/a.md"),
		Entry("after a tab in its section's line", "[submodule\t\"x\"]\n\tpath = sub\n", "sub/a.md"),
		Entry("with a tab at its end", "[submodule \"x\"]\n\tpath = sub\t\n", "sub/a.md"),
		Entry("with an escape at its end", "[submodule \"x\"]\n\tpath = sub\\\"\n", "sub\"/a.md"),
		Entry("before a ; comment", "[submodule \"x\"]\n\tpath = sub ; why\n", "sub/a.md"),
		Entry("after two sections on one line", "[a] [submodule \"x\"] path = sub\n", "sub/a.md"),
		Entry("with a space around the section", "  [submodule \"x\"]  \n  path  =  sub\n", "sub/a.md"),
		Entry("after a key with no value", "[submodule \"x\"]\nactive\npath = sub\n", "sub/a.md"),
		Entry("after an empty value", "[submodule \"x\"]\nbranch =\npath = sub\n", "sub/a.md"),
		Entry("after a section that never closes", "[a\n[submodule \"x\"]\npath = sub\n", "sub/a.md"),
		Entry("at the end of the file, with no line end", "[submodule \"x\"]\npath = sub", "sub/a.md"),
		Entry("after a # comment that ends in a backslash", "[submodule \"x\"]\n# a = b\\\n\tpath = sub\n", "sub/a.md"),
		Entry("after a ; comment that ends in a backslash", "[submodule \"x\"]\n; a = b\\\n\tpath = sub\n", "sub/a.md"),
		Entry("after a BOM", "\uFEFF[submodule \"x\"]\n\tpath = sub\n", "sub/a.md"),
		Entry("with a slash at its end", "[submodule \"x\"]\n\tpath = sub/\n", "sub/a.md"),
		Entry("where only the reading as an address is in it", "[submodule \"x\"]\n\tpath = vendor/lib\n", "vendor/lib#x"),
		Entry("where only the reading as written is in it", "[submodule \"x\"]\n\tpath = \"c#\"\n", "c#/a.md"),
	)

	DescribeTable("each line that names no submodule's path leaves a finding",
		func(content string) {
			Expect(brokenIn(agentsTree("[a](sub/a.md)\n", fstest.MapFS{".gitmodules": file(content)}))).To(Equal([]string{"sub/a.md"}))
		},
		Entry("a commented path", "[submodule \"x\"]\n# path = sub\n"),
		Entry("a commented section", "; [submodule \"x\"]\npath = sub\n"),
		Entry("another key", "[submodule \"x\"]\nurl = sub\npathspec = sub\n"),
		Entry("a section whose name only starts with it", "[submodules \"x\"]\npath = sub\n"),
		Entry("a key with no value", "[submodule \"x\"]\npath\nsub\n"),
		Entry("no section", "path = sub\n"),
		Entry("a section after it that never closes", "[submodule \"x\"]\n[core\npath = sub\n"),
		Entry("another section after it on the line", "[submodule \"x\"] [other] path = sub\n"),
		Entry("a comment after the section", "[submodule \"x\"] # path = sub\n"),
		Entry("a section that never closes", "[submodule \"x\"\npath = sub\n"),
	)

	It("applies nothing from a .gitmodules that is a symbolic link, which git refuses to follow, and says so", func() {
		tree := agentsTree("[a](vendor/lib/x.md)\n", fstest.MapFS{".gitmodules": link("modules"), "modules": file(modules)})

		report := runOnce(doctor.Input{FS: tree})

		Expect(subjectsOf(report, brokenReference)).To(Equal([]string{"vendor/lib/x.md"}))
		Expect(report.Notices).To(ConsistOf(checkFailed("AGENTS.md"), notice(doctor.NoticeIgnoreFileNotApplied, ".gitmodules", false, reason(doctor.ReasonSymlink))))
	})

	It("reads a .gitmodules of exactly max_file_bytes", func() {
		content := "[submodule \"x\"]\npath = sub\n"
		tree := fstest.MapFS{"CLAUDE.md": file("[a](sub/a.md)\n"), ".gitmodules": file(content)}

		report := runOnce(doctor.Input{FS: tree, Limits: doctor.Limits{MaxFileBytes: int64(len(content))}})

		expectNoFindings(report)
		Expect(report.Complete).To(BeTrue())
	})

	It("applies nothing from a folder of that name, as git does", func() {
		tree := fstest.MapFS{"CLAUDE.md": file("[a](sub/a.md)\n"), ".gitmodules/x.md": file("")}

		report := runOnce(doctor.Input{FS: tree})

		Expect(subjectsOf(report, brokenReference)).To(Equal([]string{"sub/a.md"}))
		Expect(report.Complete).To(BeTrue())
	})

	It("reads .gitmodules only when a target is missing, and once", func() {
		broken := newImportRecordingFS(agentsTree("[a](gone.md) [b](lost.md)\n", fstest.MapFS{".gitmodules": file(modules)}))
		clean := newImportRecordingFS(agentsTree("[a](a.md)\n", fstest.MapFS{".gitmodules": file(modules), "a.md": file("")}))

		Expect(findingsOf(runOnce(doctor.Input{FS: broken}), brokenReference)).To(HaveLen(2))
		expectNoFindings(runOnce(doctor.Input{FS: clean}))

		Expect(broken.calls("open:.gitmodules")).To(Equal(1))
		Expect(clean.calls("open:.gitmodules")).To(BeZero())
	})
})

var _ = Describe("Broken references: a target missing below a folder the walk skips by name, which a clone may not hold (panel round 18, Q8)", func() {
	DescribeTable("gives no finding",
		func(target string, more fstest.MapFS) {
			report := runOnce(doctor.Input{FS: agentsTree("[a]("+target+")\n", more)})

			expectNoFindings(report)
			Expect(report.Notices).To(Equal([]doctor.Notice{checkFailed("AGENTS.md")}))
		},
		Entry("a folder that is not there", "node_modules/x/README.md", nil),
		Entry("the folder itself", "node_modules", nil),
		Entry("a folder that is there", "testdata/gone.md", fstest.MapFS{"testdata/a.md": file("")}),
		Entry("a nested one", "pkg/a/node_modules/x.md", nil),
		Entry("a pair of folders the walk skips", "tests/fixtures/x.md", nil),
	)

	DescribeTable("still gives one where the walk goes",
		func(target string) {
			Expect(brokenIn(agentsTree("[a]("+target+")\n", nil))).To(Equal([]string{target}))
		},
		Entry("half of a pair", "src/fixtures/x.md"),
		Entry("the pair's child at the root", "fixtures/x.md"),
		Entry("a name that only starts the same", "node_modules2/x.md"),
	)
})
