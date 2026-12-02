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
	env := []string{
		"HOME=" + home,
		"PATH=" + bin,
		"HTTP_PROXY=http://127.0.0.1:9", "HTTPS_PROXY=http://127.0.0.1:9", "NO_PROXY=",
	}
	if withMise {
		mise := requireRealMise()
		Expect(os.Symlink(mise, filepath.Join(bin, "mise"))).To(Succeed())
		data := filepath.Join(home, "mise-data")
		config := filepath.Join(home, "mise-config")
		tstestutil.StageMiseGlobalTypeScript(data, config)
		env = append(env, "MISE_DATA_DIR="+data, "MISE_CONFIG_DIR="+config, "MISE_CACHE_DIR="+filepath.Join(home, "mise-cache"), "MISE_OFFLINE=1")
	}
	return tsToolchain{env: env, home: home}
}

// requireRealMise returns the real mise binary. The pin must be read by real mise, because a stub cannot report the
// mise_global origin a user's scan reports. A host without mise skips; CI has it and a skip there fails the run.
func requireRealMise() string {
	path, err := exec.LookPath("mise")
	if err != nil {
		if os.Getenv("CI") != "" {
			Fail("mise is not on PATH in CI, so the global-pin route is not proven here: " + err.Error())
		}
		Skip("mise is not on PATH; the global-pin route is proven only with the real mise")
	}
	return path
}

func (t tsToolchain) run(repo string, args ...string) (stdout, stderr []byte, exitCode int) {
	return runCoachBinary(commandPath, repo, t.env, append([]string{"codesignal"}, args...)...)
}
