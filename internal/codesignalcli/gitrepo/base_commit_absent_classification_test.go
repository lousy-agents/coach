package gitrepo

import (
	"strings"
	"testing"
)

func gitFailure(code int, stderr string) error {
	return &gitExitFailure{message: "git failed: " + stderr, exitCode: code, stderr: stderr}
}

func oneAnswer(output string) func() ([]byte, error) {
	return func() ([]byte, error) { return []byte(output), nil }
}

// questionsAbout is a git that answers every question with ok, except the three the classification asks.
func questionsAbout(listing error, shallow func() ([]byte, error)) Runner {
	return func(dir string, args ...string) ([]byte, error) {
		switch {
		case args[0] == "rev-list":
			return nil, listing
		case args[1] == "--is-shallow-repository":
			return shallow()
		case args[len(args)-1] == absentCommit:
			return []byte(absentCommit + "\n"), nil
		}
		return []byte("ok\n"), nil
	}
}

type classificationCase struct {
	name    string
	listing error
	shallow func() ([]byte, error)
	absent  bool
}

func classificationCases() []classificationCase {
	notShallow := oneAnswer("false\n")
	notFound := "fatal: bad object " + absentCommit + "\n"
	return []classificationCase{
		{"exit 128 and bad object for this commit", gitFailure(128, notFound), notShallow, true},
		{"another exit code", gitFailure(1, notFound), notShallow, false},
		{"another message", gitFailure(128, "fatal: unable to read tree\n"), notShallow, false},
		{"another object", gitFailure(128, "fatal: bad object fedcba9876543210fedcba9876543210fedcba98\n"), notShallow, false},
		{"a shallow question that is not answered", gitFailure(128, notFound), func() ([]byte, error) { return nil, gitFailure(129, "usage") }, false},
	}
}

func (c classificationCase) check(t *testing.T) {
	run := questionsAbout(c.listing, c.shallow)

	message := refusalText(refuseWhenTheBaseCommitIsNotHere(run, "dir", absentCommit, olderThanTheInstruction))

	if got := strings.Contains(message, "is not in this repository"); got != c.absent {
		t.Errorf("message %q: says the commit is absent = %v, want %v", message, got, c.absent)
	}
	if !c.absent && !strings.Contains(message, "could not tell whether this repository has the objects Coach reads") {
		t.Errorf("message %q; want the question left unanswered", message)
	}
}

// The classification of a failed question about the --base commit has three clauses, and each alone keeps the old
// message: git's exit 128, its "bad object" for this commit, and an answer to whether the clone is shallow. (#1029)
func TestAFailedQuestionAboutTheBaseCommitIsAMissingCommitOnlyWhenGitSaysSo(t *testing.T) {
	for _, c := range classificationCases() {
		t.Run(c.name, c.check)
	}
}
