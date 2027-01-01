//go:build unix

package main

import (
	"os"
	"path/filepath"

	"github.com/lousy-agents/coach/pkg/noshow"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const brokenImport = "@gone.md\n"

// linkedRepository is a repository whose instructions are reached only through links, each written as target gives it.
func linkedRepository(root string, target func(link, to string) string) {
	GinkgoHelper()
	write(root, "shared/claude.md", brokenImport)
	write(root, "shared/claude-folder/rules/a.md", "[gone](gone.md)\n")
	write(root, "shared/skill/SKILL.md", "@gone.md\n")
	write(root, "shared/agents/helper.md", "[gone](gone.md)\n")
	for name, to := range map[string]string{
		"CLAUDE.md":              "shared/claude.md",
		"pkg/.claude":            "shared/claude-folder",
		".claude/skills/one":     "shared/skill",
		".claude/agents":         "shared/agents",
		"AGENTS.md":              "shared/never-written.md",
		"sub/folder/CLAUDE.md":   "shared/claude.md",
		"other/folder/AGENTS.md": "shared/never-written.md",
	} {
		link(root, name, target(name, to))
	}
}

func relativeText(root string) func(string, string) string {
	return func(name, to string) string {
		text, err := filepath.Rel(filepath.Dir(filepath.Join(root, name)), filepath.Join(root, to))
		Expect(err).NotTo(HaveOccurred())
		return text
	}
}

// climbingText leaves the root and comes back by the root's own name.
func climbingText(root string) func(string, string) string {
	return func(name, to string) string {
		text := relativeText(root)(name, to)
		up, err := filepath.Rel(filepath.Dir(filepath.Join(root, name)), filepath.Dir(root))
		Expect(err).NotTo(HaveOccurred())
		Expect(text).NotTo(BeEmpty())
		return up + "/" + filepath.Base(root) + "/" + to
	}
}

var _ = Describe("a link that leads back into the scanned repository", func() {
	var root string
	var expected string

	scan := func(root string) string {
		GinkgoHelper()
		return string(scanned(requestFor(root)).Report)
	}

	BeforeEach(func() {
		root = GinkgoT().TempDir()
		relative := GinkgoT().TempDir()
		linkedRepository(relative, relativeText(relative))
		expected = scan(relative)
		Expect(report([]byte(expected)).Findings).NotTo(BeEmpty())
		Expect(expected).NotTo(ContainSubstring("symlink-outside-root"))
	})

	It("is read as the relative link is when its text is an absolute path", func() {
		linkedRepository(root, func(_, to string) string { return filepath.Join(root, to) })

		Expect(scan(root)).To(Equal(expected))
	})

	It("is read as the relative link is when its text climbs above the root and comes back", func() {
		linkedRepository(root, climbingText(root))

		Expect(scan(root)).To(Equal(expected))
	})

	It("is read when the root is given through a link, whichever way the link's text spells the root", func() {
		alias := filepath.Join(GinkgoT().TempDir(), "alias")
		Expect(os.Symlink(root, alias)).To(Succeed())
		through := []string{root, alias}
		used := 0
		linkedRepository(root, func(_, to string) string {
			used++
			return filepath.Join(through[used%2], to)
		})

		Expect(scan(alias)).To(Equal(expected))
	})

	It("is read when its chain leaves the root on the way and ends inside it", func() {
		outside := GinkgoT().TempDir()
		write(root, "real.md", brokenImport)
		link(outside, "back", filepath.Join(root, "real.md"))
		link(root, "CLAUDE.md", filepath.Join(outside, "back"))

		got := report([]byte(scan(root)))

		Expect(got.Notices).NotTo(ContainElement(HaveField("Code", noshow.NoticeSymlinkOutsideRoot)))
		Expect(got.Findings).To(ContainElement(HaveField("Path", "CLAUDE.md")))
	})
})

var _ = Describe("a link that ends outside the scanned repository", func() {
	var root, outside string

	BeforeEach(func() {
		root, outside = GinkgoT().TempDir(), GinkgoT().TempDir()
		write(outside, "secret.md", "@"+canary+".md\n")
		write(root, "real.md", brokenImport)
	})

	DescribeTable("is reported as leading outside, and nothing it leads to is read",
		func(plant func()) {
			plant()

			result := invoke(invocation{stdin: encoded(requestFor(root))})

			Expect(result.exitCode).To(Equal(0), "stderr: %s", result.stderr)
			got := report(result.stdout[len(`{"schema_version":"1","report":`) : len(result.stdout)-2])
			Expect(got.Notices).To(ContainElement(And(
				HaveField("Code", noshow.NoticeSymlinkOutsideRoot), HaveField("Path", "CLAUDE.md"))))
			Expect(string(result.stdout)).NotTo(ContainSubstring(canary))
		},
		Entry("an absolute path outside", func() { link(root, "CLAUDE.md", filepath.Join(outside, "secret.md")) }),
		Entry("an absolute path outside with nothing there", func() { link(root, "CLAUDE.md", filepath.Join(outside, "none.md")) }),
		Entry("an absolute path inside that is itself a link out", func() {
			link(root, "hop", filepath.Join(outside, "secret.md"))
			link(root, "CLAUDE.md", filepath.Join(root, "hop"))
		}),
		Entry("a relative link to an absolute link out", func() {
			link(root, "hop", filepath.Join(outside, "secret.md"))
			link(root, "CLAUDE.md", "hop")
		}),
		Entry("a chain that goes out, in and out again", func() {
			link(outside, "second", filepath.Join(outside, "secret.md"))
			link(root, "first", filepath.Join(outside, "second"))
			link(root, "CLAUDE.md", filepath.Join(root, "first"))
		}),
		Entry("dot-dot after a linked folder, which leaves by the folder's real parent", func() {
			write(outside, "deep/keep", "")
			link(root, "door", filepath.Join(outside, "deep"))
			link(root, "CLAUDE.md", filepath.Join(root, "door")+"/../secret.md")
		}),
		Entry("dot-dot after a name that is not there, which no agent can follow", func() {
			link(root, "CLAUDE.md", root+"/none/../real.md")
		}),
		Entry("a folder beside the root whose name starts with the root's", func() {
			beside := root + "-beside"
			write(beside, "secret.md", "@"+canary+".md\n")
			DeferCleanup(os.RemoveAll, beside)
			link(root, "CLAUDE.md", filepath.Join(beside, "secret.md"))
		}),
	)

	It("ends on a chain of absolute links that loops", func() {
		link(root, "one", filepath.Join(root, "two"))
		link(root, "two", filepath.Join(root, "one"))
		link(root, "CLAUDE.md", filepath.Join(root, "one"))

		got := report(scanned(requestFor(root)).Report)

		Expect(got.Complete).To(BeFalse())
	})
})
