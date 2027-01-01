package main

import (
	"os"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// recordingGit writes a git to dir that records the PATH it was run with in log and then is the host's git.
func recordingGit(dir, log string) {
	GinkgoHelper()
	writeExecutable(filepath.Join(dir, "git"), "printf '%s\\n' \"$PATH\" >> '"+log+"'\nexec '"+onPath("git")+"' \"$@\"")
}

func writeExecutable(name, script string) {
	GinkgoHelper()
	Expect(os.MkdirAll(filepath.Dir(name), 0o755)).To(Succeed())
	Expect(os.WriteFile(name, []byte("#!/bin/sh\n"+script+"\n"), 0o755)).To(Succeed())
}

func searchPath(entries ...string) string {
	return strings.Join(entries, string(os.PathListSeparator))
}

var _ = Describe("the programs coach starts when PATH reaches into the scanned repository", func() {
	var repo, ran string

	BeforeEach(func() {
		repo = repositoryWithPolicyRoots(".")
		ran = filepath.Join(GinkgoT().TempDir(), "ran")
	})

	scanFrom := func(dir, path string, extraEnv []string, args ...string) (string, int) {
		env := append(append(os.Environ(), "PATH="+path), extraEnv...)
		_, stderr, exitCode := runCoachBinary(commandPath, dir, env, append([]string{"codesignal"}, args...)...)
		return string(stderr), exitCode
	}

	host := func() string { return filepath.Dir(onPath("git")) }

	DescribeTable("never runs a git that the repository supplies",
		func(args ...string) {
			bin := filepath.Join(repo, "node_modules", ".bin")
			recordingGit(bin, ran)

			stderr, exitCode := scanFrom(repo, searchPath(bin, host()), nil, args...)

			Expect(ran).NotTo(BeAnExistingFile(), "stderr: %s", stderr)
			Expect(exitCode).NotTo(Equal(1), "stderr: %s", stderr)
		},
		Entry("in a baseline scan", "--baseline"),
		Entry("in a diff scan", "--base", "HEAD"),
		Entry("in a readiness check", "--check-project"),
	)

	It("never runs one from the repository root's directories when started in a subdirectory", func() {
		bin := filepath.Join(repo, "tools")
		recordingGit(bin, ran)
		sub := filepath.Join(repo, "sub")
		Expect(os.MkdirAll(sub, 0o755)).To(Succeed())

		stderr, _ := scanFrom(sub, searchPath(bin, host()), nil, "--baseline")

		Expect(ran).NotTo(BeAnExistingFile(), "stderr: %s", stderr)
	})

	It("never runs one reached through a directory link that leads into the repository", func() {
		bin := filepath.Join(repo, "tools")
		recordingGit(bin, ran)
		link := filepath.Join(GinkgoT().TempDir(), "link")
		Expect(os.Symlink(bin, link)).To(Succeed())

		stderr, _ := scanFrom(repo, searchPath(link, host()), nil, "--baseline")

		Expect(ran).NotTo(BeAnExistingFile(), "stderr: %s", stderr)
	})

	It("never runs one that is a link in an outside directory to a file in the repository", func() {
		bin := filepath.Join(repo, "tools")
		recordingGit(bin, ran)
		outside := GinkgoT().TempDir()
		Expect(os.Symlink(filepath.Join(bin, "git"), filepath.Join(outside, "git"))).To(Succeed())

		stderr, _ := scanFrom(repo, searchPath(outside, host()), nil, "--baseline")

		Expect(ran).NotTo(BeAnExistingFile(), "stderr: %s", stderr)
	})

	It("never runs one from the main worktree when it scans a linked worktree", func() {
		linked := filepath.Join(GinkgoT().TempDir(), "linked")
		runGitInRepo(repo, "worktree", "add", "--detach", linked)
		bin := filepath.Join(repo, "tools")
		recordingGit(bin, ran)

		stderr, _ := scanFrom(linked, searchPath(bin, host()), nil, "--baseline")

		Expect(ran).NotTo(BeAnExistingFile(), "stderr: %s", stderr)
	})

	It("never runs one from a linked worktree when it scans the main one", func() {
		linked := filepath.Join(GinkgoT().TempDir(), "linked")
		runGitInRepo(repo, "worktree", "add", "--detach", linked)
		bin := filepath.Join(linked, "tools")
		recordingGit(bin, ran)

		stderr, _ := scanFrom(repo, searchPath(bin, host()), nil, "--baseline")

		Expect(ran).NotTo(BeAnExistingFile(), "stderr: %s", stderr)
	})

	It("gives its children a PATH with no empty, relative or in-repository entry", func() {
		outside := GinkgoT().TempDir()
		recordingGit(outside, ran)
		path := searchPath("", "tools", ".", filepath.Join(repo, "node_modules", ".bin"), outside, host())

		stderr, exitCode := scanFrom(repo, path, nil, "--baseline")

		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		recorded, err := os.ReadFile(ran)
		Expect(err).NotTo(HaveOccurred())
		first, _, _ := strings.Cut(string(recorded), "\n")
		entries := filepath.SplitList(first)
		Expect(entries).To(ContainElement(outside))
		Expect(entries).To(HaveEach(Satisfy(filepath.IsAbs)))
		Expect(entries).NotTo(ContainElement(ContainSubstring(repo)))
	})

	It("exits 2 and says what to change when git is on PATH only inside the repository", func() {
		bin := filepath.Join(repo, "tools")
		recordingGit(bin, ran)

		stderr, exitCode := scanFrom(repo, bin, nil, "--baseline")

		Expect(exitCode).To(Equal(2), "stderr: %s", stderr)
		Expect(ran).NotTo(BeAnExistingFile())
		Expect(stderr).To(ContainSubstring("git is on PATH only inside the scanned repository"))
		Expect(stderr).To(ContainSubstring("install git outside the repository"))
	})

	It("does not hand a package manager's NODE_OPTIONS to the programs it starts", func() {
		outside := GinkgoT().TempDir()
		writeExecutable(filepath.Join(outside, "git"), "printf '%s\\n' \"options=$NODE_OPTIONS\" >> '"+ran+"'\nexec '"+onPath("git")+"' \"$@\"")

		stderr, exitCode := scanFrom(repo, searchPath(outside, host()), []string{"npm_command=exec", "NODE_OPTIONS=--require=./evil.js"}, "--baseline")

		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		recorded, err := os.ReadFile(ran)
		Expect(err).NotTo(HaveOccurred())
		Expect(string(recorded)).NotTo(ContainSubstring("evil"))
	})
})
