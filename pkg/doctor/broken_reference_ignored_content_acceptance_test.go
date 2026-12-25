package doctor_test

import (
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Broken references: a folder whose whole content an ignore rule matches (panel round 19, Q1)", func() {
	DescribeTable("gives no finding, linked with or without a slash, there or not",
		func(rule, folder string) {
			for _, target := range []string{folder, folder + "/", folder + "/#x", folder + "?plain=1", "./" + folder} {
				absent := agentsTree("[a]("+target+")\n", fstest.MapFS{".gitignore": file(rule + "\n")})
				present := agentsTree("[a]("+target+")\n", fstest.MapFS{".gitignore": file(rule + "\n"), folder + "/a.md": file("")})

				Expect(brokenIn(absent)).To(BeEmpty(), target)
				Expect(brokenIn(present)).To(BeEmpty(), target)
			}
		},
		Entry("logs/*", "logs/*", "logs"),
		Entry("coverage/**", "coverage/**", "coverage"),
		Entry("tmp/*", "tmp/*", "tmp"),
		Entry("anchored", "/logs/*", "logs"),
		Entry("at any depth", "**/logs/*", "a/logs"),
		Entry("every folder below, then every name", "logs/**/*", "logs"),
		Entry("two folders deep", "a/logs/*", "a/logs"),
		Entry("with a file in it kept, which a clone's folder would hold", "logs/*\n!logs/keep.md", "logs"),
	)

	DescribeTable("still gives one where a clone can hold something in the folder",
		func(rules string) {
			for _, target := range []string{"logs", "logs/"} {
				Expect(brokenIn(agentsTree("[a]("+target+")\n", fstest.MapFS{".gitignore": file(rules + "\n")}))).To(Equal([]string{target}))
			}
		},
		Entry("only some names", "logs/*.log"),
		Entry("only names that start with a letter", "logs/a*"),
		Entry("only names of one character", "logs/?"),
		Entry("only the folders in it", "logs/**/"),
		Entry("only the folders in it, by one star", "logs/*/"),
		Entry("another folder's content", "blogs/*"),
		Entry("the content of a folder in it", "logs/old/*"),
		Entry("a rule that a later one negates", "logs/*\n!logs/*"),
	)

	DescribeTable("still gives one for a file that a ! rule keeps, though the rule for the folder it is in covers what would be below it",
		func(rules string) {
			Expect(brokenIn(agentsTree("[a](docs/gone.md)\n", fstest.MapFS{".gitignore": file(rules + "\n")}))).To(Equal([]string{"docs/gone.md"}))
		},
		Entry("everything but Markdown", "*\n!*/\n!*.md"),
		Entry("everything in docs but Markdown", "docs/**\n!docs/**/*.md"),
	)

	DescribeTable("goes by the later of the ! rule that keeps the folder and the rule for what is in it, as git does (review round 3, R3-L1)",
		func(rules string, more fstest.MapFS, exclude string, broken bool) {
			tree := agentsTree("[a](logs) [b](logs/)\n", fstest.MapFS{".gitignore": file(rules)})
			for name, content := range more {
				tree[name] = content
			}

			report := runOnce(doctor.Input{FS: tree, Ignore: doctor.IgnoreInput{InfoExclude: []byte(exclude)}})

			Expect(findingsOf(report, brokenReference)).To(HaveLen(map[bool]int{true: 2}[broken]))
		},
		Entry("the content's rule after it", "/*\n!/logs\n/logs/*\n!AGENTS.md\n", nil, "", false),
		Entry("the content's rule before it", "/logs/*\n!/logs\n", nil, "", true),
		Entry("the content's rule in a file that ranks below", "!/logs\n", nil, "never\n/logs/*\n", true),
	)

	It("ranks InfoExclude above GlobalExcludes", func() {
		ignore := doctor.IgnoreInput{InfoExclude: []byte("!/logs\n"), GlobalExcludes: []byte("never\n/logs/*\n")}

		report := runOnce(doctor.Input{FS: agentsTree("[a](logs)\n", nil), Ignore: ignore})

		Expect(subjectsOf(report, brokenReference)).To(Equal([]string{"logs"}))
	})

	It("ranks a nested .gitignore above those over it, for a folder it keeps and for what is in one", func() {
		kept := agentsTree("[a](sub/logs)\n", fstest.MapFS{".gitignore": file("/sub/logs/*\n"), "sub/.gitignore": file("!logs\n")})
		ignored := agentsTree("[a](sub/logs)\n", fstest.MapFS{".gitignore": file("!/sub/logs\n"), "sub/.gitignore": file("/logs/*\n")})

		Expect(brokenIn(kept)).To(Equal([]string{"sub/logs"}))
		Expect(brokenIn(ignored)).To(BeEmpty())
	})

	It("follows a nested .gitignore and the caller's exclude content", func() {
		nested := agentsTree("[a](docs/gen)\n", fstest.MapFS{"docs/.gitignore": file("gen/*\n")})
		plain := agentsTree("[a](logs)\n", nil)

		Expect(brokenIn(nested)).To(BeEmpty())
		expectNoFindings(runOnce(doctor.Input{FS: plain, Ignore: doctor.IgnoreInput{InfoExclude: []byte("logs/*\n")}}))
		expectNoFindings(runOnce(doctor.Input{FS: plain, Ignore: doctor.IgnoreInput{GlobalExcludes: []byte("logs/*\n")}}))
	})

	It("asks a caller's matcher nothing new: a path never ends in a slash", func() {
		asked := &askedMatcher{}

		report := runOnce(doctor.Input{FS: agentsTree("[a](logs/)\n", nil), Ignore: doctor.IgnoreInput{Matcher: asked}})

		Expect(subjectsOf(report, brokenReference)).To(Equal([]string{"logs/"}))
		Expect(asked.paths).To(ContainElement("logs"))
		Expect(asked.paths).NotTo(ContainElement(HaveSuffix("/")))
	})
})

