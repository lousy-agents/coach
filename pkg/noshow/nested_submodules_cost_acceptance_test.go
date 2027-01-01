package noshow_test

import (
	"context"
	"fmt"
	"strings"
	"testing/fstest"
	"time"

	"github.com/lousy-agents/coach/pkg/noshow"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("What submodules inside submodules cost (third look at PR 1492, M10)", func() {
	DescribeTable("looks through each .gitmodules once, however many name the same folders", func(tree func(target string) fstest.MapFS) {
		work := func(levels int) int {
			modules, target := submodulesNamingAllBelow(levels)
			for name, given := range tree(target) {
				modules[name] = given
			}
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_, steps, err := noshow.RunCountingWork(ctx, noshow.Input{FS: modules})
			Expect(err).NotTo(HaveOccurred())
			return steps
		}

		Expect(work(40)).To(BeNumerically("<", 5_000))
	},
		Entry("for a link", func(target string) fstest.MapFS {
			return withInstructions(fstest.MapFS{".claude/rules/r.md": link("../../" + target)})
		}),
		Entry("for an import", func(target string) fstest.MapFS { return claudeTree("See @"+target+"\n", nil) }),
	)

	It("adds a step or two for each folder above one more missing file", func() {
		work := func(files int) int {
			modules, target := submodulesNamingAllBelow(40)
			modules["CLAUDE.md"] = file("")
			for i := range files {
				modules["CLAUDE.md"].Data = fmt.Appendf(modules["CLAUDE.md"].Data, "See @%s%d.md\n\n", strings.TrimSuffix(target, ".md"), i)
			}
			_, steps, err := noshow.RunCountingWork(context.Background(), noshow.Input{FS: modules})
			Expect(err).NotTo(HaveOccurred())
			return steps
		}

		Expect(work(200) - work(100)).To(BeNumerically("<", 100*40*4))
	})

	It("keeps at most max_file_bytes of the paths that submodules name, and says when it keeps no more", func() {
		inner := strings.Repeat(strings.Repeat("d", 200)+"/", 12) + "lib"
		names := strings.Builder{}
		for i := range 100 {
			fmt.Fprintf(&names, "[submodule \"%d\"]\npath = in%d\n", i, i)
		}
		tree := withInstructions(fstest.MapFS{
			".gitmodules": file("[submodule \"lib\"]\npath = " + inner + "\n"), inner + "/.gitmodules": file(names.String()),
			".claude/rules/r.md": link("../../" + inner + "/in1/gone.md"),
		})

		report := runOnce(noshow.Input{FS: tree, Limits: noshow.Limits{MaxFileBytes: 10_000}})

		Expect(report.Notices).To(ContainElement(And(HaveField("Code", noshow.NoticeLimitReached), HaveField("Path", inner+"/.gitmodules"), HaveField("Detail.Limit", "max_file_bytes"))))
		Expect(report.Complete).To(BeFalse())
		Expect(verdictOf(runOnce(noshow.Input{FS: tree}).Findings[0])).To(Equal(warnsLink))
	})

	It("counts the paths that several submodules name together (L33)", func() {
		first, second := strings.Repeat("a", 20), strings.Repeat("b", 20)
		names := strings.Builder{}
		for i := range 12 {
			fmt.Fprintf(&names, "[submodule \"%d\"]\npath = x%d\n", i, i)
		}
		tree := claudeTree("See @"+first+"/x/gone.md and @"+second+"/x/gone.md\n", fstest.MapFS{
			".gitmodules":          file("[submodule \"a\"]\npath = " + first + "\n[submodule \"b\"]\npath = " + second + "\n"),
			first + "/.gitmodules": file(names.String()), second + "/.gitmodules": file(names.String()),
		})

		report := runOnce(noshow.Input{FS: tree, Limits: noshow.Limits{MaxFileBytes: 500}})

		Expect(report.Notices).To(HaveLen(1))
		Expect(report.Notices[0].Path).To(Equal(second + "/.gitmodules"))
		Expect(report.Notices[0].Detail.Limit).To(Equal("max_file_bytes"))
	})
})

// submodulesNamingAllBelow returns folders inside each other, levels deep, each with a .gitmodules that names every one below
// it, and the path of a missing file in the deepest.
func submodulesNamingAllBelow(levels int) (fstest.MapFS, string) {
	tree, at := fstest.MapFS{}, ""
	for level := range levels {
		names := strings.Builder{}
		for below := 1; below <= levels-level; below++ {
			fmt.Fprintf(&names, "[submodule \"q%d\"]\npath = %s\n", below, strings.TrimSuffix(strings.Repeat("q/", below), "/"))
		}
		tree[at+".gitmodules"] = file(names.String())
		at += "q/"
	}
	tree[at+"z.txt"] = file("")
	return tree, at + "gone.md"
}
