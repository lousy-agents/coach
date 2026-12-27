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
	doctorReleasedSchemasScript = ".github/scripts/check-doctor-released-schemas.sh"
	firstDoctorSchema           = "pkg/doctor/schemas/0.12.0/report.schema.json"
	secondDoctorSchema          = "pkg/doctor/schemas/0.13.0/report.schema.json"
)

// releasedSchemaRepos is an origin that holds the release tags and a clone whose HEAD is the commit under test.
type releasedSchemaRepos struct{ specHistoryRepos }

func newReleasedSchemaRepos() releasedSchemaRepos {
	GinkgoHelper()
	return releasedSchemaRepos{newSpecHistoryRepos()}
}

func (r releasedSchemaRepos) write(path, content string) {
	GinkgoHelper()
	full := filepath.Join(r.clone, filepath.FromSlash(path))
	Expect(os.MkdirAll(filepath.Dir(full), 0o755)).To(Succeed())
	Expect(os.WriteFile(full, []byte(content), 0o644)).To(Succeed())
}

func (r releasedSchemaRepos) commit() {
	GinkgoHelper()
	r.git(r.clone, "add", "-A")
	r.git(r.clone, "commit", "-q", "--allow-empty", "-m", "change")
	r.git(r.clone, "push", "-q", "origin", "HEAD:main")
}

// release tags the clone's HEAD on the origin only, so a check that reads the clone's own tags finds none.
func (r releasedSchemaRepos) release(tag string) {
	GinkgoHelper()
	r.git(r.clone, "tag", "-a", tag, "-m", tag)
	r.git(r.clone, "push", "-q", "origin", "refs/tags/"+tag)
	r.git(r.clone, "tag", "-d", tag)
}

// releaseSchema commits content as path and releases that commit as tag.
func (r releasedSchemaRepos) releaseSchema(tag, path, content string) {
	GinkgoHelper()
	r.write(path, content)
	r.commit()
	r.release(tag)
}

// dropCommittedTree removes HEAD's folder listing from the origin, which still lists its tags but cannot send them.
func (r releasedSchemaRepos) dropCommittedTree() {
	GinkgoHelper()
	tree := trimmed(r.git(r.clone, "rev-parse", "HEAD^{tree}"))
	Expect(os.Remove(filepath.Join(r.origin, "objects", tree[:2], tree[2:]))).To(Succeed())
}

type releasedSchemasRun struct {
	output   string
	exitCode int
}

func (r releasedSchemaRepos) check(env ...string) releasedSchemasRun {
	GinkgoHelper()
	return r.checkIn(r.clone, env...)
}

func (r releasedSchemaRepos) checkIn(dir string, env ...string) releasedSchemasRun {
	GinkgoHelper()
	command := exec.Command(repositoryPath(doctorReleasedSchemasScript), dir)
	command.Env = isolatedGitEnv(r.home, env...)
	output, err := command.CombinedOutput()
	run := releasedSchemasRun{output: string(output)}
	var exitErr *exec.ExitError
	switch {
	case err == nil:
	case errors.As(err, &exitErr):
		run.exitCode = exitErr.ExitCode()
	default:
		Fail("the released-schemas script could not be started: " + err.Error())
	}
	return run
}
