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

func shallowCloneLackingTheFirstCommit(t *testing.T) (clone, base string) {
	source, first := commitsAndSource(t)
	return cloneOf(t, source, "--depth", "1"), first
}

func completeCloneAndACommitNoCloneHas(t *testing.T) (clone, base string) {
	source, _ := commitsAndSource(t)
	return cloneOf(t, source), absentCommit
}

// askedOfAGitBefore244 is the guard's refusal on a git that cannot be told not to fetch.
func askedOfAGitBefore244(clone, base string) string {
	return refusalText(refuseWhenReadRevisionsLackObjects(gitBefore244, clone, base, olderThanTheInstruction))
}

// askedOfAGitThatCanBeToldNotToFetch is the resolution's refusal, which that git reaches once the guard lets it through.
func askedOfAGitThatCanBeToldNotToFetch(clone, base string) string {
	_, _, err := ResolveRevisions(clone, base)
	return refusalText(err)
}

// expectTheCommitIsTheCause is what a reader of the refusal needs: the commit named, said to be missing, and no git version to blame.
func expectTheCommitIsTheCause(t *testing.T, message, base string) {
	t.Helper()
	for _, want := range []string{base, "is not in this repository"} {
		if !strings.Contains(message, want) {
			t.Errorf("message %q does not contain %q", message, want)
		}
	}
	for _, blamed := range []string{"2.44", "use git", "cannot be told"} {
		if strings.Contains(message, blamed) {
			t.Errorf("message %q blames the git version (%q)", message, blamed)
		}
	}
}

// expectTheShallowRemedy is whether the refusal carries the remedies of a shallow clone: all of them, or none.
func expectTheShallowRemedy(t *testing.T, message string, shallow bool) {
	t.Helper()
	for _, remedy := range []string{"shallow clone", "fetch-depth", "--deepen", "--unshallow"} {
		if strings.Contains(message, remedy) != shallow {
			t.Errorf("message %q: mentions %q = %v, want %v", message, remedy, !shallow, shallow)
		}
	}
}

type absentBaseCase struct {
	name    string
	ask     func(clone, base string) string
	clone   func(t *testing.T) (clone, base string)
	shallow bool
	// forGitBefore244 marks the guard, which only runs on a git before 2.44 and whose refusal of an absent commit
	// depends on what such a git says about it: a newer git would answer the guard's questions differently.
	forGitBefore244 bool
}

// everyGitAndEveryClone is the refusal asked of both kinds of git, in a shallow clone and in a complete one.
func everyGitAndEveryClone() []absentBaseCase {
	var cases []absentBaseCase
	for _, ask := range []struct {
		name string
		ask  func(clone, base string) string
	}{
		{"a git before 2.44", askedOfAGitBefore244},
		{"a git that can be told not to fetch", askedOfAGitThatCanBeToldNotToFetch},
	} {
		before244 := ask.name == "a git before 2.44"
		cases = append(cases,
			absentBaseCase{ask.name + " in a shallow clone that lacks the first commit", ask.ask, shallowCloneLackingTheFirstCommit, true, before244},
			absentBaseCase{ask.name + " in a complete clone and a commit that no clone has", ask.ask, completeCloneAndACommitNoCloneHas, false, before244})
	}
	return cases
}

func (c absentBaseCase) check(t *testing.T) {
	if supported, version, _ := askGitsVersion(RunBytes, "."); c.forGitBefore244 && supported {
		t.Skipf("the installed git is %s; the guard answers for a git before 2.44, and its refusal is pinned with a fake git in base_commit_absent_classification_test.go", version)
	}
	clone, base := c.clone(t)

	message := c.ask(clone, base)

	expectTheCommitIsTheCause(t, message, base)
	expectTheShallowRemedy(t, message, c.shallow)
}

// A --base commit the clone does not have is named as the cause. Whether the git is one that can be told not to fetch
// or one that cannot, the reader is not sent to upgrade a git that is not the problem. (#1029)
func TestAMissingBaseCommitIsNamedAsTheCauseOnEveryGit(t *testing.T) {
	asGitBefore244(t)
	for _, c := range everyGitAndEveryClone() {
		t.Run(c.name, c.check)
	}
}
