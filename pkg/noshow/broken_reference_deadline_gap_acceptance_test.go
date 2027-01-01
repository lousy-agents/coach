package noshow_test

import (
	"context"
	"fmt"
	"io/fs"
	"strings"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/noshow"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("How often a run looks at its context while noshow/broken-reference works (DR-13; review round 2, R2-M1)", Serial, func() {
	expectNoGap := func(tree fstest.MapFS) {

		gap := longestGap(func(ctx context.Context) {
			_, err := noshow.Run(ctx, noshow.Input{FS: tree})
			Expect(err).NotTo(HaveOccurred())
		})

		Expect(gap).To(BeNumerically("<", longestCheckGap))
	}
	fill := func(unit string) string { return strings.Repeat(unit, (1<<20-64)/len(unit)) }

	DescribeTable("while it reads a 1 MiB .gitmodules",
		func(unit string) {
			expectNoGap(agentsTree("[a](gone.md)\n", fstest.MapFS{".gitmodules": file(fill(unit))}))
		},
		Entry("sections on one line", "[a]"),
		Entry("sections on one line, with spaces between them", "[a] \t "),
		Entry("sections on one line whose names hold a ]", `[a "]"]`),
		Entry("sections that never close", "["),
		Entry("sections that never close, a line each", "[\n"),
		Entry("a section whose name never closes", "[a \""),
		Entry("keys with no value", "a\n"),
		Entry("one key", "a"),
		Entry("spaces", " "),
		Entry("spaces that end no line", " \r"),
		Entry("empty values", "a=\n"),
		Entry("one value of quotes", "a=\"\""),
		Entry("one value over many lines", "a\\\n"),
		Entry("comments", "#\n"),
		Entry("comments after values", "a=b;\n"),
		Entry("submodules", "[submodule \"a\"]path=a\n"),
	)

	DescribeTable("while it scans 1 MiB of an instruction file",
		func(unit string) { expectNoGap(agentsTree(fill(unit), nil)) },
		Entry("rules in block quotes", "> "+strings.Repeat("* ", 500)+"\n"),
		Entry("bullets, each of whose markers could start a rule", "- "),
		Entry("lines of many quotes", strings.Repeat(">", 30)+"\n"),
		Entry("frontmatter values that are no paths", "---\nsee: ["+strings.Repeat("a,", 1<<19-100)+"a]\n---\n[a](x)"),
	)

	DescribeTable("while it looks for a 1 MiB target from a thousand folders (review round 3, R3-M1)",
		func(unit string) {
			tree := fstest.MapFS{"shared.md": file("[a](" + strings.Repeat(unit, (1<<20-64)/len(unit)) + ")\n")}
			for i := range 1_000 {
				tree[fmt.Sprintf("f%d/AGENTS.md", i)] = link("../shared.md")
			}

			expectNoGap(tree)
		},
		Entry("one name", "a"),
		Entry("many folders", "a/"),
		Entry("folders and the way back out of them", "a/../"),
		Entry("folders written with a . between them", "a/./"),
		Entry("percent-encoded", "%61/"),
		Entry("entities", "&amp;/"),
	)

	It("while it looks for the longest targets there can be from many folders", func() {
		tree := fstest.MapFS{"shared.md": file(longLinks(20, 4_000))}
		for i := range 2_000 {
			tree[fmt.Sprintf("f%d/AGENTS.md", i)] = link("../shared.md")
		}

		expectNoGap(tree)
	})

	It("takes no longer for each target it cannot look at when the walk gave many notices", func() {
		tree := fstest.MapFS{"CLAUDE.md": file(numberedLinks(20_000))}
		for i := range 20_000 {
			tree[fmt.Sprintf("l/%d", i)] = link("gone")
		}

		var report noshow.Report

		took := runTime(10*longestCheckGap, func() {
			report = runOnce(noshow.Input{FS: failingPrefixFS{linkReadingFS: tree, prefix: "locked-"}})
		}, func() { Expect(report.Notices).To(HaveLen(40_000)) })

		Expect(took).To(BeNumerically("<", 10*longestCheckGap), "each target is compared with each notice")
	})

	DescribeTable("its work counts every byte of .gitmodules it reads twice: once as it reads the file and once as it parses it",
		func(unit string) {
			content := strings.Repeat(unit, 256_000/len(unit))
			work := func(more fstest.MapFS) int {
				_, steps, err := noshow.RunCountingWork(context.Background(), noshow.Input{FS: agentsTree("[a](gone.md)\n", more)})
				Expect(err).NotTo(HaveOccurred())
				return steps
			}

			read := work(fstest.MapFS{".gitmodules": file(content)}) - work(nil)

			Expect(read).To(BeNumerically(">=", 2*len(content)/256-20))
			Expect(read).To(BeNumerically("<=", 2*len(content)/256+20))
		},
		Entry("sections on one line", "[a]"),
		Entry("a section that never closes", "["),
		Entry("a key", "a"),
		Entry("keys with no value", "a\n"),
		Entry("spaces", " "),
		Entry("blank lines", "\n"),
		Entry("comments", ";\n"),
		Entry("values", "a=b\n"),
		Entry("a value over many lines", "a=\\\n"),
	)

	It("counts the frontmatter values it reads", func() {
		work := func(key string) int {
			_, steps, err := noshow.RunCountingWork(context.Background(), noshow.Input{FS: agentsTree("---\n"+key+": "+strings.Repeat("a", 60_000)+"\n---\n", nil)})
			Expect(err).NotTo(HaveOccurred())
			return steps
		}

		Expect(work("see")-work("say")).To(BeNumerically(">=", 2*230), "parsing the value takes one read of it, and the rule one more")
	})

	It("counts a step for each folder a reference is tried from, so a deadline lands in a file that many links share", func() {
		const folders, references = 200, 100
		tree := fstest.MapFS{"shared.md": file(strings.Repeat("[a](here.md)\n", references)), "z/AGENTS.md": link("../shared.md"), "z/here.md": file("")}
		for i := range folders {
			tree[fmt.Sprintf("f%d/AGENTS.md", i)] = link("../shared.md")
		}

		_, steps, err := noshow.RunCountingWork(context.Background(), noshow.Input{FS: tree})

		Expect(err).NotTo(HaveOccurred())
		Expect(steps).To(BeNumerically(">=", folders*references))
	})

	It("counts it for a target too long to look for too", func() {
		tree := fstest.MapFS{"shared.md": file(strings.Repeat("[a]("+strings.Repeat("a", 4097)+")\n", 50))}
		for i := range 200 {
			tree[fmt.Sprintf("f%d/AGENTS.md", i)] = link("../shared.md")
		}

		_, steps, err := noshow.RunCountingWork(context.Background(), noshow.Input{FS: tree})

		Expect(err).NotTo(HaveOccurred())
		Expect(steps).To(BeNumerically(">=", 200*50))
	})
})

