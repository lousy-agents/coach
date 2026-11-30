package gitrepo

import (
	"os/exec"
	"strings"
	"testing"
)

// noMatch is git config's exit 1, how it says that nothing matched.
func noMatch() error { return exec.Command("false").Run() }

// aNewerGit answers as a git from 2.44 on does about a commit it lacks: it lists it as missing, as it does a commit a
// promisor remote could supply, so only the repository's configuration tells the two apart.
func aNewerGit(listing string, promisor bool) Runner {
	return func(dir string, args ...string) ([]byte, error) {
		switch {
		case args[0] == "rev-list":
			return []byte(listing), nil
		case args[0] == "config" && args[1] == "--bool" && promisor:
			return []byte("remote.origin.promisor true\n"), nil
		case args[0] == "config":
			return nil, noMatch()
		case args[1] == "--is-shallow-repository":
			return []byte("true\n"), nil
		}
		return []byte("ok\n"), nil
	}
}

type newerGitCase struct {
	name    string
	listing string
	partial bool
	absent  bool
}

func (c newerGitCase) check(t *testing.T) {
	message := refusalText(unresolvedBase(aNewerGit(c.listing, c.partial), "dir", absentCommit))

	if got := strings.Contains(message, "is not in this repository"); got != c.absent {
		t.Errorf("message %q: says the commit is absent = %v, want %v", message, got, c.absent)
	}
}

// On a git that lists an absent commit as missing, the commit is named as absent only when the clone has no promisor
// remote that could supply it, and only when the git lists it as missing at all. Each clause flips alone. (#1029)
func TestOnANewerGitAnAbsentBaseCommitIsNamedOnlyInACloneWithNoPromisorRemote(t *testing.T) {
	cases := []newerGitCase{
		{"listed as missing in a clone with no promisor remote", "?" + absentCommit + "\n", false, true},
		{"listed as missing in a partial clone", "?" + absentCommit + "\n", true, false},
		{"not listed as missing", "", false, false},
	}
	for _, c := range cases {
		t.Run(c.name, c.check)
	}
}
