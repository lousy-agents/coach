package main

import (
	"fmt"
	"io"
	"io/fs"
	"os/exec"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// commitRepeatedAsset commits one blob of size bytes under copies paths, so a small repository names a large tree.
func commitRepeatedAsset(repo string, size int64, copies int) {
	hash := exec.Command("git", "hash-object", "-w", "--stdin")
	hash.Dir = repo
	hash.Stdin = io.LimitReader(repeatedByte(0), size)
	output, err := hash.Output()
	Expect(err).NotTo(HaveOccurred(), "git hash-object")
	oid := strings.TrimSpace(string(output))

	for i := range copies {
		runGitInRepo(repo, "update-index", "--add", "--cacheinfo", fmt.Sprintf("100644,%s,assets/blob-%02d.bin", oid, i))
	}
	runGitInRepo(repo, "commit", "-q", "-m", "add assets")
}

// keepOffDisk marks the assets as not wanted in the working tree, so --worktree reads them as committed.
func keepOffDisk(repo string, copies int) {
	for i := range copies {
		runGitInRepo(repo, "update-index", "--skip-worktree", fmt.Sprintf("assets/blob-%02d.bin", i))
	}
}

var _ = Describe("coach codesignal does not fill temporary storage with a revision for the Go layer-bypass search", func() {
	const assetBytes = 30 << 20

	DescribeTable("reports the search as not run, and why, when the files at the revision total more than 512 MiB",
		func(modeArgs ...string) {
			repo := noSourcesRepo(netHTTPHandlerFile)
			commitRepeatedAsset(repo, assetBytes, 18)
			keepOffDisk(repo, 18)

			args := append(append([]string{"codesignal"}, modeArgs...), "--no-interactive", "--project-config", "project.json", "--fail-on-incomplete-coverage")
			text, stderr, exitCode := runCoachBinary(commandPath, repo, commitEnv, args...)

			Expect(string(text)).To(ContainSubstring("more than 512 MiB"), "stderr: %s\n%s", stderr, text)
			Expect(string(text)).To(ContainSubstring("remove required_layer"), "the line says what to do next: %s", text)
			Expect(string(text)).NotTo(ContainSubstring("project coverage: complete\n"), "%s", text)
			Expect(string(text)).NotTo(ContainSubstring("no direct layer bypass found"), "%s", text)
			Expect(exitCode).To(Equal(3), "stderr: %s", stderr)
		},
		Entry("--baseline", "--baseline"),
		Entry("--base", "--base", "HEAD~1"),
		Entry("--worktree", "--worktree"),
	)

	It("searches as before when the files at the revision total less than the limit", func() {
		repo := noSourcesRepo(netHTTPHandlerFile)
		commitRepeatedAsset(repo, assetBytes, 2)

		text, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, "--project-config", "project.json", "--fail-on-incomplete-coverage")

		Expect(string(text)).NotTo(ContainSubstring("512 MiB"), "stderr: %s\n%s", stderr, text)
		Expect(exitCode).To(Equal(0), "stderr: %s\n%s", stderr, text)
	})

	It("counts what a submodule entry would write, which the listing gives no size for", func() {
		repo := noSourcesRepo(netHTTPHandlerFile)
		commitStream(repo, "big.txt", io.LimitReader(repeatedByte('x'), assetBytes))
		commit := runGitInRepo(repo, "rev-parse", "HEAD")
		runGitInRepo(repo, "update-index", "--force-remove", "big.txt")
		for i := range 18 {
			runGitInRepo(repo, "update-index", "--add", "--cacheinfo", fmt.Sprintf("160000,%s,subs/s%02d", commit, i))
		}
		runGitInRepo(repo, "commit", "-q", "-m", "add submodule entries")

		text, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, "--project-config", "project.json", "--fail-on-incomplete-coverage")

		Expect(string(text)).To(ContainSubstring("more than 512 MiB"), "stderr: %s\n%s", stderr, text)
		Expect(exitCode).To(Equal(3), "stderr: %s", stderr)
	})

	It("counts the space each small file takes, so very many of them are not copied either", func() {
		repo := noSourcesRepo(netHTTPHandlerFile)
		commitManyEmptyFiles(repo, 140, 1000)

		text, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, "--project-config", "project.json", "--fail-on-incomplete-coverage")

		Expect(string(text)).To(ContainSubstring("more than 512 MiB"), "stderr: %s\n%s", stderr, text)
		Expect(exitCode).To(Equal(3), "stderr: %s", stderr)
	})
})

// commitManyEmptyFiles commits directories*files empty files by naming one tree many times.
func commitManyEmptyFiles(repo string, directories, files int) {
	mktree := func(entries string) string {
		command := exec.Command("git", "mktree")
		command.Dir = repo
		command.Stdin = strings.NewReader(entries)
		output, err := command.Output()
		Expect(err).NotTo(HaveOccurred(), "git mktree")
		return strings.TrimSpace(string(output))
	}
	hash := exec.Command("git", "hash-object", "-w", "--stdin")
	hash.Dir = repo
	output, err := hash.Output()
	Expect(err).NotTo(HaveOccurred(), "git hash-object")
	empty := strings.TrimSpace(string(output))

	var leaf, root strings.Builder
	for i := range files {
		fmt.Fprintf(&leaf, "100644 blob %s\tf%04d\n", empty, i)
	}
	sub := mktree(leaf.String())
	root.WriteString(runGitInRepo(repo, "ls-tree", "HEAD") + "\n")
	for i := range directories {
		fmt.Fprintf(&root, "040000 tree %s\tmany%04d\n", sub, i)
	}
	commit := runGitInRepo(repo, "commit-tree", mktree(root.String()), "-p", "HEAD", "-m", "add many files")
	runGitInRepo(repo, "update-ref", "HEAD", commit)
}

var _ = Describe("coach codesignal's Go layer-bypass search does not multiply what the packages embed", func() {
	DescribeTable("leaves no more in the Go build cache for a file that every level of nested packages embeds", func(beforeDirective string) {
		const assetBytes = 30 << 20
		repo := noSourcesRepo(netHTTPHandlerFile)
		for _, dir := range []string{"nest", "nest/a", "nest/a/b"} {
			commitFile(repo, dir+"/embedded.go", "package nested\n\nimport \"embed\"\n\n"+beforeDirective+"//go:embed all:*\nvar Files embed.FS\n")
		}
		writeWorktreeFile(repo, "nest/a/b/asset.bin", strings.Repeat("x", assetBytes))
		runGitInRepo(repo, "add", "-A")
		runGitInRepo(repo, "commit", "-q", "-m", "add an asset")
		cache := GinkgoT().TempDir()

		text, stderr, exitCode := runCoachBinary(commandPath, repo, append(commitEnv, "GOCACHE="+cache),
			"codesignal", "--baseline", "--no-interactive", "--project-config", "project.json", "--fail-on-incomplete-coverage")

		Expect(exitCode).To(Equal(0), "stderr: %s\n%s", stderr, text)
		Expect(filesOfAtLeast(cache, assetBytes)).To(BeEmpty(), "compiled packages that carry the embedded file")
	},
		Entry("with the directive at the start of the line", ""),
		Entry("after a carriage return", "\r"),
		Entry("after a space", " "),
	)
})

func filesOfAtLeast(root string, size int64) (large []string) {
	GinkgoHelper()
	Expect(filepath.WalkDir(root, func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		info, err := entry.Info()
		if err == nil && info.Size() >= size {
			large = append(large, name)
		}
		return err
	})).To(Succeed())
	return large
}
