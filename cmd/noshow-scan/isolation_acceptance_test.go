package main

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// treeState is every entry below root with what a write would change.
func treeState(root string) []string {
	GinkgoHelper()
	var state []string
	Expect(filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		content := []byte(nil)
		if info.Mode().IsRegular() {
			if content, err = os.ReadFile(path); err != nil {
				return err
			}
		}
		state = append(state, fmt.Sprintf("%s %v %v %q", path, info.Mode(), info.ModTime().UnixNano(), content))
		return nil
	})).To(Succeed())
	return state
}

var _ = Describe("what noshow-scan touches", func() {
	When("it scans a repository", func() {
		It("runs no git and writes nothing in the repository, its working folder, HOME or TMPDIR", func() {
			root, work, home, temp, tools := GinkgoT().TempDir(), GinkgoT().TempDir(), GinkgoT().TempDir(), GinkgoT().TempDir(), GinkgoT().TempDir()
			write(root, "CLAUDE.md", "@missing.md\n")
			write(root, ".git/config", "[core]\n\tfsmonitor = touch ran\n")
			Expect(os.WriteFile(filepath.Join(tools, "git"), []byte("#!/bin/sh\n: > \"$HOME/git-ran\"\n"), 0o755)).To(Succeed())
			before := [][]string{treeState(root), treeState(work), treeState(home), treeState(temp)}

			result := invoke(invocation{stdin: encoded(requestFor(root)), dir: work,
				env: []string{"PATH=" + tools, "HOME=" + home, "TMPDIR=" + temp}})

			Expect(result.exitCode).To(Equal(0), "stderr: %s", result.stderr)
			Expect([][]string{treeState(root), treeState(work), treeState(home), treeState(temp)}).To(Equal(before))
		})

		It("loads no configuration or rules that the repository plants", func() {
			root := GinkgoT().TempDir()
			write(root, "CLAUDE.md", "@missing.md\n")
			before := report(scanned(requestFor(root)).Report)
			for _, name := range []string{".noshow.json", "noshow.config.json", ".lousy-agents/coach.json", "project.json"} {
				write(root, name, `{"disable_ignore":true,"ignored":["CLAUDE.md"],"limits":{"max_entries":1},"rules":[]}`)
			}

			after := report(scanned(requestFor(root)).Report)

			Expect(after.Findings).To(Equal(before.Findings))
			Expect(after.Inputs).To(Equal(before.Inputs))
			Expect(after.Complete).To(BeTrue())
		})

		It("is built with no package that can start a process or use the network", func() {
			output, err := exec.Command("go", "list", "-deps", ".").Output()

			Expect(err).NotTo(HaveOccurred())
			dependencies := strings.Fields(string(output))
			Expect(dependencies).To(ContainElement("github.com/lousy-agents/coach/pkg/noshow"))
			Expect(dependencies).NotTo(ContainElements("os/exec"))
			Expect(dependencies).NotTo(ContainElement("net"))
			Expect(dependencies).NotTo(ContainElement("net/http"))
		})
	})
})
