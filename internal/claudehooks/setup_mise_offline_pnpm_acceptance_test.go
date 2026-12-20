package claudehooks

import (
	"os"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const pnpmNpmBackendAlias = "[tool_alias]\npnpm = \"npm:pnpm\"\n"

var _ = Describe("setup-mise.sh installing pnpm through mise on a network that blocks GitHub", func() {
	var o offlineHook

	BeforeEach(func() {
		o = newOfflineHook(offlinePinsToml)
		o.preinstall("go", "1.26.5", "1.26.5")
		o.preinstall("bun", "1.5.0", "1.5.0")
	})

	expectSessionKeepsPATH := func(stdout, stderr string, err error) {
		Expect(err).NotTo(HaveOccurred(), "stderr: %s", stderr)
		Expect(stdout).To(BeEmpty(), "SessionStart stdout is injected into the conversation")
		Expect(o.envFileContents()).To(ContainSubstring(filepath.Join(o.home, ".local", "bin")))
	}

	When("pnpm is pinned and mise has not installed it yet", func() {
		It("points mise's pnpm at the npm backend before the first mise install, so that one install succeeds", func() {
			o.setMise(miseBehavior{bareInstall: "needs-alias"})

			stdout, stderr, err := o.run(o.project)

			expectSessionKeepsPATH(stdout, stderr, err)
			Expect(os.ReadFile(o.pnpmAliasFile())).To(BeEquivalentTo(pnpmNpmBackendAlias))
			Expect(dirNames(filepath.Dir(o.pnpmAliasFile()))).To(Equal([]string{"coach-cloud-pnpm.toml"}), "the alias is written whole, with no temporary file left beside it")
			Expect(o.bareInstalls()).To(Equal(1))
			Expect(o.npmCalls()).To(BeEmpty(), "pnpm comes from mise, not from the hook's own npm install")
			Expect(stderr).NotTo(ContainSubstring("installing go and node"))
		})
	})

	When("mise installed pnpm through the npm backend and a later session lost the config folder", func() {
		It("writes the alias again and runs mise install once", func() {
			o.setMise(miseBehavior{bareInstall: "ok"})
			o.preinstall("pnpm", "10.34.10", "10.34.10")

			stdout, stderr, err := o.run(o.project)

			expectSessionKeepsPATH(stdout, stderr, err)
			Expect(os.ReadFile(o.pnpmAliasFile())).To(BeEquivalentTo(pnpmNpmBackendAlias))
			Expect(o.bareInstalls()).To(Equal(1))
		})
	})

	When("the alias file already holds other content", func() {
		It("replaces it rather than appending, since a repeated [tool_alias] table does not parse", func() {
			o.setMise(miseBehavior{bareInstall: "ok"})
			Expect(os.MkdirAll(filepath.Dir(o.pnpmAliasFile()), 0755)).To(Succeed())
			Expect(os.WriteFile(o.pnpmAliasFile(), []byte(strings.Repeat(pnpmNpmBackendAlias, 2)), 0644)).To(Succeed())

			stdout, stderr, err := o.run(o.project)

			expectSessionKeepsPATH(stdout, stderr, err)
			Expect(os.ReadFile(o.pnpmAliasFile())).To(BeEquivalentTo(pnpmNpmBackendAlias))
			Expect(dirNames(filepath.Dir(o.pnpmAliasFile()))).To(Equal([]string{"coach-cloud-pnpm.toml"}))
		})
	})

	When("a folder stands where the alias file goes", func() {
		It("says so and leaves nothing inside that folder", func() {
			o.setMise(miseBehavior{bareInstall: "ok"})
			Expect(os.MkdirAll(o.pnpmAliasFile(), 0755)).To(Succeed())

			stdout, stderr, err := o.run(o.project)

			expectSessionKeepsPATH(stdout, stderr, err)
			Expect(stderr).To(ContainSubstring("could not point mise's pnpm at the npm backend"))
			Expect(dirNames(o.pnpmAliasFile())).To(BeEmpty())
			Expect(dirNames(filepath.Dir(o.pnpmAliasFile()))).To(Equal([]string{"coach-cloud-pnpm.toml"}))
		})
	})

	When("MISE_CONFIG_DIR names mise's config folder", func() {
		It("writes the alias into that folder's conf.d", func() {
			configDir := filepath.Join(o.tmp, "mise-config")

			stdout, stderr, err := o.run(o.project, "MISE_CONFIG_DIR="+configDir, "XDG_CONFIG_HOME="+filepath.Join(o.tmp, "xdg"))

			expectSessionKeepsPATH(stdout, stderr, err)
			Expect(os.ReadFile(filepath.Join(configDir, "conf.d", "coach-cloud-pnpm.toml"))).To(BeEquivalentTo(pnpmNpmBackendAlias))
			Expect(o.pnpmAliasFile()).NotTo(BeAnExistingFile())
		})
	})

	When("only XDG_CONFIG_HOME is set", func() {
		It("writes the alias into mise's folder under it", func() {
			xdg := filepath.Join(o.tmp, "xdg")

			stdout, stderr, err := o.run(o.project, "XDG_CONFIG_HOME="+xdg)

			expectSessionKeepsPATH(stdout, stderr, err)
			Expect(os.ReadFile(filepath.Join(xdg, "mise", "conf.d", "coach-cloud-pnpm.toml"))).To(BeEquivalentTo(pnpmNpmBackendAlias))
			Expect(o.pnpmAliasFile()).NotTo(BeAnExistingFile())
		})
	})

	When("mise.toml does not pin pnpm", func() {
		It("writes no alias", func() {
			o = newOfflineHook(strings.Replace(offlinePinsToml, "pnpm = \"10.34.10\"\n", "", 1))
			o.setMise(miseBehavior{bareInstall: "ok"})

			stdout, stderr, err := o.run(o.project)

			expectSessionKeepsPATH(stdout, stderr, err)
			Expect(o.pnpmAliasFile()).NotTo(BeAnExistingFile())
		})
	})

	When("the alias cannot be written", func() {
		BeforeEach(func() {
			Expect(os.MkdirAll(filepath.Join(o.home, ".config", "mise"), 0755)).To(Succeed())
			Expect(os.WriteFile(filepath.Join(o.home, ".config", "mise", "conf.d"), nil, 0644)).To(Succeed())
		})

		It("says so, still runs mise install and still writes the session PATH", func() {
			o.setMise(miseBehavior{bareInstall: "ok"})

			stdout, stderr, err := o.run(o.project)

			expectSessionKeepsPATH(stdout, stderr, err)
			Expect(stderr).To(ContainSubstring("could not point mise's pnpm at the npm backend"))
			Expect(o.bareInstalls()).To(Equal(1))
		})
	})
})

func dirNames(dir string) []string {
	entries, err := os.ReadDir(dir)
	Expect(err).NotTo(HaveOccurred())
	names := []string{}
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}
