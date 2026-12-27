package validationtasks

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const (
	doctorSchemasBeforeTagScript = ".github/scripts/check-doctor-schemas-before-tag.sh"
	mergeQueuePrefix             = "refs/heads/gh-readonly-queue/main/"
	cutReleaseSkill              = ".agents/skills/cut-release/SKILL.md"
	tagHandoffPage               = ".agents/skills/cut-release/references/tag-handoff.md"
)

func (r releasedSchemaRepos) head() string {
	GinkgoHelper()
	return trimmed(r.git(r.clone, "rev-parse", "HEAD"))
}

// changeMainElsewhere commits change on origin's main as another person would: afterwards the clone is back at its
// commit, and its origin/main is still the old one.
func (r releasedSchemaRepos) changeMainElsewhere(change func()) {
	GinkgoHelper()
	before := r.head()
	change()
	r.commit()
	r.git(r.clone, "reset", "-q", "--hard", before)
	r.git(r.clone, "update-ref", "refs/remotes/origin/main", before)
}

// queue puts change into main's merge queue under name, as GitHub does: a branch on origin that starts from main's tip.
func (r releasedSchemaRepos) queue(name string, change func()) {
	GinkgoHelper()
	before := r.head()
	change()
	r.git(r.clone, "add", "-A")
	r.git(r.clone, "commit", "-q", "-m", name)
	r.git(r.clone, "push", "-q", "origin", "HEAD:"+mergeQueuePrefix+name)
	r.git(r.clone, "reset", "-q", "--hard", before)
}

func awkFailingOn(text string) []string {
	GinkgoHelper()
	return toolFailingOn("awk", text)
}

// toolFailingOn gives the environment in which tool crashes when one of its arguments holds text, and works otherwise.
func toolFailingOn(tool, text string) []string {
	GinkgoHelper()
	real, err := exec.LookPath(tool)
	Expect(err).NotTo(HaveOccurred())
	folder := GinkgoT().TempDir()
	fake := "#!/bin/sh\ncase \"$*\" in *\"$TOOL_FAILS_ON\"*) exit 3 ;; esac\nexec " + real + " \"$@\"\n"
	Expect(os.WriteFile(filepath.Join(folder, tool), []byte(fake), 0o755)).To(Succeed())
	return []string{"PATH=" + folder + string(os.PathListSeparator) + os.Getenv("PATH"), "TOOL_FAILS_ON=" + text}
}

func (r releasedSchemaRepos) checkBeforeTag(commit string) releasedSchemasRun {
	GinkgoHelper()
	return r.beforeTagIn(r.clone, commit)
}

func (r releasedSchemaRepos) beforeTagIn(dir, commit string, env ...string) releasedSchemasRun {
	GinkgoHelper()
	command := exec.Command(repositoryPath(doctorSchemasBeforeTagScript), dir, commit)
	command.Env = isolatedGitEnv(r.home, env...)
	return runForExitCode(command)
}

// runForExitCode runs the command and gives its output and exit status, whatever the status is.
func runForExitCode(command *exec.Cmd) releasedSchemasRun {
	GinkgoHelper()
	output, err := command.CombinedOutput()
	run := releasedSchemasRun{output: string(output)}
	var exitErr *exec.ExitError
	switch {
	case err == nil:
	case errors.As(err, &exitErr):
		run.exitCode = exitErr.ExitCode()
	default:
		Fail("the command could not be started: " + err.Error())
	}
	return run
}

// shellBlock is the one shell block of a page of the cut-release skill that holds text.
func shellBlock(page, text string) string {
	GinkgoHelper()
	blocks := regexp.MustCompile("(?s)```sh\n(.*?)```").FindAllStringSubmatch(readRepoText(page), -1)
	var found []string
	for _, block := range blocks {
		if strings.Contains(block[1], text) {
			found = append(found, block[1])
		}
	}
	Expect(found).To(HaveLen(1), "%s has one shell block with %q", page, text)
	return found[0]
}

// runBlock runs a shell block of the skill for tag and commit in the clone, with a copy of this repository's scripts.
func (r releasedSchemaRepos) runBlock(block, tag, commit string) releasedSchemasRun {
	GinkgoHelper()
	scripts := filepath.Join(r.clone, ".github", "scripts")
	if _, err := os.Stat(scripts); errors.Is(err, os.ErrNotExist) {
		Expect(os.CopyFS(scripts, os.DirFS(repositoryPath(".github/scripts")))).To(Succeed())
	}
	commands := strings.NewReplacer("NEXT_TAG", tag, "TARGET_SHA", commit).Replace(block)
	command := exec.Command("sh", "-c", commands)
	command.Dir = r.clone
	command.Env = isolatedGitEnv(r.home)
	return runForExitCode(command)
}
