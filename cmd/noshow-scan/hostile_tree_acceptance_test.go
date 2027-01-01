//go:build unix

package main

import (
	"path/filepath"
	"syscall"

	"github.com/lousy-agents/coach/pkg/noshow"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const canary = "canary-outside-the-root"

var _ = Describe("a hostile repository", func() {
	var root, outside string

	BeforeEach(func() {
		root, outside = GinkgoT().TempDir(), GinkgoT().TempDir()
		write(outside, "secret.md", "@"+canary+".md\n[x]("+canary+".md)\n")
		write(outside, canary+"/CLAUDE.md", "")
	})

	DescribeTable("reads nothing through a symbolic link that leads out of the root",
		func(target func() string) {
			link(root, "CLAUDE.md", target())
			link(root, "docs", outside)

			result := invoke(invocation{stdin: encoded(requestFor(root))})

			Expect(result.exitCode).To(Equal(0), "stderr: %s", result.stderr)
			Expect(string(result.stdout)).To(ContainSubstring("symlink-outside-root"))
			Expect(string(result.stdout)).NotTo(ContainSubstring(canary))
		},
		Entry("by an absolute path", func() string { return filepath.Join(outside, "secret.md") }),
		Entry("by a relative path", func() string { return filepath.Join("..", filepath.Base(outside), "secret.md") }),
	)

	When("a named pipe stands where a file would be read", func() {
		It("ends without opening it, and says which files are unchecked", func() {
			Expect(syscall.Mkfifo(filepath.Join(root, "CLAUDE.md"), 0o600)).To(Succeed())
			Expect(syscall.Mkfifo(filepath.Join(root, "imported.md"), 0o600)).To(Succeed())
			Expect(syscall.Mkfifo(filepath.Join(root, ".gitmodules"), 0o600)).To(Succeed())
			write(root, "AGENTS.md", "[gone](gone.md)\n")
			write(root, "sub/CLAUDE.md", "@../imported.md\n")

			got := report(scanned(requestFor(root)).Report)

			Expect(got.Complete).To(BeFalse())
			Expect(got.Notices).To(ContainElement(HaveField("Code", noshow.NoticeUnreadableFile)))
		})
	})

	When("file names hold newlines and control characters", func() {
		It("reports them as the names they are, and writes nothing to stderr", func() {
			const hostile = "a\n::error::\x1b[2J\r.md"
			write(root, ".claude/rules/"+hostile, "[gone](gone.md)\n")

			got := report(scanned(requestFor(root)).Report)

			Expect(got.Facts.Files).To(ContainElement(".claude/rules/" + hostile))
			Expect(got.Findings).To(ContainElement(HaveField("Location.Path", ".claude/rules/"+hostile)))
		})
	})
})
