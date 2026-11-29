package gitrepo

import (
	"strings"
	"testing"

	"github.com/lousy-agents/coach/internal/codesignalcli/internal/gitfixture"
)

const absentCommit = "0123456789abcdef0123456789abcdef01234567"

func commitsAndSource(t *testing.T) (source, first string) {
	t.Helper()
	source = gitfixture.Init(t)
	first = gitfixture.CommitFile(t, source, "go.mod", "module example.com/app\n\ngo 1.25\n")
	gitfixture.CommitFile(t, source, "a.go", "package app\n")
	return source, first
}

func cloneOf(t *testing.T, source string, flags ...string) string {
	t.Helper()
	clone := t.TempDir() + "/clone"
	gitOutput(t, t.TempDir(), append(append([]string{"clone", "--quiet"}, flags...), "file://"+source, clone)...)
	return clone
}

// A --base commit the clone does not have is named as the cause. Whether the git is one that can be told not to fetch
// (ResolveRevisions) or one that cannot (the guard), the reader is not sent to upgrade a git that is not the problem. (#1029)
func TestAMissingBaseCommitIsNamedAsTheCauseOnEveryGit(t *testing.T) {
	asGitBefore244(t)
	asks := map[string]func(t *testing.T, clone, base string) string{
		"a git before 2.44": func(t *testing.T, clone, base string) string {
			return refusalText(refuseWhenReadRevisionsLackObjects(gitBefore244, clone, base, olderThanTheInstruction))
		},
		"a git that can be told not to fetch": func(t *testing.T, clone, base string) string {
			_, _, err := ResolveRevisions(clone, base)
			return refusalText(err)
		},
	}
	clones := []struct {
		name    string
		shallow bool
		clone   func(t *testing.T) (clone, base string)
	}{
		{"a shallow clone that lacks the first commit", true, func(t *testing.T) (string, string) {
			source, first := commitsAndSource(t)
			return cloneOf(t, source, "--depth", "1"), first
		}},
		{"a complete clone and a commit that no clone has", false, func(t *testing.T) (string, string) {
			source, _ := commitsAndSource(t)
			return cloneOf(t, source), absentCommit
		}},
	}
	for askName, ask := range asks {
		for _, c := range clones {
			t.Run(askName+" in "+c.name, func(t *testing.T) {
				clone, base := c.clone(t)

				message := ask(t, clone, base)

				if !strings.Contains(message, base) {
					t.Errorf("message %q does not name the commit %s", message, base)
				}
				if !strings.Contains(message, "is not in this repository") {
					t.Errorf("message %q does not say the commit is not in this repository", message)
				}
				for _, version := range []string{"2.44", "use git", "cannot be told"} {
					if strings.Contains(message, version) {
						t.Errorf("message %q blames the git version (%q)", message, version)
					}
				}
				for _, remedy := range []string{"shallow clone", "fetch-depth", "--deepen", "--unshallow"} {
					if strings.Contains(message, remedy) != c.shallow {
						t.Errorf("message %q: mentions %q = %v, want %v", message, remedy, !c.shallow, c.shallow)
					}
				}
			})
		}
	}
}

// A name that does not resolve in a repository with all of its history is the scan's own message; in a shallow one,
// the missing history may be why, so the remedy is added to it. (#1029)
func TestAnUnresolvedBaseNameInAShallowCloneGetsTheShallowRemedy(t *testing.T) {
	source, _ := commitsAndSource(t)
	shallow := cloneOf(t, source, "--depth", "1")
	complete := cloneOf(t, source)

	_, _, shallowErr := ResolveRevisions(shallow, "origin/no-such-branch")
	_, _, completeErr := ResolveRevisions(complete, "origin/no-such-branch")

	for _, want := range []string{`--base "origin/no-such-branch" cannot be resolved to a commit`, "shallow clone", "fetch-depth", "--unshallow"} {
		if !strings.Contains(refusalText(shallowErr), want) {
			t.Errorf("shallow: %q does not contain %q", refusalText(shallowErr), want)
		}
	}
	if got := refusalText(completeErr); got != `coach codesignal: --base "origin/no-such-branch" cannot be resolved to a commit` {
		t.Errorf("complete: %q; want the message unchanged", got)
	}
}

// The classification of a failed question about the --base commit has three clauses, and each alone keeps the old
// message: git's exit 128, its "bad object" for this commit, and an answer to whether the clone is shallow. (#1029)
func TestAFailedQuestionAboutTheBaseCommitIsAMissingCommitOnlyWhenGitSaysSo(t *testing.T) {
	failure := func(code int, stderr string) error {
		return &gitExitFailure{message: "exit status " + string(rune('0'+code%10)) + ": " + stderr, exitCode: code, stderr: stderr}
	}
	cases := []struct {
		name       string
		listing    error
		shallowAns func() ([]byte, error)
		absent     bool
	}{
		{"exit 128 and bad object for this commit", failure(128, "fatal: bad object "+absentCommit+"\n"), func() ([]byte, error) { return []byte("false\n"), nil }, true},
		{"another exit code", failure(1, "fatal: bad object "+absentCommit+"\n"), func() ([]byte, error) { return []byte("false\n"), nil }, false},
		{"another message", failure(128, "fatal: unable to read tree\n"), func() ([]byte, error) { return []byte("false\n"), nil }, false},
		{"another object", failure(128, "fatal: bad object fedcba9876543210fedcba9876543210fedcba98\n"), func() ([]byte, error) { return []byte("false\n"), nil }, false},
		{"a shallow question that is not answered", failure(128, "fatal: bad object "+absentCommit+"\n"), func() ([]byte, error) { return nil, failure(129, "usage") }, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			run := func(dir string, args ...string) ([]byte, error) {
				switch {
				case args[0] == "rev-list":
					return nil, c.listing
				case args[0] == "rev-parse" && args[1] == "--is-shallow-repository":
					return c.shallowAns()
				case args[0] == "rev-parse" && args[len(args)-1] == absentCommit:
					return []byte(absentCommit + "\n"), nil
				}
				return []byte("ok\n"), nil
			}

			message := refusalText(refuseWhenTheBaseCommitIsNotHere(run, "dir", absentCommit, olderThanTheInstruction))

			if got := strings.Contains(message, "is not in this repository"); got != c.absent {
				t.Errorf("message %q: says the commit is absent = %v, want %v", message, got, c.absent)
			}
			if !c.absent && !strings.Contains(message, "could not tell whether this repository has the objects Coach reads") {
				t.Errorf("message %q; want the question left unanswered", message)
			}
		})
	}
}