var _ = Describe("Broken references: an ignore file that lists what it keeps (review round 2, R2-L2)", func() {
	DescribeTable("a target that a ! rule keeps as an address is broken, whatever follows its path",
		func(target string) {
			tree := agentsTree("[a]("+target+")\n", fstest.MapFS{".gitignore": file("*\n!*/\n!*.md\n!Makefile\n")})

			Expect(brokenIn(tree)).To(Equal([]string{target}))
		},
		Entry("nothing", "docs/gone.md"),
		Entry("a fragment", "docs/gone.md#s"),
		Entry("a query", "docs/gone.md?plain=1"),
		Entry("a line number", "docs/gone.md:12"),
		Entry("a line number and a column", "docs/gone.md:12:3"),
		Entry("a line number and a fragment", "docs/gone.md:12#s"),
		Entry("a fragment that holds a slash", "docs/gone.md#a/b"),
		Entry("a fragment after a name with no extension", "Makefile#x"),
	)

	DescribeTable("a target that no ! rule keeps as an address is ignored",
		func(target string) {
			Expect(brokenIn(agentsTree("[a]("+target+")\n", fstest.MapFS{".gitignore": file("*\n!*/\n!*.md\n")}))).To(BeEmpty())
		},
		Entry("another extension", "docs/gone.txt"),
		Entry("another extension and a fragment", "docs/gone.txt#s"),
	)

	DescribeTable("a ! rule that keeps the target below one of the folders it is tried from decides nothing below another",
		func(rules string) {
			tree := fstest.MapFS{
				"a/AGENTS.md": link("../shared/x.md"), "shared/x.md": file("[a](gone.md#s)\n"), ".gitignore": file(rules + "\n!AGENTS.md\n!x.md\n"),
			}

			Expect(brokenIn(tree)).To(BeEmpty())
		},
		Entry("a rule for the target itself in the other", "/a/*"),
		Entry("kept below the file's own folder", "/shared/*\n!/shared/*.md\n/a/*#s"),
		Entry("kept below the link's", "!/a/gone.md\n/shared/*#s"),
	)

	It("does not undo a rule that matches the target itself, by its path as written or by the real one", func() {
		tree := agentsTree("[a](latest/gone.md)\n", fstest.MapFS{"latest": link("docs"), "docs/a.md": file(""), ".gitignore": file("/latest/*\n!/docs/*.md\n")})

		Expect(brokenIn(tree)).To(BeEmpty())
	})

	It("is a rule that keeps the address, not another reading", func() {
		Expect(brokenIn(agentsTree("[a](a#b:1)\n", fstest.MapFS{".gitignore": file("a#b:1\n!a#b\n")}))).To(BeEmpty())
	})

	DescribeTable("gives a target the same answer from a caller's matcher whatever other target names the same path",
		func(content string) {
			matcher := fileMatcher("c#")

			report := runOnce(doctor.Input{FS: agentsTree(content, nil), Ignore: doctor.IgnoreInput{Matcher: matcher}})

			Expect(subjectsOf(report, brokenReference)).To(Equal([]string{"c#"}), "c%23 is the address of the file c#, and c# is that of c")
		},
		Entry("after it", "[a](c%23) [b](c#)\n"),
		Entry("before it", "[b](c#) [a](c%23)\n"),
	)

	It("asks a caller's matcher, which gives no reason, only about the address without its line number", func() {
		asked := &askedMatcher{ignored: func(path string, isDir bool) bool { return !isDir && path != "AGENTS.md" && path != "docs/gone.md" }}
		tree := agentsTree("[a](docs/gone.md#s) [b](docs/gone.md:12) [c](docs/other%2Etxt:3#x)\n", nil)

		report := runOnce(doctor.Input{FS: tree, Ignore: doctor.IgnoreInput{Matcher: asked}})

		Expect(subjectsOf(report, brokenReference)).To(Equal([]string{"docs/gone.md#s", "docs/gone.md:12"}))
		Expect(asked.paths).To(ConsistOf("AGENTS.md", "docs", "docs/gone.md", "docs/gone.md", "docs", "docs/other.txt"))
	})
})
