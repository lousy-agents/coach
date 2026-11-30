package evalharness

import (
	"fmt"
	"os"

	"github.com/lousy-agents/coach/eval/internal/evalgen"
)

// detectionRun is what committing and scanning one fixture produced.
type detectionRun struct {
	baseSHA, mutatedSHA string
	base, mutated       []observedFinding
}

// runFixture commits the base and the mutated tree of a fixture to a repository of its own, checks the SHAs against
// the manifest before anything is scanned, and scans each commit.
func runFixture(coach string, fixture detectionFixture, tools *evalgen.TypeScriptTools) (detectionRun, error) {
	work, err := os.MkdirTemp("", "coach-eval-detection")
	if err != nil {
		return detectionRun{}, err
	}
	defer os.RemoveAll(work)
	if !fixture.typeScript() {
		tools = nil
	}
	repo, err := newDetectionRepo(work, tools)
	if err != nil {
		return detectionRun{}, unusable("fixture %s: %v", fixture.id, err)
	}
	run, err := repo.commitBoth(fixture)
	if err != nil {
		return detectionRun{}, err
	}
	if run.base, err = repo.scanCommit(coach, fixture, run.baseSHA, "base"); err != nil {
		return detectionRun{}, err
	}
	if run.mutated, err = repo.scanCommit(coach, fixture, run.mutatedSHA, "mutated"); err != nil {
		return detectionRun{}, err
	}
	return run, nil
}

func (r detectionRepo) commitBoth(fixture detectionFixture) (detectionRun, error) {
	var run detectionRun
	var err error
	if run.baseSHA, err = r.commit(fixture.base, "base"); err != nil {
		return run, unusable("fixture %s: the base tree: %v", fixture.id, err)
	}
	if run.mutatedSHA, err = r.commit(fixture.mutated, "mutated"); err != nil {
		return run, unusable("fixture %s: the mutated tree: %v", fixture.id, err)
	}
	return run, fixture.shaProblem(run)
}

// shaProblem is a declared SHA that the commit of its tree does not have: the fixture is not the one the manifest describes.
func (f detectionFixture) shaProblem(run detectionRun) error {
	for _, check := range []struct{ member, declared, committed string }{
		{"base_sha", f.baseSHA, run.baseSHA}, {"mutated_sha", f.mutatedSHA, run.mutatedSHA},
	} {
		if check.declared != "" && check.declared != check.committed {
			return unusable("fixture %s: %s is %s, but its tree commits to %s", f.id, check.member, check.declared, check.committed)
		}
	}
	return nil
}

func (r detectionRepo) scanCommit(coach string, fixture detectionFixture, sha, tree string) ([]observedFinding, error) {
	if err := r.checkout(sha); err != nil {
		return nil, unusable("fixture %s: %v", fixture.id, err)
	}
	return scanTree(coach, r.dir, fmt.Sprintf("fixture %s, %s tree", fixture.id, tree), fixture.scanLanguage())
}
