package gitrepo

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// aGitThatSpeaksTheLocale puts a git on PATH that answers in German, as a git built with its translations does for a
// reader whose locale is German, unless it is run with LC_ALL=C, as git does. It translates only the two phrases Coach reads.
func aGitThatSpeaksTheLocale(t *testing.T) {
	t.Helper()
	real, err := exec.LookPath("git")
	if err != nil {
		t.Fatalf("git: %v", err)
	}
	dir := t.TempDir()
	script := "#!/bin/sh\n" +
		"if [ \"${LC_ALL:-}\" = \"C\" ]; then exec '" + real + "' \"$@\"; fi\n" +
		"errors=\"" + dir + "/stderr.$$\"\n" +
		"'" + real + "' \"$@\" 2>\"$errors\"\n" +
		"status=$?\n" +
		"sed -e 's/fatal: bad object/schwerwiegend: ung\xc3\xbcltiges Objekt/' -e 's/fatal: not a git repository/schwerwiegend: kein Git-Repository/' < \"$errors\" >&2\n" +
		"rm -f \"$errors\"\n" +
		"exit $status\n"
	if err := os.WriteFile(filepath.Join(dir, "git"), []byte(script), 0o755); err != nil {
		t.Fatalf("write the git wrapper: %v", err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("LANG", "de_DE.UTF-8")
	t.Setenv("LC_ALL", "")
}

// A git that refuses an absent commit says so in the reader's language, so the commit is recognised by what it asked
// git under a fixed message locale, not by the words of the reader's. (#1029)
func TestAnAbsentBaseCommitIsNamedWhateverLanguageGitSpeaks(t *testing.T) {
	supported, version, _ := askGitsVersion(RunBytes, ".")
	if supported {
		t.Skipf("the installed git is %s, which lists an absent commit as missing and prints no refusal to translate", version)
	}
	aGitThatSpeaksTheLocale(t)
	asGitBefore244(t)
	for name, c := range map[string]absentBaseCase{
		"the guard, in a shallow clone":    {ask: askedOfAGitBefore244, clone: shallowCloneLackingTheFirstCommit, shallow: true},
		"the guard, in a complete clone":   {ask: askedOfAGitBefore244, clone: completeCloneAndACommitNoCloneHas},
		"the resolution, in a shallow one": {ask: askedOfAGitThatCanBeToldNotToFetch, clone: shallowCloneLackingTheFirstCommit, shallow: true},
	} {
		t.Run(name, func(t *testing.T) {
			clone, base := c.clone(t)

			message := c.ask(clone, base)

			expectTheCommitIsTheCause(t, message, base)
			expectTheShallowRemedy(t, message, c.shallow)
		})
	}
}
