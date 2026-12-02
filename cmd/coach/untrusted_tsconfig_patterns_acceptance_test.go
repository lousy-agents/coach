//go:build unix

package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// A tsconfig.json under the size a read allows can still list more patterns than a scan can evaluate: each is compiled and
// matched against every file, and a pattern file of a few tens of MiB compresses to a few hundred KB in git (#1178).
const patternFileBytes = 31 << 20

func writePatternConfig(repo string, bytes int) {
	GinkgoHelper()
	file, err := os.Create(filepath.Join(repo, "tsconfig.json"))
	Expect(err).NotTo(HaveOccurred())
	defer func() { _ = file.Close() }()
	writer := bufio.NewWriterSize(file, 1<<20)
	_, err = writer.WriteString(`{"include":[`)
	Expect(err).NotTo(HaveOccurred())
	for written, i := 0, 0; written < bytes; i++ {
		entry := fmt.Sprintf(`"p%07d/**/*.ts",`, i)
		_, err = writer.WriteString(entry)
		Expect(err).NotTo(HaveOccurred())
		written += len(entry)
	}
	_, err = writer.WriteString(`"src"]}`)
	Expect(err).NotTo(HaveOccurred())
	Expect(writer.Flush()).To(Succeed())
}

func patternConfigCheckout(bytes int) string {
	GinkgoHelper()
	repo := newTempGitRepo()
	files := map[string]string{"src/branchy.ts": branchyFunction}
	for i := 0; i < 200; i++ {
		files[fmt.Sprintf("lib/f%03d.ts", i)] = fmt.Sprintf("export const f%d = %d;\n", i, i)
	}
	commitFiles(repo, files)
	writePatternConfig(repo, bytes)
	runGitInRepo(repo, "add", "-A")
	runGitInRepo(repo, "commit", "-q", "-m", "a tsconfig that lists many patterns")
	return repo
}

var branchyFunction = "export function branchy(x: number): number {\n" + strings.Repeat("  if (x === 1) { x += 1; }\n", 14) + "  return x;\n}\n"

var _ = Describe("coach codesignal evaluates a tsconfig that lists many patterns without exhausting memory or time (#1178)", Ordered, func() {
	var huge, large string

	BeforeAll(func() {
		huge = patternConfigCheckout(patternFileBytes)
		large = patternConfigCheckout(900 << 10)
	})

	DescribeTable("the scan returns promptly, does not crash, and still analyses the source",
		func(repo func() string, mode string, analysed int) {
			checkout := repo()
			Expect(os.WriteFile(filepath.Join(checkout, "src/branchy.ts"), []byte(branchyFunction+"export const edited = 1;\n"), 0o644)).To(Succeed())
			run := runUntrusted(checkout, "codesignal", "--"+mode, "--no-interactive", "--format=json")

			Expect(run.timedOut).To(BeFalse(), "the scan did not return within %s", untrustedReadLimit)
			Expect(string(run.stderr)).NotTo(ContainSubstring("fatal error"), "the scan crashed: %.300s", run.stderr)
			Expect(run.exitCode).To(BeZero(), "stderr: %.300s", run.stderr)
			Expect(run.report.Summary.FilesAnalyzed).To(BeNumerically(">=", analysed))
		},
		Entry("--baseline, a tsconfig.json of 31 MiB of patterns", func() string { return huge }, "baseline", 200),
		Entry("--worktree, a tsconfig.json of 31 MiB of patterns", func() string { return huge }, "worktree", 1),
		Entry("--baseline, a tsconfig.json of 900 KiB of patterns", func() string { return large }, "baseline", 200),
	)
})

var _ = Describe("coach codesignal labels files by a tsconfig between 1 MiB and the snapshot readers' limit (#1178)", func() {
	It("labels a file the config selects production, as it does for a small config", func() {
		repo := newTempGitRepo()
		commitFiles(repo, map[string]string{"src/branchy.ts": branchyFunction})
		padded := `{"include":["src"],"pad":"` + strings.Repeat("x", 2<<20) + `"}`
		Expect(os.WriteFile(filepath.Join(repo, "tsconfig.json"), []byte(padded), 0o644)).To(Succeed())
		runGitInRepo(repo, "add", "-A")
		runGitInRepo(repo, "commit", "-q", "-m", "a tsconfig of 2 MiB")

		run := runUntrusted(repo, "codesignal", "--baseline", "--no-interactive", "--format=json")

		Expect(run.exitCode).To(BeZero(), "stderr: %.300s", run.stderr)
		var scopes []string
		for _, signal := range run.report.Signals {
			scopes = append(scopes, signal.SourceScope)
		}
		Expect(scopes).NotTo(BeEmpty(), "the branchy function raises a signal: %.400s", run.stdout)
		Expect(scopes).To(HaveEach("production"), "the config selects src")
	})
})

var _ = Describe("coach codesignal labels files by a tsconfig that lists thousands of literal files (#1178)", func() {
	It("labels a file the config names production, as it does for a short list", func() {
		repo := newTempGitRepo()
		files := map[string]string{"src/branchy.ts": branchyFunction}
		listed := []string{"src/branchy.ts"}
		for i := 0; i < 5000; i++ {
			name := fmt.Sprintf("lib/f%04d.ts", i)
			files[name] = fmt.Sprintf("export const f%d = %d;\n", i, i)
			listed = append(listed, name)
		}
		listing, err := json.Marshal(map[string][]string{"files": listed})
		Expect(err).NotTo(HaveOccurred())
		files["tsconfig.json"] = string(listing)
		commitFiles(repo, files)

		run := runUntrusted(repo, "codesignal", "--baseline", "--no-interactive", "--format=json")

		Expect(run.exitCode).To(BeZero(), "stderr: %.300s", run.stderr)
		var scopes []string
		for _, signal := range run.report.Signals {
			scopes = append(scopes, signal.SourceScope)
		}
		Expect(scopes).NotTo(BeEmpty(), "the branchy function raises a signal: %.400s", run.stdout)
		Expect(scopes).To(HaveEach("production"), "the config names src/branchy.ts")
	})
})
