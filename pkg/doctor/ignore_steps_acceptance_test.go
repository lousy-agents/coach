package doctor_test

import (
	"context"
	"fmt"
	"io/fs"
	"strings"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// ignoreStepsNotice is the notice of a run that used up limit at the folder at path, most of it on source.
func ignoreStepsNotice(path string, limit int64, source string) doctor.Notice {
	return notice(doctor.NoticeLimitReached, path, true, doctor.NoticeDetail{Limit: "max_ignore_steps", Value: limit, IgnoreSource: source})
}

// ignoreStepsOf returns how many steps a run over in takes to match ignore patterns.
func ignoreStepsOf(in doctor.Input) int {
	GinkgoHelper()
	_, steps, err := doctor.RunCountingIgnoreSteps(context.Background(), in)
	Expect(err).NotTo(HaveOccurred())
	return steps
}

// steppedTree takes 19 steps. In walk order: 2 for each of .gitignore, a.md and sub, then 3 of sub's own and 2 of the
// root's for each of sub/.gitignore and sub/b.md, then 2 for z.md, and 1 for zz, which the last pattern ignores.
func steppedTree() fstest.MapFS {
	return fstest.MapFS{
		".gitignore": gitignore("one\nzz\n"), "a.md": {}, "z.md": {}, "zz": {},
		"sub/.gitignore": gitignore("three\nfour\nfive\n"), "sub/b.md": {},
	}
}

var _ = Describe("The run-wide limit on matching ignore patterns, max_ignore_steps (#1510, scored council round 39)", func() {
	It("shows in the report's limits, with a default of 200 million", func() {
		Expect(runOnce(doctor.Input{FS: fstest.MapFS{}}).Inputs.Limits.MaxIgnoreSteps).To(Equal(200_000_000))
	})

	It("counts one step for each name tried against each entry, and completes a run that takes exactly the limit", func() {
		Expect(ignoreStepsOf(doctor.Input{FS: steppedTree()})).To(Equal(19))

		report := runListing(doctor.Input{FS: steppedTree(), Limits: doctor.Limits{MaxIgnoreSteps: 19}})

		Expect(report.Complete).To(BeTrue())
		expectNotices(report)
		Expect(report.Facts.Files).To(Equal([]string{".gitignore", "a.md", "sub/.gitignore", "sub/b.md", "z.md"}))
	})

	DescribeTable("stops the walk at the entry it can't decide, with one notice that names the folder and the ignore file that took most steps",
		func(limit int, at, source string, files ...string) {
			report := runListing(doctor.Input{FS: steppedTree(), Limits: doctor.Limits{MaxIgnoreSteps: limit}})

			Expect(report.Complete).To(BeFalse())
			expectNotices(report, ignoreStepsNotice(at, int64(limit), source))
			Expect(report.Facts.Files).To(Equal(append([]string{}, files...)))
		},
		Entry("the last entry", 18, ".", ".gitignore", ".gitignore", "a.md", "sub/.gitignore", "sub/b.md", "z.md"),
		Entry("the last of a folder with patterns of its own", 15, "sub", ".gitignore", ".gitignore", "a.md", "sub/.gitignore"),
		Entry("the first of all", 1, ".", ".gitignore"),
	)

	It("names the ignore file that took most steps, not the one it stopped in", func() {
		tree := fstest.MapFS{"a/.gitignore": gitignore(strings.Repeat("x\n", 50)), "a/b.md": {}, "z/.gitignore": gitignore("y\n"), "z/c.md": {}}

		report := runOnce(doctor.Input{FS: tree, Limits: doctor.Limits{MaxIgnoreSteps: 101}})

		expectNotices(report, ignoreStepsNotice("z", 101, "a/.gitignore"))
	})

	It("names the first by name of the ignore files that took as many steps", func() {
		tree := fstest.MapFS{"a/.gitignore": gitignore("x\n"), "a/b.md": {}, "z/.gitignore": gitignore("y\n"), "z/c.md": {}, "z/d.md": {}}

		for range 20 {
			expectNotices(runOnce(doctor.Input{FS: tree, Limits: doctor.Limits{MaxIgnoreSteps: 3}}), ignoreStepsNotice("z", 3, "a/.gitignore"))
		}
	})

	DescribeTable("counts and names the exclude content that the caller passes", func(ignore doctor.IgnoreInput, source string) {
		report := runOnce(doctor.Input{FS: treeOf("a", "b"), Ignore: ignore, Limits: doctor.Limits{MaxIgnoreSteps: 5}})

		expectNotices(report, ignoreStepsNotice(".", 5, source))
	},
		Entry("info/exclude", doctor.IgnoreInput{InfoExclude: []byte("x\ny\nz\n")}, "info_exclude"),
		Entry("global excludes", doctor.IgnoreInput{GlobalExcludes: []byte("x\ny\nz\n")}, "global_excludes"),
	)

	DescribeTable("counts nothing where the built-in matcher matches nothing", func(ignore doctor.IgnoreInput) {
		report := runOnce(doctor.Input{FS: steppedTree(), Ignore: ignore, Limits: doctor.Limits{MaxIgnoreSteps: 1}})

		Expect(report.Complete).To(BeTrue())
	},
		Entry("with filtering off", doctor.IgnoreInput{Disable: true}),
		Entry("with the caller's matcher", doctor.IgnoreInput{Matcher: ignoreNothing{}}),
	)

	It("counts the steps inside a wildcard match, so one long match can't pass the limit unseen", func() {
		pattern := strings.Repeat("**/a*/", 9) + "[z]"
		tree := ignoreTree(map[string]string{".gitignore": pattern + "\n"}, deepIgnoredFile)

		Expect(ignoreStepsOf(doctor.Input{FS: tree})).To(BeNumerically(">", 100))
	})

	It("counts one step more for each 64 bytes of a path that it looks through for a name", func() {
		folder, want := strings.Repeat("abcdefg/", 100), 2 // .gitignore, and the pattern against a.md
		for depth := 1; depth <= 100; depth++ {
			want += 1 + (8*depth-1)/64
		}
		want += len(folder+"a.md") / 64
		tree := ignoreTree(map[string]string{".gitignore": "**/gen/**\n"}, folder+"a.md")

		Expect(ignoreStepsOf(doctor.Input{FS: tree, Limits: doctor.Limits{MaxDepth: 200}})).To(Equal(want))
	})

	It("takes the same number of steps for the same wildcard match as when it was written, so no change to the count goes unseen", func() {
		tree := ignoreTree(map[string]string{".gitignore": "**/a*/**/a*/**/a*[z]\n"}, "aaaa/aaaa/aaaa/aaaa")

		Expect(ignoreStepsOf(doctor.Input{FS: tree})).To(Equal(74))
	})

	It("stops the copies through links at the folder whose entry it can't decide", func() {
		tree := fstest.MapFS{".gitignore": gitignore("one\ntwo\n"), "lib/a.md": {}, "lib/b.md": {}, "zlink": link("lib")}

		report := runListing(doctor.Input{FS: tree, Limits: doctor.Limits{MaxIgnoreSteps: 13}})

		Expect(report.Facts.Files).To(Equal([]string{".gitignore", "lib/a.md", "lib/b.md", "zlink/a.md"}))
		expectNotices(report, ignoreStepsNotice("zlink", 13, ".gitignore"))
	})

	It("stops the copy whose search behind a link it can't finish, at that link", func() {
		// node_modules is skipped by the walk, so only the search and the copy match its .gitignore.
		tree := fstest.MapFS{
			"apps/web": link("../packages/web"), "packages/web/README.md": {}, "packages/web/lib": link("../../node_modules/lib"),
			"node_modules/lib/.gitignore": gitignore("one\ntwo\n"), "node_modules/lib/.claude/rules/x.md": file("@gone.md\n"),
		}

		report := runOnce(doctor.Input{FS: tree, Limits: doctor.Limits{MaxIgnoreSteps: 1}})

		expectNotices(report, ignoreStepsNotice("apps/web", 1, "node_modules/lib/.gitignore"))
	})

	It("reports the limit, not a deadline that is still far away", func() {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		report, err := doctor.Run(ctx, doctor.Input{FS: steppedTree(), Limits: doctor.Limits{MaxIgnoreSteps: 5}})

		Expect(err).NotTo(HaveOccurred())
		Expect(report.IncompleteCauses).To(Equal([]doctor.IncompleteCause{{Code: doctor.NoticeLimitReached, Count: 1}}))
	})
})

var _ = Describe("The checks after max_ignore_steps is used up", func() {
	tree := fstest.MapFS{
		".gitignore": gitignore("one\ntwo\n"), "CLAUDE.md": file("@docs/gone.md\n[a](docs/lost.md)\n"), "docs/a.md": {},
	}
	walked := 8 // 4 entries x 2 patterns

	It("block for a missing import while the limit lasts", func() {
		report := runOnce(doctor.Input{FS: tree})

		Expect(findingsOf(report, malformed)).To(ConsistOf(HaveField("Blocking", BeTrue())))
		Expect(findingsOf(report, brokenReference)).To(HaveLen(1))
	})

	It("don't block for one that git may ignore, nor call its link broken, and leave the run incomplete with one notice", func() {
		report := runOnce(doctor.Input{FS: tree, Limits: doctor.Limits{MaxIgnoreSteps: walked}})

		Expect(report.Findings).NotTo(ContainElement(HaveField("Blocking", BeTrue())))
		Expect(findingsOf(report, brokenReference)).To(BeEmpty())
		expectNotices(report, ignoreStepsNotice(".", int64(walked), ".gitignore"))
	})

	It("still read the files that the walk admitted before it stopped", func() {
		stopped := fstest.MapFS{".gitignore": gitignore("one\ntwo\n"), "CLAUDE.md": file("@a\\b.md\n"), "a/b.md": {}, "z.md": {}}

		report := runOnce(doctor.Input{FS: stopped, Limits: doctor.Limits{MaxIgnoreSteps: 9}})

		Expect(findingsOf(report, malformed)).To(HaveLen(1))
		Expect(report.Complete).To(BeFalse())
	})

	It("still take an AGENTS.md for one that Claude Code loads where the walk was over and a check used up the limit", func() {
		whole := fstest.MapFS{".gitignore": gitignore("one\ntwo\n"), "AGENTS.md": file("@a\\b.md\n"), "a/b.md": {}, ".claude/rules/x.md": link("gone.md")}
		walkOnly := ignoreStepsOf(doctor.Input{FS: fstest.MapFS{".gitignore": whole[".gitignore"], "AGENTS.md": {}, "a/b.md": {}, ".claude/rules/x.md": {}}})

		report := runOnce(doctor.Input{FS: whole, Limits: doctor.Limits{MaxIgnoreSteps: walkOnly}})

		Expect(findingsOf(report, malformed)).To(HaveLen(1))
		Expect(report.Notices).To(ContainElement(ignoreStepsNotice(".", int64(walkOnly), ".gitignore")))
	})

	It("don't take an AGENTS.md for one that Claude Code loads where the walk stopped before a CLAUDE.md beside it", func() {
		hidden := fstest.MapFS{".gitignore": gitignore("one\n"), "p/AGENTS.md": file("@gone.md\n"), "p/CLAUDE.md": file("text\n")}

		report := runOnce(doctor.Input{FS: hidden, Limits: doctor.Limits{MaxIgnoreSteps: 3}})

		Expect(findingsOf(report, malformed)).To(BeEmpty())
		expectNotices(report, ignoreStepsNotice("p", 3, ".gitignore"))
	})
})

var _ = Describe("max_ignore_steps in a check of single files and of edits not written yet", func() {
	tree := fstest.MapFS{".gitignore": gitignore("one\ntwo\n"), "docs/a.md": {}, "docs/b/CLAUDE.md": file("text\n")}
	named := "docs/b/CLAUDE.md"

	It("completes at the steps it takes, and is incomplete with one step less, with a notice that names the file", func() {
		for _, fsys := range []fs.FS{tree, overlaid(tree, map[string]string{named: "more text\n"})} {
			steps := ignoreStepsOf(doctor.Input{FS: fsys, Paths: []string{named}})
			Expect(steps).To(BeNumerically(">=", 6), "docs, b and CLAUDE.md, each against 2 patterns")

			atLimit := runOnce(doctor.Input{FS: fsys, Paths: []string{named}, Limits: doctor.Limits{MaxIgnoreSteps: steps}})
			past := runOnce(doctor.Input{FS: fsys, Paths: []string{named}, Limits: doctor.Limits{MaxIgnoreSteps: steps - 1}})

			Expect(atLimit.Complete).To(BeTrue())
			Expect(past.Complete).To(BeFalse())
			Expect(past.Notices).To(ContainElement(And(HaveField("Detail.Limit", "max_ignore_steps"), HaveField("Detail.IgnoreSource", ".gitignore"))))
		}
	})

	It("never blocks for an import it can't decide", func() {
		broken := overlaid(tree, map[string]string{named: "@gone.md\n"})
		steps := ignoreStepsOf(doctor.Input{FS: broken, Paths: []string{named}})

		for limit := 1; limit < steps; limit++ {
			report := runOnce(doctor.Input{FS: broken, Paths: []string{named}, Limits: doctor.Limits{MaxIgnoreSteps: limit}})

			Expect(report.Complete).To(BeFalse(), "limit %d", limit)
			Expect(report.Findings).NotTo(ContainElement(HaveField("Blocking", BeTrue())), "limit %d", limit)
		}
	})
})

func overlaid(tree fs.FS, contents map[string]string) fs.FS {
	GinkgoHelper()
	bytes := map[string][]byte{}
	for name, content := range contents {
		bytes[name] = []byte(content)
	}
	pending, err := doctor.Overlay(tree, bytes, nil)
	Expect(err).NotTo(HaveOccurred())
	return pending
}

var _ = Describe("What max_ignore_steps leaves of a report (AC-3.3)", func() {
	It("depends only on the tree and the limit, over random repositories, whatever the file system and however often it runs", func() {
		cut := 0
		for seed := range uint64(60) {
			tree := randomIgnoreRepo(seed).tree
			tree["CLAUDE.md"] = file("@gone.md\n[a](lost.md) [b](docs/lost.md)\n")
			tree["src/AGENTS.md"] = file("@a.md\n")
			dir := GinkgoT().TempDir()
			writeMapTree(dir, withoutFileFolderClashes(tree))
			steps := ignoreStepsOf(doctor.Input{FS: tree})
			for _, limit := range []int{1, steps / 4, steps / 2, steps - 1, steps} {
				if limit < 1 {
					continue
				}
				in := doctor.Input{FS: tree, ListFiles: true, Limits: doctor.Limits{MaxIgnoreSteps: limit}}
				want := reportJSON(runOnce(in))

				Expect(reportJSON(runOnce(in))).To(Equal(want), "seed %d, limit %d, again", seed, limit)
				in.FS = osfsAt(dir)
				Expect(reportJSON(runOnce(in))).To(Equal(want), "seed %d, limit %d, on disk", seed, limit)
				if strings.Contains(string(want), `"max_ignore_steps","value"`) {
					cut++
					Expect(limit).To(BeNumerically("<", steps), "seed %d", seed)
				}
			}
		}
		Expect(cut).To(BeNumerically(">", 100), "the limit cut most of the runs")
	})

	It("admits only files that a run without the limit admits, and more of them the higher it is", func() {
		tree := randomIgnoreRepo(7).tree
		all, files := runListing(doctor.Input{FS: tree}), []string{}
		for limit := 1; limit <= ignoreStepsOf(doctor.Input{FS: tree}); limit++ {
			report := runListing(doctor.Input{FS: tree, Limits: doctor.Limits{MaxIgnoreSteps: limit}})

			Expect(report.Facts.Files).To(ContainElements(files), "limit %d", limit)
			Expect(all.Facts.Files).To(ContainElements(report.Facts.Files), "limit %d", limit)
			files = report.Facts.Files
		}
		Expect(files).To(Equal(all.Facts.Files))
	})
})

var _ = Describe("A run without a deadline over an ignore file made to take long (#1510)", func() {
	It("ends within the steps it is allowed, whatever the patterns", func() {
		const limit = 20_000
		for _, pattern := range []string{"**/gen-%d/**/*.tmp", "**/*a*/**/*%d*/**", "**/a*/**/a*/**/a*/**/a*%d", "*%d*", "?%d", "/x/[a-z]%d/**"} {
			lines := strings.Builder{}
			for i := range 5_000 {
				fmt.Fprintf(&lines, pattern+"\n", i)
			}
			tree := flatIgnoreTree(strings.TrimSuffix(lines.String(), "\n"), 1_000)
			tree[strings.Repeat("aaaaaaaa/", 9)+"a.md"] = &fstest.MapFile{}

			report, steps, err := doctor.RunCountingIgnoreSteps(context.Background(), doctor.Input{FS: tree, Limits: doctor.Limits{MaxIgnoreSteps: limit}})

			Expect(err).NotTo(HaveOccurred())
			Expect(report.Notices).To(ContainElement(HaveField("Detail.Limit", "max_ignore_steps")), pattern)
			Expect(steps).To(BeNumerically("<=", limit+64), pattern)
		}
	})
})
