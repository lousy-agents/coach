//go:build unix

package linktarget_test

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/lousy-agents/coach/cmd/noshow-scan/internal/linktarget"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("the text given for a link of a folder", func() {
	var root string
	var resolver linktarget.Root

	symlink := func(target, name string) {
		GinkgoHelper()
		Expect(os.Symlink(target, filepath.Join(root, name))).To(Succeed())
	}

	BeforeEach(func() {
		root = GinkgoT().TempDir()
		Expect(os.MkdirAll(filepath.Join(root, "a", "b"), 0o755)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(root, "file.md"), nil, 0o644)).To(Succeed())
		var err error
		resolver, err = linktarget.NewRoot(root)
		Expect(err).NotTo(HaveOccurred())
	})

	DescribeTable("leads from the link's folder to where the link ends",
		func(name, text, want string) {
			got, ok := resolver.Inside(name, strings.ReplaceAll(text, "ROOT", root))

			Expect(ok).To(BeTrue())
			Expect(got).To(Equal(want))
		},
		Entry("at the root", "link", "ROOT/file.md", "file.md"),
		Entry("below the root", "a/b/link", "ROOT/file.md", "../../file.md"),
		Entry("beside the link", "a/b/link", "ROOT/a/b/c", "c"),
		Entry("the root itself, from the root", "link", "ROOT", "."),
		Entry("the root itself, from below", "a/link", "ROOT", ".."),
		Entry("with the slash that asks for a folder", "link", "ROOT/a/", "a/"),
		Entry("a target that is not there", "link", "ROOT/none/deeper.md", "none/deeper.md"),
	)

	DescribeTable("is the link's own, so the answer is no",
		func(text string, plant func()) {
			plant()

			_, ok := resolver.Inside("link", strings.ReplaceAll(text, "ROOT", root))

			Expect(ok).To(BeFalse())
		},
		Entry("a relative link that never leaves", "a/../file.md", func() {}),
		Entry("a link that ends outside", "ROOT/../elsewhere", func() {}),
		Entry("dot-dot after a name that is not there", "ROOT/none/../file.md", func() {}),
		Entry("dot-dot after a file, which the system cannot follow", "ROOT/file.md/../file.md", func() {}),
		Entry("a chain that loops", "ROOT/one", func() {
			symlink(filepath.Join(root, "two"), "one")
			symlink(filepath.Join(root, "one"), "two")
		}),
		Entry("more link text in one chain than noshow reads", "ROOT/long", func() {
			symlink(strings.Repeat("a/../", 500)+"longer", "long")
			symlink(strings.Repeat("a/../", 500)+"file.md", "longer")
		}),
	)

	chainOf := func(links int) {
		symlink("file.md", "0")
		for i := 1; i < links-1; i++ {
			symlink(strconv.Itoa(i-1), strconv.Itoa(i))
		}
	}

	It("follows 40 links, as Linux does, and no more", func() {
		chainOf(41)

		_, atLimit := resolver.Inside("link", filepath.Join(root, "38"))
		_, past := resolver.Inside("link", filepath.Join(root, "39"))

		Expect(atLimit).To(BeTrue())
		Expect(past).To(BeFalse())
	})

	It("is the link's own where a folder on the way may not be searched", func() {
		if os.Geteuid() == 0 {
			Skip("the superuser may search any folder; `mise run acceptance-ci-env` runs this as non-root")
		}
		locked := filepath.Join(root, "a")
		Expect(os.Chmod(locked, 0o000)).To(Succeed())
		DeferCleanup(os.Chmod, locked, os.FileMode(0o755))

		_, ok := resolver.Inside("link", filepath.Join(root, "a", "b"))

		Expect(ok).To(BeFalse())
	})
})
