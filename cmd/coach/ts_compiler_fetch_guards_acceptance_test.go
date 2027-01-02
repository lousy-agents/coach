package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// nodeOnlyPath is a directory holding the host's node and git and nothing else, so no npm is on it.
func nodeOnlyPath() string {
	GinkgoHelper()
	dir := GinkgoT().TempDir()
	for _, name := range []string{"node", "git"} {
		Expect(os.Symlink(onPath(name), filepath.Join(dir, name))).To(Succeed())
	}
	return dir
}

func onPath(name string) string {
	GinkgoHelper()
	found, err := exec.LookPath(name)
	Expect(err).NotTo(HaveOccurred())
	return found
}

func stubNPM(dir, script string) {
	GinkgoHelper()
	Expect(os.MkdirAll(dir, 0o755)).To(Succeed())
	Expect(os.WriteFile(filepath.Join(dir, "npm"), []byte("#!/bin/sh\n"+script+"\n"), 0o755)).To(Succeed())
}

var _ = Describe("how coach fetches the TypeScript compiler it runs", Label("ts-project-backend"), func() {
	var repo string

	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
		repo = repositoryWithPolicyRoots(".")
		installRealTypescriptCompiler(repo, true)
		GinkgoT().Setenv("XDG_CACHE_HOME", GinkgoT().TempDir())
	})

	scan := func(path string) (string, string, int) {
		env := append(os.Environ(), "PATH="+path)
		stdout, stderr, exitCode := runCoachBinary(commandPath, repo, env, []string{"codesignal", "--baseline", "--project-config", "project.json", "--project-language", "typescript"}...)
		return string(stdout), string(stderr), exitCode
	}

	It("exits 2 with no report and names the oldest npm when PATH has none", func() {
		stdout, stderr, exitCode := scan(nodeOnlyPath())

		Expect(exitCode).To(Equal(2), "stderr: %s", stderr)
		Expect(stdout).To(BeEmpty())
		Expect(stderr).To(ContainSubstring("typescript_fetch_failed: coach needs npm 8.14.0 or later on PATH"))
	})

	It("never runs an npm that the scanned repository supplies on PATH", func() {
		marker := filepath.Join(GinkgoT().TempDir(), "ran")
		stubNPM(filepath.Join(repo, "node_modules", ".bin"), ": > "+marker)
		path := filepath.Join(repo, "node_modules", ".bin") + string(os.PathListSeparator) + nodeOnlyPath()

		_, stderr, exitCode := scan(path)

		Expect(marker).NotTo(BeAnExistingFile())
		Expect(exitCode).To(Equal(2), "stderr: %s", stderr)
	})

	It("exits 2 and names the version found when npm is too old", func() {
		dir := nodeOnlyPath()
		stubNPM(dir, "echo 6.14.18")

		_, stderr, exitCode := scan(dir)

		Expect(exitCode).To(Equal(2), "stderr: %s", stderr)
		Expect(stderr).To(ContainSubstring("npm 6.14.18"))
		Expect(stderr).To(ContainSubstring("8.14.0 or later"))
	})

	It("exits 2 with one next step when nothing is cached and npm is offline", func() {
		GinkgoT().Setenv("npm_config_offline", "true")
		GinkgoT().Setenv("npm_config_cache", GinkgoT().TempDir())

		stdout, stderr, exitCode := scan(os.Getenv("PATH"))

		Expect(exitCode).To(Equal(2), "stderr: %s", stderr)
		Expect(stdout).To(BeEmpty())
		Expect(stderr).To(ContainSubstring("typescript_fetch_failed: npm could not fetch TypeScript"))
	})

	It("does not take a registry from the repository's .npmrc", func() {
		writeWorktreeFile(repo, ".npmrc", "registry=http://127.0.0.1:1/\n")
		GinkgoT().Setenv("npm_config_cache", GinkgoT().TempDir())

		stdout, stderr, exitCode := scan(os.Getenv("PATH"))

		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		Expect(stdout).To(ContainSubstring("project coverage: complete"))
	})

	It("does not take npm settings that a surrounding npm run exported from the repository", func() {
		GinkgoT().Setenv("npm_command", "run-script")
		GinkgoT().Setenv("npm_config_registry", "http://127.0.0.1:1/")
		GinkgoT().Setenv("npm_config_cache", GinkgoT().TempDir())

		_, stderr, exitCode := scan(os.Getenv("PATH"))

		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
	})

	It("says on stderr that it is downloading on first use only", func() {
		_, first, _ := scan(os.Getenv("PATH"))
		_, second, _ := scan(os.Getenv("PATH"))

		Expect(strings.Count(first, "downloading TypeScript")).To(Equal(1), "stderr: %s", first)
		Expect(second).NotTo(ContainSubstring("downloading TypeScript"))
	})
})
