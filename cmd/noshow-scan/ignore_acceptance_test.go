package main

import (
	"os"
	"os/exec"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func git(root string, arguments ...string) string {
	GinkgoHelper()
	command := exec.Command("git", arguments...)
	command.Dir = root
	command.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + GinkgoT().TempDir(), "GIT_CONFIG_NOSYSTEM=1"}
	output, err := command.Output()
	Expect(err).NotTo(HaveOccurred(), "git %v", arguments)
	return string(output)
}

var _ = Describe("git's ignored files and folders", func() {
	var root string

	BeforeEach(func() {
		root = GinkgoT().TempDir()
		write(root, "kept.md", "")
	})

	admitted := func(request map[string]any) []string {
		GinkgoHelper()
		return report(scanned(request).Report).Facts.Files
	}

	When("the request lists them", func() {
		DescribeTable("leaves out exactly the named file, whatever bytes its name holds",
			func(name string) {
				write(root, name, "")
				request := requestFor(root)
				request["ignored"] = []string{name}

				Expect(admitted(request)).To(Equal([]string{"kept.md"}))
			},
			Entry("a newline", "line\nbreak.md"),
			Entry("an escape sequence", "red\x1b[31m.md"),
			Entry("a tab, a quote and a backslash", "a\t\"b\\.md"),
			Entry("a right-to-left override", "a\u202eb.md"),
		)

		It("leaves out everything below a folder, which ends in a slash", func() {
			write(root, "out/deep/a.md", "")
			request := requestFor(root)
			request["ignored"] = []string{"out/"}

			Expect(admitted(request)).To(Equal([]string{"kept.md"}))
		})

		It("keeps a file whose name is listed as a folder, and a folder whose name is listed as a file", func() {
			write(root, "name", "")
			write(root, "folder/a.md", "")
			request := requestFor(root)
			request["ignored"] = []string{"name/", "folder"}

			Expect(admitted(request)).To(Equal([]string{"folder/a.md", "kept.md", "name"}))
		})

		It("takes the list as git prints it, so a tracked file that .gitignore matches is still checked", func() {
			write(root, ".gitignore", "*.md\nbuild/\n")
			write(root, "untracked.md", "")
			write(root, "build/out.txt", "")
			git(root, "init", "--quiet")
			git(root, "add", "--force", ".gitignore", "kept.md")
			listed := git(root, "ls-files", "-z", "--others", "--ignored", "--exclude-standard", "--directory")
			request := requestFor(root)
			request["ignored"] = strings.Split(strings.TrimSuffix(listed, "\x00"), "\x00")

			Expect(admitted(request)).To(Equal([]string{".gitignore", "kept.md"}))
		})
	})

	When("the list is empty", func() {
		It("still decides with the caller's list, so no .gitignore, exclude file or global excludes file is applied", func() {
			home := GinkgoT().TempDir()
			write(home, ".gitconfig", "[core]\n\texcludesFile = "+home+"/excludes\n")
			write(home, "excludes", "kept.md\n")
			write(root, ".gitignore", "kept.md\n")
			write(root, ".git/info/exclude", "kept.md\n")

			result := invoke(invocation{stdin: encoded(requestFor(root)), env: []string{"HOME=" + home}})

			Expect(result.exitCode).To(Equal(0), "stderr: %s", result.stderr)
			Expect(string(result.stdout)).To(ContainSubstring(`"ignore_sources":["matcher"]`))
			Expect(string(result.stdout)).To(ContainSubstring(`"files":[".gitignore","kept.md"]`))
		})

		It("does not excuse an import of a missing file that a .gitignore pattern matches", func() {
			write(root, ".gitignore", "local.md\n")
			write(root, "CLAUDE.md", "@local.md\n")

			got := report(scanned(requestFor(root)).Report)

			Expect(got.Findings).To(HaveLen(1))
			Expect(got.Findings[0].Blocking).To(BeTrue())
		})
	})

	When("the request disables ignoring", func() {
		It("runs noshow with no ignore source", func() {
			request := requestFor(root)
			delete(request, "ignored")
			request["disable_ignore"] = true

			got := report(scanned(request).Report)

			Expect(got.Inputs.IgnoreSources).To(BeEmpty())
		})
	})
})
