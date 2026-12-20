package validationtasks

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const (
	doctorSpecBaseRecordScript = ".github/scripts/fetch-doctor-spec-base-record.sh"
	doctorSpecRecordPath       = "pkg/doctor/spec-digests.json"
	emptyDoctorSpecRecord      = "{\"versions\": []}\n"
)

// isolatedGitEnv keeps the caller's git configuration out of a test's git commands.
func isolatedGitEnv(home string, extra ...string) []string {
	return append([]string{
		"HOME=" + home, "PATH=" + os.Getenv("PATH"), "GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.invalid",
		"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.invalid",
	}, extra...)
}

type specHistoryRepos struct {
	home, origin, clone string
}

func (r specHistoryRepos) git(dir string, arguments ...string) string {
	GinkgoHelper()
	command := exec.Command("git", append([]string{"-C", dir}, arguments...)...)
	command.Env = isolatedGitEnv(r.home)
	output, err := command.CombinedOutput()
	Expect(err).NotTo(HaveOccurred(), "git %v: %s", arguments, output)
	return string(output)
}

// commitRecord commits record as pkg/doctor/spec-digests.json in the clone, or removes the file when record is
// empty, and returns the new commit's SHA.
func (r specHistoryRepos) commitRecord(record string) string {
	GinkgoHelper()
	path := filepath.Join(r.clone, filepath.FromSlash(doctorSpecRecordPath))
	Expect(os.MkdirAll(filepath.Dir(path), 0o755)).To(Succeed())
	Expect(os.WriteFile(path, []byte(record), 0o644)).To(Succeed())
	if record == "" {
		Expect(os.Remove(path)).To(Succeed())
	}
	r.git(r.clone, "add", "-A")
	r.git(r.clone, "commit", "-q", "--allow-empty", "-m", "record")
	r.git(r.clone, "push", "-q", "origin", "HEAD:main")
	return trimmed(r.git(r.clone, "rev-parse", "HEAD"))
}

// newSpecHistoryRepos makes a bare origin and a full clone of it, reached by a file:// URL so that a shallow fetch
// works as it does over HTTPS.
func newSpecHistoryRepos() specHistoryRepos {
	GinkgoHelper()
	root := GinkgoT().TempDir()
	r := specHistoryRepos{home: filepath.Join(root, "home"), origin: filepath.Join(root, "origin.git"),
		clone: filepath.Join(root, "clone")}
	Expect(os.MkdirAll(r.home, 0o755)).To(Succeed())
	r.git(root, "init", "-q", "--bare", "-b", "main", r.origin)
	r.git(root, "clone", "-q", "file://"+r.origin, r.clone)
	return r
}

type baseRecordRun struct {
	record   string
	output   string
	exitCode int
}

// fetchBaseRecord runs the script in the clone with the given environment and returns the record it wrote.
func (r specHistoryRepos) fetchBaseRecord(env ...string) baseRecordRun {
	GinkgoHelper()
	out := filepath.Join(GinkgoT().TempDir(), "base.json")
	command := exec.Command(repositoryPath(doctorSpecBaseRecordScript), r.clone, out)
	command.Env = isolatedGitEnv(r.home, env...)
	output, err := command.CombinedOutput()
	run := baseRecordRun{output: string(output)}
	var exitErr *exec.ExitError
	switch {
	case err == nil:
	case errors.As(err, &exitErr):
		run.exitCode = exitErr.ExitCode()
	default:
		Fail("the base-record script could not be started: " + err.Error())
	}
	body, _ := os.ReadFile(out)
	run.record = string(body)
	return run
}

func trimmed(text string) string {
	for len(text) > 0 && (text[len(text)-1] == '\n' || text[len(text)-1] == '\r') {
		text = text[:len(text)-1]
	}
	return text
}
