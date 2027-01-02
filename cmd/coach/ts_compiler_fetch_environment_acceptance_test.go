package main

import (
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("what a surrounding tool and an earlier scan leave behind cannot change the compiler coach runs", Label("ts-project-backend"), func() {
	var repo, cache string

	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
		repo = repositoryWithPolicyRoots(".")
		installRealTypescriptCompiler(repo, true)
		cache = GinkgoT().TempDir()
		GinkgoT().Setenv("XDG_CACHE_HOME", cache)
	})

	scan := func(extra ...string) (string, string, int) {
		env := append(os.Environ(), extra...)
		stdout, stderr, exitCode := runCoachBinary(commandPath, repo, env, "codesignal", "--baseline", "--project-config", "project.json", "--project-language", "typescript")
		return string(stdout), string(stderr), exitCode
	}

	DescribeTable("under npm, a config file that the repository's .npmrc names is not read",
		func(variable string) {
			writeWorktreeFile(repo, "elsewhere.npmrc", "registry=http://127.0.0.1:1/\n")
			// An empty HOME leaves npm no cached package, so the registry it asks decides the outcome.
			_, stderr, exitCode := scan("npm_command=run-script", "HOME="+GinkgoT().TempDir(),
				variable+"="+filepath.Join(repo, "elsewhere.npmrc"))

			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		},
		Entry("globalconfig", "npm_config_globalconfig"),
		Entry("userconfig", "npm_config_userconfig"),
	)

	It("does not load a module that NODE_OPTIONS names into npm", func() {
		marker := filepath.Join(GinkgoT().TempDir(), "ran")
		writeWorktreeFile(repo, "hook.cjs", "if (String(process.argv[1]).includes('npm')) require('fs').writeFileSync("+`"`+marker+`"`+", '')\n")

		_, stderr, exitCode := scan("NODE_OPTIONS=--require " + filepath.Join(repo, "hook.cjs"))

		Expect(marker).NotTo(BeAnExistingFile())
		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
	})

	It("installs the native package even when the person's npm settings omit optional ones", func() {
		_, stderr, exitCode := scan("npm_config_omit=optional")

		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
	})

	It("does not hand NODE_PATH or a compile cache to npm", func() {
		seen := filepath.Join(GinkgoT().TempDir(), "seen")
		dir := nodeOnlyPath()
		stubNPM(dir, "echo \"path=$NODE_PATH cache=$NODE_COMPILE_CACHE\" >> '"+seen+"'\necho 6.0.0")

		scan("PATH="+dir, "NODE_PATH=/somewhere/modules", "NODE_COMPILE_CACHE=/somewhere/cache")

		recorded, err := os.ReadFile(seen)
		Expect(err).NotTo(HaveOccurred())
		Expect(string(recorded)).To(ContainSubstring("path= cache=\n"))
	})

	It("refuses a cache that another worktree of the repository holds", func() {
		linked := filepath.Join(GinkgoT().TempDir(), "linked")
		runGitInRepo(repo, "worktree", "add", "--detach", linked)

		_, stderr, exitCode := scan("XDG_CACHE_HOME=" + filepath.Join(linked, ".cache"))

		Expect(exitCode).To(Equal(2), "stderr: %s", stderr)
		Expect(filepath.Join(linked, ".cache", "coach")).NotTo(BeADirectory())
	})

	It("installs the packages even when the environment asks npm for the lockfile only", func() {
		_, stderr, exitCode := scan("npm_config_package_lock_only=true")

		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
	})

	DescribeTable("downloads the compiler again when the cached copy is damaged",
		func(damaged string) {
			_, stderr, exitCode := scan()
			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			matches, err := filepath.Glob(filepath.Join(cache, "coach", "typescript", "*", "node_modules", damaged))
			Expect(err).NotTo(HaveOccurred())
			Expect(matches).To(HaveLen(1))
			Expect(os.Truncate(matches[0], 0)).To(Succeed())

			stdout, stderr, exitCode := scan()

			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			Expect(stderr).To(ContainSubstring("downloading TypeScript"))
			Expect(stdout).To(ContainSubstring("project coverage: complete"))
		},
		Entry("the native binary", filepath.Join("@typescript", "typescript-*", "lib", "tsc")),
		Entry("the analyzer's API", filepath.Join("typescript", "dist", "api", "sync", "api.js")),
	)

	It("refuses a cache directory that does not exist yet and leads into the repository", func() {
		alias := filepath.Join(GinkgoT().TempDir(), "alias")
		Expect(os.Symlink(repo, alias)).To(Succeed())

		_, stderr, exitCode := scan("XDG_CACHE_HOME=" + filepath.Join(alias, ".cachex"))

		Expect(exitCode).To(Equal(2), "stderr: %s", stderr)
		Expect(filepath.Join(repo, ".cachex", "coach")).NotTo(BeADirectory())
	})

	It("exits 2 with a next step when the cache location is relative", func() {
		stdout, stderr, exitCode := scan("XDG_CACHE_HOME=relative")

		Expect(exitCode).To(Equal(2), "stderr: %s", stderr)
		Expect(stdout).To(BeEmpty())
		Expect(stderr).To(ContainSubstring("typescript_fetch_failed:"))
	})
})
