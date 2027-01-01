//go:build unix

package main

import (
	"bufio"
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// A tsconfig.json of 768 MiB is 800 KB in git, because its padding compresses, so a fork's pull request can ask a scan
// to read it at no cost to the sender. Source scope reads each tsconfig.json to decide which files are production, and
// the read, the comment strip and the parse each hold a copy; at this size they pass the 4 GB address space that
// runUntrusted allows (#1178).
const hugeConfigBytes = 768 << 20

func writeHugeConfig(repo, name, tail string) {
	GinkgoHelper()
	file, err := os.Create(filepath.Join(repo, name))
	Expect(err).NotTo(HaveOccurred())
	defer func() { _ = file.Close() }()
	writer := bufio.NewWriterSize(file, 1<<20)
	_, err = writer.WriteString(`{"pad":"`)
	Expect(err).NotTo(HaveOccurred())
	chunk := make([]byte, 1<<20)
	for i := range chunk {
		chunk[i] = 'x'
	}
	for written := 0; written < hugeConfigBytes; written += len(chunk) {
		_, err = writer.Write(chunk)
		Expect(err).NotTo(HaveOccurred())
	}
	_, err = writer.WriteString(`"` + tail + `}`)
	Expect(err).NotTo(HaveOccurred())
	Expect(writer.Flush()).To(Succeed())
}

func hugeConfigCheckout(files map[string]string, huge, tail string) string {
	GinkgoHelper()
	repo := newTempGitRepo()
	commitFiles(repo, files)
	writeHugeConfig(repo, huge, tail)
	runGitInRepo(repo, "add", "-A")
	runGitInRepo(repo, "commit", "-q", "-m", "a very large "+huge)
	Expect(os.WriteFile(filepath.Join(repo, "src/a.ts"), []byte("export const a = 2;\n"), 0o644)).To(Succeed())
	return repo
}

var _ = Describe("coach codesignal reads a tsconfig of any size without exhausting memory (#1178)", Ordered, func() {
	var directlyHuge, extendedHuge string

	BeforeAll(func() {
		files := map[string]string{"src/a.ts": "export const a = 1;\n"}
		directlyHuge = hugeConfigCheckout(files, "tsconfig.json", `,"include":["src"]`)
		extended := map[string]string{"src/a.ts": "export const a = 1;\n", "tsconfig.json": `{"extends":"./base.json"}`}
		extendedHuge = hugeConfigCheckout(extended, "base.json", `,"include":["src"]`)
	})

	DescribeTable("the scan returns promptly, does not crash, and still analyses the source",
		func(repo func() string, mode string) {
			run := runUntrusted(repo(), "codesignal", "--"+mode, "--no-interactive", "--format=json")

			Expect(run.timedOut).To(BeFalse(), "the scan did not return within %s", untrustedReadLimit)
			Expect(string(run.stderr)).NotTo(ContainSubstring("fatal error"), "the scan crashed: %.300s", run.stderr)
			Expect(run.exitCode).To(BeZero(), "stderr: %.300s", run.stderr)
			Expect(run.report.Summary.FilesAnalyzed).To(BeNumerically(">=", 1))
		},
		Entry("--baseline, a tsconfig.json of 768 MiB", func() string { return directlyHuge }, "baseline"),
		Entry("--worktree, a tsconfig.json of 768 MiB", func() string { return directlyHuge }, "worktree"),
		Entry("--baseline, an extended base of 768 MiB", func() string { return extendedHuge }, "baseline"),
		Entry("--worktree, an extended base of 768 MiB", func() string { return extendedHuge }, "worktree"),
	)
})

var _ = Describe("coach codesignal --project-config reads a tsconfig of any size without exhausting memory (#1178)", Ordered, Label("ts-project-backend"), func() {
	var repo string

	BeforeAll(func() {
		skipWithoutRealTypeScriptCompiler()
		files := map[string]string{
			"package.json": tsRootPackageJSON(""),
			"src/a.ts":     "export const a = 1;\n",
			"project.json": tsExtendsDirectoryPolicy,
		}
		repo = hugeConfigCheckout(files, "tsconfig.json", `,"include":["src"]`)
		installRealTypescriptCompiler(repo, true)
	})

	DescribeTable("the scan returns promptly, does not crash, and does not call the project analysis complete",
		func(mode string) {
			run := runUntrusted(repo, "codesignal", "--"+mode, "--project-config", "project.json", "--project-language", "typescript", "--no-interactive", "--format=json")

			Expect(run.timedOut).To(BeFalse(), "the scan did not return within %s", untrustedReadLimit)
			Expect(string(run.stderr)).NotTo(ContainSubstring("fatal error"), "the scan crashed: %.300s", run.stderr)
			Expect(run.report.ProjectCoverage).NotTo(BeNil(), "stderr: %.300s", run.stderr)
			Expect(run.report.ProjectCoverage.Complete).To(BeFalse())
		},
		Entry("--baseline", "baseline"),
		Entry("--worktree", "worktree"),
	)
})
