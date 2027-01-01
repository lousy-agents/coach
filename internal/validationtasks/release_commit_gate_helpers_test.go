package validationtasks

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const (
	releaseCommitGateScript = "verify-release-commit.sh"
	gateRepository          = "lousy-agents/coach"
	gateTag                 = "v9.9.9"
)

// fakeGitHubCLI stands in for `gh api`: it serves the runs listing and each
// run's jobs listing from files, logs every call, and fails on request so the
// script's fail-closed path can be driven.
const fakeGitHubCLI = `#!/bin/sh
printf '%s\n' "$*" >>"$FAKE_GH_LOG"
[ "$1" = api ] || { echo "fake gh: unexpected command $1" >&2; exit 2; }
[ -z "$FAKE_GH_FAIL" ] || { echo "fake gh: HTTP 502" >&2; exit 1; }
case "$2" in
*/actions/workflows/ci.yml/runs\?*) cat "$FAKE_GH_DIR/runs.json" ;;
*/actions/runs/*/jobs\?*)
  id="${2#*/actions/runs/}"
  id="${id%%/*}"
  [ -f "$FAKE_GH_DIR/jobs-$id.json" ] || { echo "fake gh: HTTP 404" >&2; exit 1; }
  cat "$FAKE_GH_DIR/jobs-$id.json" ;;
*) echo "fake gh: unexpected path $2" >&2; exit 2 ;;
esac
`

type ciRun map[string]any

type gateJob struct {
	Name       string `json:"name"`
	Conclusion string `json:"conclusion"`
}

type gateFixture struct {
	root, origin, clone, ghDir, ghLog, output string
	mainSHA, sideSHA                          string
	runs                                      []ciRun
	jobs                                      map[int][]gateJob
	ghFails                                   bool
	extraEnv                                  []string
}

type gateResult struct {
	output  string
	err     error
	ghCalls []string
	written string
}

func qualifyingRun(id int, sha string) ciRun {
	return ciRun{
		"id":              id,
		"head_sha":        sha,
		"path":            ".github/workflows/ci.yml",
		"status":          "completed",
		"conclusion":      "success",
		"event":           "push",
		"head_branch":     "main",
		"head_repository": map[string]any{"full_name": gateRepository},
		"html_url":        fmt.Sprintf("https://github.com/%s/actions/runs/%d", gateRepository, id),
	}
}

func (r ciRun) with(key string, value any) ciRun {
	copied := ciRun{}
	for k, v := range r {
		copied[k] = v
	}
	copied[key] = value
	return copied
}

func passingStatus() []gateJob {
	return []gateJob{{Name: "verify", Conclusion: "success"}, {Name: "status", Conclusion: "success"}}
}

func gitIn(dir string, args ...string) string {
	GinkgoHelper()
	command := exec.Command("git", args...)
	command.Dir = dir
	command.Env = append(os.Environ(),
		"GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL="+os.DevNull,
		"GIT_AUTHOR_NAME=gate", "GIT_AUTHOR_EMAIL=gate@example.invalid",
		"GIT_COMMITTER_NAME=gate", "GIT_COMMITTER_EMAIL=gate@example.invalid",
	)
	out, err := command.CombinedOutput()
	Expect(err).NotTo(HaveOccurred(), "git %s:\n%s", strings.Join(args, " "), out)
	return strings.TrimSpace(string(out))
}

func commitFile(dir, name, content string) string {
	GinkgoHelper()
	Expect(os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644)).To(Succeed())
	gitIn(dir, "add", name)
	gitIn(dir, "commit", "--quiet", "--no-gpg-sign", "-m", name)
	return gitIn(dir, "rev-parse", "HEAD")
}

// newGateFixture builds an origin whose main holds one commit and whose
// `side` branch holds a second commit that never reached main, then clones it
// the way the release checkout does. Each spec tags one of the two commits and
// checks it out before running the script.
func newGateFixture() *gateFixture {
	GinkgoHelper()
	root := GinkgoT().TempDir()
	fixture := &gateFixture{
		root:   root,
		origin: filepath.Join(root, "origin.git"),
		clone:  filepath.Join(root, "clone"),
		ghDir:  filepath.Join(root, "gh"),
		ghLog:  filepath.Join(root, "gh.log"),
		output: filepath.Join(root, "github_output"),
		jobs:   map[int][]gateJob{},
	}
	seed := filepath.Join(root, "seed")
	Expect(os.MkdirAll(seed, 0o755)).To(Succeed())
	Expect(os.MkdirAll(filepath.Join(fixture.ghDir, "bin"), 0o755)).To(Succeed())
	gitIn(root, "init", "--quiet", "--bare", fixture.origin)
	gitIn(seed, "init", "--quiet", "--initial-branch=main")
	fixture.mainSHA = commitFile(seed, "main.txt", "on main\n")
	gitIn(seed, "switch", "--quiet", "-c", "side")
	fixture.sideSHA = commitFile(seed, "side.txt", "never merged\n")
	gitIn(seed, "push", "--quiet", fixture.origin, "main", "side")
	gitIn(root, "clone", "--quiet", fixture.origin, fixture.clone)
	Expect(os.WriteFile(filepath.Join(fixture.ghDir, "bin", "gh"), []byte(fakeGitHubCLI), 0o755)).To(Succeed())
	return fixture
}

func (f *gateFixture) tagAndCheckout(sha string, annotated bool) {
	GinkgoHelper()
	if annotated {
		gitIn(f.clone, "tag", "--no-sign", "-a", "-m", gateTag, gateTag, sha)
	} else {
		gitIn(f.clone, "tag", gateTag, sha)
	}
	gitIn(f.clone, "checkout", "--quiet", "--detach", "refs/tags/"+gateTag)
}

func (f *gateFixture) run(ref string) gateResult {
	GinkgoHelper()
	runs, err := json.Marshal(map[string]any{"total_count": len(f.runs), "workflow_runs": f.runs})
	Expect(err).NotTo(HaveOccurred())
	Expect(os.WriteFile(filepath.Join(f.ghDir, "runs.json"), runs, 0o644)).To(Succeed())
	for id, jobs := range f.jobs {
		listing, err := json.Marshal(map[string]any{"total_count": len(jobs), "jobs": jobs})
		Expect(err).NotTo(HaveOccurred())
		Expect(os.WriteFile(filepath.Join(f.ghDir, fmt.Sprintf("jobs-%d.json", id)), listing, 0o644)).To(Succeed())
	}

	script, err := filepath.Abs(filepath.Join("..", "..", ".github", "scripts", releaseCommitGateScript))
	Expect(err).NotTo(HaveOccurred())
	command := exec.Command(script, ref)
	command.Dir = f.clone
	command.Env = append(os.Environ(),
		"PATH="+filepath.Join(f.ghDir, "bin")+string(os.PathListSeparator)+os.Getenv("PATH"),
		"GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL="+os.DevNull,
		"GITHUB_REPOSITORY="+gateRepository,
		"GITHUB_OUTPUT="+f.output,
		"FAKE_GH_DIR="+f.ghDir,
		"FAKE_GH_LOG="+f.ghLog,
		"FAKE_GH_FAIL="+map[bool]string{true: "1"}[f.ghFails],
	)
	command.Env = append(command.Env, f.extraEnv...)
	out, runErr := command.CombinedOutput()

	result := gateResult{output: string(out), err: runErr}
	if log, err := os.ReadFile(f.ghLog); err == nil {
		result.ghCalls = strings.Split(strings.TrimSpace(string(log)), "\n")
	}
	if written, err := os.ReadFile(f.output); err == nil {
		result.written = string(written)
	}
	return result
}
