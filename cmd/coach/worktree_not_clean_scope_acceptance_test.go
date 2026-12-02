package main

import (
	"encoding/json"
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// worktree_not_clean says the report reflects the committed revision while the working tree holds changes the scan did not
// read. It lists every change a user could expect the scan to read, an untracked lockfile included, and says of a lockfile
// what it is and what to do, because Coach's own install remedy writes one.
var _ = Describe("worktree_not_clean lists the changes a user could expect the scan to read", func() {
	repoWithCommittedFiles := func() string {
		repo := newTempGitRepo()
		commitFile(repo, "package.json", `{"name":"example","version":"1.0.0"}`+"\n")
		commitFile(repo, "tsconfig.json", `{"compilerOptions":{}}`+"\n")
		commitFile(repo, "src/a.ts", "export const A = 1;\n")
		commitFile(repo, "data/fixtures.json", "{}\n")
		return repo
	}

	listed := func(repo string, extra ...string) string {
		args := append([]string{"codesignal", "--baseline", "--format=json", "--no-interactive"}, extra...)
		stdout, stderr, exitCode := runCoachBinary(commandPath, repo, nil, args...)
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

	DescribeTable("an untracked lockfile is listed, and the line says what it is and what to do",
		func(name string) {
			repo := repoWithCommittedFiles()
			write(repo, name, "left behind\n")

			message := listed(repo)

			Expect(message).To(ContainSubstring(name), "%s changes which package manager a scan finds", name)
			Expect(message).To(ContainSubstring("a lockfile an install writes: commit it"), "the line says what the file is and what to do: %s", message)
		},
		Entry("npm", "package-lock.json"),
		Entry("pnpm", "pnpm-lock.yaml"),
		Entry("yarn", "yarn.lock"),
		Entry("bun, text", "bun.lock"),
		Entry("bun, binary", "bun.lockb"),
		Entry("npm, in a nested package", "tools/package-lock.json"),
	)

	It("shows the lockfile, with the advice, when six other files are untracked too", func() {
		repo := repoWithCommittedFiles()
		for _, name := range []string{"a.txt", "b.txt", "c.txt", "d.txt", "e.txt", "f.txt"} {
			write(repo, name, "left behind\n")
		}
		write(repo, "package-lock.json", "{}\n")

		message := listed(repo)

		Expect(message).To(ContainSubstring("package-lock.json"), "the lockfile is listed first, ahead of the cut at five paths: %s", message)
		Expect(message).To(ContainSubstring("(a lockfile an install writes: commit it)"), "%s", message)
	})

	It("adds no lockfile advice when six untracked files show and none is a lockfile", func() {
		repo := repoWithCommittedFiles()
		for _, name := range []string{"a.txt", "b.txt", "c.txt", "d.txt", "e.txt", "f.txt"} {
			write(repo, name, "left behind\n")
		}

		Expect(listed(repo)).NotTo(ContainSubstring("lockfile"))
	})

	It("adds no lockfile advice to a line that lists no lockfile", func() {
		repo := repoWithCommittedFiles()
		write(repo, "NOTES.txt", "left behind\n")

		Expect(listed(repo)).NotTo(ContainSubstring("lockfile"))
	})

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
		Entry("an untracked jsconfig", func(repo string) { write(repo, "jsconfig.json", "{}\n") }, "jsconfig.json"),
		Entry("an untracked JavaScript source that a tsconfig with allowJs would include", func(repo string) { write(repo, "src/ui/extra.js", "export const X = 1;\n") }, "src/ui/extra.js"),
		Entry("an untracked go.mod", func(repo string) { write(repo, "go.mod", "module example\n") }, "go.mod"),
		Entry("an untracked file that is not a lockfile, whatever its name", func(repo string) { write(repo, "NOTES.txt", "left behind\n") }, "NOTES.txt"),
		Entry("an untracked package.json", func(repo string) { write(repo, "tools/package.json", "{}\n") }, "tools/package.json"),
		Entry("an untracked policy at the default path", func(repo string) {
			write(repo, ".lousy-agents/coach.json", `{"schema_version":"1","roots":["."]}`+"\n")
		}, ".lousy-agents/coach.json"),
	)

	It("lists an untracked policy at the path --project-config names", func() {
		repo := repoWithCommittedFiles()
		write(repo, "custom.json", `{"schema_version":"1","roots":["."]}`+"\n")

		Expect(listed(repo, "--project-config", "custom.json")).To(ContainSubstring("custom.json"))
	})
})
