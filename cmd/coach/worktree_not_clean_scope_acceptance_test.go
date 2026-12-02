package main

import (
	"encoding/json"
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// worktree_not_clean says the report reflects the committed revision while the working tree holds changes the scan did not
// read. It lists the changes that could be what the user expected the scan to read, and leaves out the files Coach's own
// install remedy leaves behind (gate 6): an untracked file that is neither a source nor a configuration the scan reads.
var _ = Describe("worktree_not_clean lists the changes a user could expect the scan to read", func() {
	repoWithCommittedFiles := func() string {
		repo := newTempGitRepo()
		commitFile(repo, "package.json", `{"name":"example","version":"1.0.0"}`+"\n")
		commitFile(repo, "tsconfig.json", `{"compilerOptions":{}}`+"\n")
		commitFile(repo, "src/a.ts", "export const A = 1;\n")
		commitFile(repo, "data/fixtures.json", "{}\n")
		return repo
	}

	listed := func(repo string) string {
		stdout, stderr, exitCode := runCoachBinary(commandPath, repo, nil, "codesignal", "--baseline", "--format=json", "--no-interactive")
		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		var report struct {
			Diagnostics []struct {
				Kind    string `json:"kind"`
				Message string `json:"message"`
			} `json:"diagnostics"`
		}
		Expect(json.Unmarshal(stdout, &report)).To(Succeed(), "stdout: %.300s", stdout)
		for _, diagnostic := range report.Diagnostics {
			if diagnostic.Kind == "worktree_not_clean" {
				return diagnostic.Message
			}
		}
		return ""
	}

	write := func(repo, name, contents string) {
		Expect(os.MkdirAll(filepath.Dir(filepath.Join(repo, name)), 0o755)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(repo, name), []byte(contents), 0o644)).To(Succeed())
	}

	DescribeTable("an untracked file that is neither a source nor a configuration the scan reads is not listed",
		func(name string) {
			repo := repoWithCommittedFiles()
			write(repo, name, "left behind\n")

			Expect(listed(repo)).To(BeEmpty(), "%s is not something the scan was expected to read", name)
		},
		Entry("a lockfile the install remedy wrote", "package-lock.json"),
		Entry("a notes file", "NOTES.txt"),
		Entry("a data file", "data/export.json"),
	)

	DescribeTable("a change a user could expect the scan to read is still listed",
		func(prepare func(repo string), name string) {
			repo := repoWithCommittedFiles()
			prepare(repo)

			Expect(listed(repo)).To(ContainSubstring(name), "%s is a change the scan did not read", name)
		},
		Entry("a tracked data file modified", func(repo string) { write(repo, "data/fixtures.json", `{"changed":true}`+"\n") }, "data/fixtures.json"),
		Entry("a tracked data file deleted", func(repo string) { Expect(os.Remove(filepath.Join(repo, "data/fixtures.json"))).To(Succeed()) }, "data/fixtures.json"),
		Entry("a lockfile that is staged, so tracked by the index", func(repo string) {
			write(repo, "package-lock.json", "{}\n")
			runGitInRepo(repo, "add", "package-lock.json")
		}, "package-lock.json"),
		Entry("an untracked tsconfig", func(repo string) { write(repo, "tsconfig.app.json", "{}\n") }, "tsconfig.app.json"),
		Entry("an untracked package.json", func(repo string) { write(repo, "tools/package.json", "{}\n") }, "tools/package.json"),
		Entry("an untracked policy at the default path", func(repo string) {
			write(repo, ".lousy-agents/coach.json", `{"schema_version":"1","roots":["."]}`+"\n")
		}, ".lousy-agents/coach.json"),
	)
})
