package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/internal/tstestutil"
)

const nextScaffoldVersion = "16.4.6"

const nextScaffoldDirectory = scaffoldRoot + "/create-next-app-" + nextScaffoldVersion + "-app-router"

// nextScaffoldSources is the TypeScript the scaffold lists, by hand from its tsconfig.json (include next-env.d.ts, **/*.ts,
// **/*.tsx, **/*.mts) and its files: the app router's layout and page, and next.config.ts. next-env.d.ts is a declaration
// file, and eslint.config.mjs is JavaScript the include does not name.
var nextScaffoldSources = []string{"app/layout.tsx", "app/page.tsx", "next.config.ts"}

const nextRootsPolicy = `{"schema_version":"1","roots":["."]}` + "\n"

const nextAppLayerPolicy = `{"schema_version":"1","language":"typescript","roots":["."],"layers":[{"name":"app","prefixes":["app"]}]}` + "\n"

const nextLayersPolicy = `{"schema_version":"1","language":"typescript","roots":["."],"layers":[{"name":"domain","prefixes":["app/domain"]},{"name":"ui","prefixes":["app/ui"]}],"forbidden_imports":[{"from":"domain","to":"ui"}]}` + "\n"

func readNextScaffoldManifest() scaffoldManifest {
	data, err := os.ReadFile(filepath.Join(nextScaffoldDirectory, "manifest.json"))
	Expect(err).NotTo(HaveOccurred(), "the committed Next.js scaffold has a manifest")
	var manifest scaffoldManifest
	Expect(json.Unmarshal(data, &manifest)).To(Succeed())
	return manifest
}

// nextScaffoldRepo commits the scaffold as generated with the policy and the extra files, and installs no compiler. The
// scaffold's own .gitignore ignores next-env.d.ts, which next dev and next build write, so a user's repository does not
// track it and neither does this one; the fixture directory keeps it because it is generator output.
func nextScaffoldRepo(policy string, extra map[string]string) string {
	files := scaffoldFiles(nextScaffoldDirectory)
	Expect(files[".gitignore"]).To(ContainSubstring("next-env.d.ts"), "the omission below is the scaffold's own")
	delete(files, "next-env.d.ts")
	files[coachConfigPath] = policy
	for name, contents := range extra {
		files[name] = contents
	}
	repo := newTempGitRepo()
	commitFiles(repo, files)
	return repo
}

// tsToolchain is the environment of a user who has node and git and, optionally, mise with a global pin of the compiler:
// a test HOME, a PATH of symlinks to exactly those tools, and no network (mise offline, and proxies that refuse).
type tsToolchain struct {
	env  []string
	home string
}

func newTSToolchain(withMise bool) tsToolchain {
	home := GinkgoT().TempDir()
	bin := GinkgoT().TempDir()
	for _, tool := range []string{"node", "git"} {
		path, err := exec.LookPath(tool)
		Expect(err).NotTo(HaveOccurred(), "%s is needed on PATH", tool)
		Expect(os.Symlink(path, filepath.Join(bin, tool))).To(Succeed())
	}
	giveFetchedCompiler(home)
	env := []string{
		"HOME=" + home,
		"PATH=" + bin,
		"HTTP_PROXY=http://127.0.0.1:9", "HTTPS_PROXY=http://127.0.0.1:9", "NO_PROXY=",
	}
	if withMise {
		env = append(env, stageGlobalMiseTypeScript(home, bin)...)
	}
	return tsToolchain{env: env, home: home}
}

// stageGlobalMiseTypeScript gives the test HOME a global mise pin of the repository's own compiler, the route a user is told to
// take (`mise use -g npm:typescript@<version>`), and returns the environment that makes real mise read it: the install tree is
// copied from js/semantics/node_modules/typescript and mise runs offline, so no network is used. The real mise binary is
// required, and its absence fails the spec: a stub cannot report the mise_global origin this route proves, and mise is a tool
// this repository pins.
func stageGlobalMiseTypeScript(home, bin string) []string {
	mise, err := exec.LookPath("mise")
	Expect(err).NotTo(HaveOccurred(), "the global-pin route is proven only with the real mise, which the repository's mise.toml pins: install it")
	Expect(os.Symlink(mise, filepath.Join(bin, "mise"))).To(Succeed())
	data := filepath.Join(home, "mise-data")
	config := filepath.Join(home, "mise-config")
	tstestutil.StageGlobalMiseTypeScript(data, config)
	return []string{"MISE_DATA_DIR=" + data, "MISE_CONFIG_DIR=" + config, "MISE_CACHE_DIR=" + filepath.Join(home, "mise-cache"), "MISE_OFFLINE=1"}
}

func (t tsToolchain) run(repo string, args ...string) (stdout, stderr []byte, exitCode int) {
	return runCoachBinary(commandPath, repo, t.env, append([]string{"codesignal"}, args...)...)
}
