package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/lousy-agents/coach/internal/codesignalcli/configauthoring"
	"github.com/lousy-agents/coach/internal/codesignalcli/gitrepo"
	"github.com/lousy-agents/coach/internal/codesignalcli/shellword"
)

// goSuggestRefusalReason is one text for every signal that refuses, so the refusal does not tell an agent which signal to
// remove, and it says why a person is needed without naming a way around it.
const goSuggestRefusalReason = "coach codesignal --baseline --suggest-project-config: this invocation is non-interactive (stdin is not a terminal, --no-interactive, or a non-empty CI environment variable); refusing to write a policy config. This file is the policy later scans judge the code by, so a person should review and commit it. "

// goSuggestNonInteractiveRefusal sends the run to a person and names the scan to rerun. It names no command that would
// fail: a policy already at the target is said to be there, because authoring creates files and refuses one that exists,
// and an --output directory that does not exist is named first, because --output does not create it. The default path is
// named without --output, because only then does authoring make its directory. A path other than the default is read by
// a scan only with --project-config, so the rerun names it.
func goSuggestNonInteractiveRefusal(dir string, f codesignalFlags) string {
	path := configauthoring.DefaultSuggestConfigRel
	command := []string{"coach", "codesignal", "--baseline", "--suggest-project-config"}
	rerun := []string{"coach", "codesignal", "--baseline"}
	if f.outputSet {
		path = filepath.ToSlash(filepath.Clean(f.output))
	}
	if path != configauthoring.DefaultSuggestConfigRel {
		command = append(command, "--output", path)
		rerun = append(rerun, "--project-config", path)
	}
	shownPath, shownRerun := displayCommand([]string{path}), displayCommand(rerun)
	root := repositoryRootOrEmpty(dir)
	if root != "" && pathExists(filepath.Join(root, filepath.FromSlash(path))) {
		return fmt.Sprintf("%s%s already exists, so the policy is already there.\nReview and commit %s, and rerun your scan here (for example: %s).\n",
			goSuggestRefusalReason, shownPath, shownPath, shownRerun)
	}
	return fmt.Sprintf("%sAsk a person to run this in a terminal where CI is unset, without --no-interactive%s: %s\nThen review and commit %s, and rerun your scan here (for example: %s).\n",
		goSuggestRefusalReason, missingDirectoryNote(root, path), displayCommand(command), shownPath, shownRerun)
}

// missingDirectoryNote names the --output directory to make first when it does not exist under root. The default path
// is named without --output, and authoring then makes its directory, so it is never named.
func missingDirectoryNote(root, path string) string {
	parent := filepath.ToSlash(filepath.Dir(filepath.FromSlash(path)))
	if root == "" || parent == "." || path == configauthoring.DefaultSuggestConfigRel {
		return ""
	}
	if _, err := os.Lstat(filepath.Join(root, filepath.FromSlash(parent))); !errors.Is(err, fs.ErrNotExist) {
		return ""
	}
	return ", after making sure " + displayCommand([]string{parent}) + " exists at the repository root"
}

func repositoryRootOrEmpty(dir string) string {
	root, err := gitrepo.RepositoryRoot(dir)
	if err != nil {
		return ""
	}
	return root
}

func pathExists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

// displayCommand is words as one shell command line, unless one of them would put a control character on the terminal;
// then each word is shown in Go syntax instead.
func displayCommand(words []string) string {
	if !slices.ContainsFunc(words, func(word string) bool { return !shellword.Printable(word) }) {
		return shellword.Join(words)
	}
	shown := make([]string, len(words))
	for i, word := range words {
		shown[i] = shellword.Display(word)
	}
	return strings.Join(shown, " ")
}
