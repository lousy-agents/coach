package noshow_test

import (
	"fmt"
	"strings"
	"testing/fstest"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// linkRing returns n folders that each hold links to three others and a SKILL.md that leads to nothing, behind a link back up.
func linkRing(n int) fstest.MapFS {
	tree := fstest.MapFS{".agents/skills/up": link("../..")}
	for i := range n {
		for j := range 3 {
			tree[fmt.Sprintf("f%d/n%d", i, j)] = link(fmt.Sprintf("../f%d", (i*3+j+1)%n))
		}
		tree[fmt.Sprintf("f%d/SKILL.md", i)] = link("gone")
	}
	return tree
}

// linkChain returns n folders that each hold a link to the next, behind a link back up.
func linkChain(n int) fstest.MapFS {
	tree := fstest.MapFS{".agents/skills/up": link("../.."), fmt.Sprintf("c%d/SKILL.md", n): link("gone")}
	for i := range n {
		tree[fmt.Sprintf("c%d/n", i)] = link(fmt.Sprintf("../c%d", i+1))
	}
	return tree
}

// linksBackUp returns n links in folder that lead to the root, and as many that lead to nothing below docs.
func linksBackUp(folder string, n int) fstest.MapFS {
	tree := fstest.MapFS{}
	for i := range n {
		tree[fmt.Sprintf("%s/l%d", folder, i)] = link(strings.Repeat("../", strings.Count(folder, "/")) + "..")
		tree[fmt.Sprintf("docs/d%d/SKILL.md", i)] = link("gone")
	}
	return tree
}

var _ = Describe("What lies behind links back up in a hostile repository (#1486)", func() {
	DescribeTable("is looked at in work that grows with the tree, not with its square", func(tree func(int) fstest.MapFS) {
		_, small, _ := runCost(newIndexedFS(tree(250)))
		_, large, _ := runCost(newIndexedFS(tree(1000)))

		Expect(large).To(BeNumerically("<", 5*small))
	},
		Entry("many links back up and many links to nothing", func(n int) fstest.MapFS { return linksBackUp(".agents/skills", n) }),
		Entry("the same below rules", func(n int) fstest.MapFS { return linksBackUp(".claude/rules", n) }),
		Entry("the same below Claude Code's skills", func(n int) fstest.MapFS { return linksBackUp(".claude/skills", n) }),
		Entry("the same with commands", func(n int) fstest.MapFS { return linksBackUp(".claude/commands", n) }),
		Entry("folders that link to each other", linkRing),
		Entry("folders that link to the next", linkChain),
	)
})
