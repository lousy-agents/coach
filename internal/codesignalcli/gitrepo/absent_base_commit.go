package gitrepo

import (
	"errors"
	"fmt"
	"strings"
)

// The --base commit is not in the clone. That is the whole cause: a git that cannot be told not to fetch is not what
// stops the read, and a reader sent to upgrade it would still have no commit. A shallow clone, which the default
// checkout of a CI job makes, is the usual reason, so it is told the remedy for that. (#1029)

// gitSaysTheCommitIsNotHere is whether err is git's own answer that commit is in no object store of the clone:
// exit 128 with "fatal: bad object" for that commit. A commit that a promisor remote could supply is listed as
// missing, not refused, so this is not that. git words it in the reader's locale; a wording this does not match is
// left as the question unanswered, which refuses as it always did.
func gitSaysTheCommitIsNotHere(err error, commit string) bool {
	var failure *gitExitFailure
	return errors.As(err, &failure) && failure.exitCode == 128 && strings.Contains(failure.stderr, "fatal: bad object "+commit)
}

// commitIsInNoObjectStore is whether commit is absent from a repository that has no promisor remote to supply it. A
// git before 2.44 refuses to list a commit it lacks and says so; a newer one lists it as missing, as it does a commit a
// promisor remote could supply, so there the repository decides whether the commit is promised or simply absent.
func commitIsInNoObjectStore(run Runner, dir, commit string) bool {
	missing, err := commitMissingOf(run, dir, commit)
	if gitSaysTheCommitIsNotHere(err, commit) {
		return true
	}
	if err != nil || !missing.any() {
		return false
	}
	partial, err := IsPartialClone(run, dir)
	return err == nil && !partial
}

// repositoryIsShallow is whether the clone holds only the latest part of its history. The question reads no object.
func repositoryIsShallow(run Runner, dir string) (bool, error) {
	output, err := run(dir, "rev-parse", "--is-shallow-repository")
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(string(output)) == "true", nil
}

// absentBaseCommitMessage names the commit and what to do about it.
func absentBaseCommitMessage(commit string, shallow bool) string {
	cause := fmt.Sprintf("the --base commit %s is not in this repository, so Coach cannot read it", commit)
	if shallow {
		return cause + ". This is a shallow clone, which holds only the latest history: set fetch-depth: 0 in the checkout step (actions/checkout fetches a single commit by default), or run git fetch --deepen=<n> or git fetch --unshallow, and run again"
	}
	return cause + ": fetch it from the remote that has it (git fetch <remote> " + commit + "), or run in a clone that has it"
}

// shallowRemedy is the sentence added to a --base that does not resolve in a shallow clone, where the history it
// names may be what the clone lacks. It is empty for a complete clone, whose unresolved name is the reader's to check.
func shallowRemedy(run Runner, dir string) string {
	if shallow, err := repositoryIsShallow(run, dir); err != nil || !shallow {
		return ""
	}
	return ". This is a shallow clone, which holds only the latest history, so the commit may be older than it holds: set fetch-depth: 0 in the checkout step (actions/checkout fetches a single commit by default), or run git fetch --deepen=<n> or git fetch --unshallow, and run again"
}

// unresolvedBase is the refusal for a --base that does not resolve to a commit. An object id that no object store of
// the clone holds is a commit the clone lacks; any other name is worded as it always was, with the remedy for a shallow
// clone added.
func unresolvedBase(run Runner, dir, base string) error {
	if objectID.MatchString(base) && commitIsInNoObjectStore(run, dir, base) {
		shallow, _ := repositoryIsShallow(run, dir)
		return &OperationalError{Message: "coach codesignal: " + absentBaseCommitMessage(base, shallow)}
	}
	return &OperationalError{Message: fmt.Sprintf("coach codesignal: --base %q cannot be resolved to a commit%s", base, shallowRemedy(run, dir))}
}
