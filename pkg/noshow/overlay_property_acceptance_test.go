package noshow_test

import (
	"fmt"
	"io/fs"
	"maps"
	"math/rand/v2"
	"path"
	"testing/fstest"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("What an overlay shows, over many small repositories and edits (DR-22)", func() {
	DescribeTable("is what the file system shows once the edits are made", func(links bool, over func(fstest.MapFS) fs.FS) {
		random := rand.New(rand.NewPCG(1375, 22))
		for range 3000 {
			tree := withFolders(withoutOddLinks(randomScopeTree(random, links)))
			edits, after := randomEdits(random, tree)

			edited, written := overlay(over(tree), edits.contents, edits.deleted), over(after)

			names := map[string]bool{".": true, "never/there.md": true}
			for _, at := range []fstest.MapFS{tree, after} {
				for name := range at {
					names[name], names[path.Join(name, "x.md")] = true, true
				}
			}
			for name := range maps.Keys(names) {
				Expect(seenAt(edited, name)).To(Equal(seenAt(written, name)), func() string {
					return fmt.Sprintf("%q after %q and without %q in\n%s", name, edits.contents, edits.deleted, describeTree(tree))
				})
			}
		}
	},
		Entry("with links", true, func(tree fstest.MapFS) fs.FS { return tree }),
		Entry("with links, over a file system that lists only through Open", true, func(tree fstest.MapFS) fs.FS { return onlyLinksFS{fsys: tree} }),
		Entry("over one that knows no links", false, func(tree fstest.MapFS) fs.FS { return allButLinksFS{fsys: tree} }),
		Entry("over one that only opens", false, func(tree fstest.MapFS) fs.FS { return linklessFS{fsys: tree} }),
	)
})
