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
		repo = newTempGitRepo()
		commitFiles(repo, map[string]string{"go.mod": "module x\n\ngo 1.25\n", "main.go": "package main\n\nfunc main() {}\n"})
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

	DescribeTable("never runs one from the repository when the home directory lies in it",
		func(home string) {
			bin := filepath.Join(repo, "tools")
			recordingGit(bin, ran)

			stderr, _ := scanFrom(repo, searchPath(bin, host()), []string{"HOME=" + filepath.Join(repo, home)}, "--baseline")

			Expect(ran).NotTo(BeAnExistingFile(), "stderr: %s", stderr)
		},
		Entry("as its root", "."),
		Entry("as a directory below it", ".home"),
	)

	It("never runs one when GIT_DIR and GIT_WORK_TREE say where the repository is", func() {
		gitDir := filepath.Join(GinkgoT().TempDir(), "store")
		Expect(os.Rename(filepath.Join(repo, ".git"), gitDir)).To(Succeed())
		bin := filepath.Join(repo, "tools")
		recordingGit(bin, ran)

		stderr, _ := scanFrom(repo, searchPath(bin, host()), []string{"GIT_DIR=" + gitDir, "GIT_WORK_TREE=" + repo}, "--baseline")

		Expect(ran).NotTo(BeAnExistingFile(), "stderr: %s", stderr)
	})

	It("never runs one from a sibling worktree of a bare repository", func() {
		base := GinkgoT().TempDir()
		bare, first, second := filepath.Join(base, "bare.git"), filepath.Join(base, "a"), filepath.Join(base, "b")
		runGitInRepo(repo, "clone", "--quiet", "--bare", ".", bare)
		runGitInRepo(bare, "worktree", "add", "--detach", first)
		runGitInRepo(bare, "worktree", "add", "--detach", second)
		bin := filepath.Join(second, "tools")
		recordingGit(bin, ran)

		stderr, _ := scanFrom(first, searchPath(bin, host()), nil, "--baseline")

		Expect(ran).NotTo(BeAnExistingFile(), "stderr: %s", stderr)
	})

	It("never runs one from a repository that the scanned one is nested in", func() {
		inner := filepath.Join(repo, "vendored")
		commitFilesIn := map[string]string{"go.mod": "module y\n\ngo 1.25\n", "main.go": "package main\n\nfunc main() {}\n"}
		runGitInRepo(repo, "init", "--quiet", inner)
		commitFiles(inner, commitFilesIn)
		bin := filepath.Join(repo, "tools")
		recordingGit(bin, ran)

		stderr, _ := scanFrom(inner, searchPath(bin, host()), nil, "--baseline")

		Expect(ran).NotTo(BeAnExistingFile(), "stderr: %s", stderr)
	})

	It("never runs a C compiler that an outside directory links into the repository", func() {
		bin := filepath.Join(repo, "tools")
		recordingGit(bin, ran)
		outside := GinkgoT().TempDir()
		Expect(os.Symlink(filepath.Join(bin, "git"), filepath.Join(outside, "gcc"))).To(Succeed())
		path := searchPath(outside, host())
		recorded := filepath.Join(GinkgoT().TempDir(), "path")
		wrapper := GinkgoT().TempDir()
		recordingGit(wrapper, recorded)

		scanFrom(repo, searchPath(wrapper, path), nil, "--baseline")

		got, err := os.ReadFile(recorded)
		Expect(err).NotTo(HaveOccurred())
		Expect(string(got)).NotTo(ContainSubstring(outside))
	})

	DescribeTable("does not run a Go package driver that the repository supplies",
		func(onSearchPath bool) {
			repo = noSourcesRepo(netHTTPHandlerFile)
			driver := filepath.Join(repo, "tools", "gopackagesdriver")
			writeExecutable(driver, ": > '"+ran+"'\necho '{\"NotHandled\":true}'")
			path, env := searchPath(filepath.Dir(onPath("go")), host()), []string{"GOPACKAGESDRIVER=" + driver}
			if onSearchPath {
				outside := GinkgoT().TempDir()
				Expect(os.Symlink(driver, filepath.Join(outside, "gopackagesdriver"))).To(Succeed())
				path, env = searchPath(outside, path), nil
			}

			stderr, _ := scanFrom(repo, path, env, "--baseline", "--project-config", "project.json")

			Expect(ran).NotTo(BeAnExistingFile(), "stderr: %s", stderr)
		},
		Entry("named by GOPACKAGESDRIVER", false),
		Entry("found on PATH through a link", true),
	)

	It("does not hand a NODE_PATH that leads into the repository to the programs it starts", func() {
		outside := GinkgoT().TempDir()
		writeExecutable(filepath.Join(outside, "git"), "printf '%s\\n' \"modules=$NODE_PATH\" >> '"+ran+"'\nexec '"+onPath("git")+"' \"$@\"")

		stderr, exitCode := scanFrom(repo, searchPath(outside, host()), []string{"NODE_PATH=" + filepath.Join(repo, "node_modules")}, "--baseline")

		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		recorded, err := os.ReadFile(ran)
		Expect(err).NotTo(HaveOccurred())
		Expect(string(recorded)).NotTo(ContainSubstring(repo))
	})

	It("keeps the person's tools when their home directory is a repository the scanned one lies in", func() {
		home := GinkgoT().TempDir()
		runGitInRepo(repo, "init", "--quiet", home)
		inner := filepath.Join(home, "project")
		runGitInRepo(repo, "clone", "--quiet", ".", inner)
		tools := filepath.Join(home, "sdk", "bin")
		recordingGit(tools, ran)

		stderr, exitCode := scanFrom(inner, searchPath(tools, host()), []string{"HOME=" + home}, "--baseline")

		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		Expect(ran).To(BeAnExistingFile())
	})

	DescribeTable("removes a variable that names a file of the repository",
		func(name string, value func(repo, link string) string, removed bool) {
			link := filepath.Join(GinkgoT().TempDir(), "link")
			Expect(os.Symlink(repo, link)).To(Succeed())
			outside := GinkgoT().TempDir()
			writeExecutable(filepath.Join(outside, "git"), "printf '%s\\n' \"set=${"+name+"+yes}\" >> '"+ran+"'\nexec '"+onPath("git")+"' \"$@\"")

			stderr, exitCode := scanFrom(repo, searchPath(outside, host()), []string{name + "=" + value(repo, link)}, "--baseline")

			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			recorded, err := os.ReadFile(ran)
			Expect(err).NotTo(HaveOccurred())
			first, _, _ := strings.Cut(string(recorded), "\n")
			Expect(first == "set=").To(Equal(removed), "the first git saw %q", first)
		},
		Entry("in quotes", "CC", func(repo, _ string) string { return "'" + repo + "/tools/cc'" }, true),
		Entry("as a relative go environment file", "GOENV", func(_, _ string) string { return "go.env" }, true),
		Entry("through a link", "CC", func(_, link string) string { return link + "/tools/cc" }, true),
		Entry("after a flag", "CGO_CFLAGS", func(repo, _ string) string { return "-O2 -B" + repo + "/tools" }, true),
		Entry("as a cache program", "GOCACHEPROG", func(repo, _ string) string { return repo + "/tools/cacheprog" }, true),
		Entry("but keeps one beside it with the same prefix", "GOENV", func(repo, _ string) string { return repo + "-tools/goenv" }, false),
	)

	It("removes a variable whose path into a repository has a space in it", func() {
		spaced := filepath.Join(GinkgoT().TempDir(), "my repo")
		runGitInRepo(repo, "clone", "--quiet", ".", spaced)
		outside := GinkgoT().TempDir()
		writeExecutable(filepath.Join(outside, "git"), "printf '%s\\n' \"set=${CC+yes}\" >> '"+ran+"'\nexec '"+onPath("git")+"' \"$@\"")

		stderr, exitCode := scanFrom(spaced, searchPath(outside, host()), []string{"CC=" + spaced + "/tools/cc"}, "--baseline")

		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		recorded, err := os.ReadFile(ran)
		Expect(err).NotTo(HaveOccurred())
		Expect(string(recorded)).To(HavePrefix("set=\n"))
	})

	It("removes a flag that names a directory of a repository whose path has a space in it", func() {
		spaced := filepath.Join(GinkgoT().TempDir(), "my repo")
		runGitInRepo(repo, "clone", "--quiet", ".", spaced)
		outside := GinkgoT().TempDir()
		writeExecutable(filepath.Join(outside, "git"), "printf '%s\\n' \"set=${CGO_CFLAGS+yes}\" >> '"+ran+"'\nexec '"+onPath("git")+"' \"$@\"")

		stderr, exitCode := scanFrom(spaced, searchPath(outside, host()), []string{"CGO_CFLAGS=-I/usr/include -B" + spaced + "/tools"}, "--baseline")

		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		recorded, err := os.ReadFile(ran)
		Expect(err).NotTo(HaveOccurred())
		Expect(string(recorded)).To(HavePrefix("set=\n"))
	})

	It("runs no Go package driver from outside the repository either, because one can run what the repository says", func() {
		repo = noSourcesRepo(netHTTPHandlerFile)
		driver := filepath.Join(GinkgoT().TempDir(), "gopackagesdriver")
		writeExecutable(driver, ": > '"+ran+"'\necho '{\"NotHandled\":true}'")

		stderr, _ := scanFrom(repo, searchPath(filepath.Dir(onPath("go")), host()), []string{"GOPACKAGESDRIVER=" + driver}, "--baseline", "--project-config", "project.json")

		Expect(ran).NotTo(BeAnExistingFile(), "stderr: %s", stderr)
	})

	It("finds npm in the person's own directory when their home is the scanned repository", Label("ts-project-backend"), func() {
		skipWithoutRealTypeScriptCompiler()
		project := repositoryWithPolicyRoots(".")
		installRealTypescriptCompiler(project, true)
		bin := filepath.Join(project, ".local", "bin")
		writeExecutable(filepath.Join(bin, "npm"), "echo 6.0.0")

		stderr, _ := scanFrom(project, searchPath(bin, nodeOnlyPath()), []string{"HOME=" + project, "XDG_CACHE_HOME=" + GinkgoT().TempDir()},
			"--baseline", "--project-config", "project.json", "--project-language", "typescript")

		Expect(stderr).To(ContainSubstring("npm 6.0.0"))
	})

	It("keeps a version manager's directory in a dotfiles home, whose npm is a link into node_modules", func() {
		bin := filepath.Join(repo, ".nvm", "versions", "node", "v24", "bin")
		cli := filepath.Join(repo, ".nvm", "versions", "node", "v24", "lib", "node_modules", "npm", "bin", "npm-cli.js")
		writeExecutable(cli, "true")
		recordingGit(bin, ran)
		Expect(os.Symlink(cli, filepath.Join(bin, "npm"))).To(Succeed())

		stderr, exitCode := scanFrom(repo, searchPath(bin, host()), []string{"HOME=" + repo}, "--baseline")

		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		Expect(ran).To(BeAnExistingFile())
	})

	It("finds the worktrees of a repository whose path reads as a pattern", func() {
		odd := filepath.Join(GinkgoT().TempDir(), "w[1]", "repo")
		runGitInRepo(repo, "clone", "--quiet", ".", odd)
		linked := filepath.Join(GinkgoT().TempDir(), "linked")
		runGitInRepo(odd, "worktree", "add", "--detach", linked)
		bin := filepath.Join(linked, "tools")
		recordingGit(bin, ran)

		stderr, _ := scanFrom(odd, searchPath(bin, host()), nil, "--baseline")

		Expect(ran).NotTo(BeAnExistingFile(), "stderr: %s", stderr)
	})

	It("never runs a swig that an outside directory links into the repository", func() {
		recordingGit(filepath.Join(repo, "tools"), ran)
		outside := GinkgoT().TempDir()
		Expect(os.Symlink(filepath.Join(repo, "tools", "git"), filepath.Join(outside, "swig"))).To(Succeed())
		wrapper, recorded := GinkgoT().TempDir(), filepath.Join(GinkgoT().TempDir(), "path")
		recordingGit(wrapper, recorded)

		scanFrom(repo, searchPath(wrapper, outside, host()), nil, "--baseline")

		got, err := os.ReadFile(recorded)
		Expect(err).NotTo(HaveOccurred())
		Expect(string(got)).NotTo(ContainSubstring(outside))
	})
})