// failingPrefixFS refuses to describe any path that starts with prefix.
type failingPrefixFS struct {
	linkReadingFS
	prefix string
}

func (f failingPrefixFS) Lstat(name string) (fs.FileInfo, error) {
	if strings.HasPrefix(name, f.prefix) {
		return nil, &fs.PathError{Op: "lstat", Path: name, Err: fs.ErrPermission}
	}
	return f.linkReadingFS.Lstat(name)
}

// numberedLinks returns n links to locked-0.md, locked-1.md and so on.
func numberedLinks(n int) string {
	var links strings.Builder
	for i := range n {
		fmt.Fprintf(&links, "[a](locked-%d.md)\n", i)
	}
	return links.String()
}

var _ = Describe("The memory noshow/broken-reference needs", Serial, func() {
	It("does not copy the quoted text of each of many images inside one another (review round 2, R2-L7)", func() {
		const images = 60_000
		tree := agentsTree(strings.Repeat("![", images)+"x"+strings.Repeat("](a.md)", images), fstest.MapFS{"a.md": file("")})

		used := allocatedBy(func() { runOnce(noshow.Input{FS: tree}) })

		Expect(used).To(BeNumerically("<", 100<<20), "each link's quote is copied")
	})

	It("looks at a file that is there once, however few missing paths max_references lets it remember", func() {
		const target = "a/b/c/d/e/f.md"
		fsys := newImportRecordingFS(agentsTree("[a]("+target+")\n", fstest.MapFS{target: file("")}))

		report := runOnce(noshow.Input{FS: fsys, Limits: noshow.Limits{MaxReferences: 1, MaxDepth: 1}})

		expectNoFindings(report)
		Expect(fsys.calls("lstat:" + target)).To(Equal(1))
	})

	It("remembers no more missing paths than max_references allows, however many folders a file's links are tried from", func() {
		tree := fstest.MapFS{"shared.md": file("[a](a%2Emd:1?x:2) [b](b%2Emd:1?x:2) [c](c%2Emd:1?x:2) [d](d%2Emd:1?x:2) [e](e%2Emd:1?x:2)\n")}
		for i := range 30 {
			tree[fmt.Sprintf("f%02d/AGENTS.md", i)] = link("../shared.md")
		}

		report, kept := noshow.RunKeepingMissing(noshow.Input{FS: tree, Limits: noshow.Limits{MaxReferences: 5 * 31}})

		Expect(subjectsOf(report, brokenReference)).To(HaveLen(5))
		Expect(kept.Paths).To(BeNumerically("<=", 4*5*31))
	})
})
