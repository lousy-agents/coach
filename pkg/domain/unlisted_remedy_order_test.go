package domain

import (
	"regexp"
	"strings"
	"testing"
)

// A remedy names the non-invasive route first, the policy's own file, and marks an edit to a build's file as the
// build's, which can change the build (#1150).

func TestTheGoWorkDuplicateRemedyMarksGoWorkAsTheBuildsFile(t *testing.T) {
	msg := DefaultDiagnosticMessage("project_root_duplicate")
	if !strings.Contains(msg, "go.work is the Go build's file, so this edit can change the build") || !strings.Contains(msg, "The policy's roots must be normalized paths") {
		t.Errorf("project_root_duplicate: the remedy must mark go.work as the build's file and say why the policy cannot hold the duplicate: %q", msg)
	}
	if !strings.Contains(msg, "so an uncommitted edit leaves this diagnostic unchanged") {
		t.Errorf("project_root_duplicate: the remedy must say an uncommitted go.work edit leaves the diagnostic unchanged, because a --baseline scan reads go.work from the committed HEAD: %q", msg)
	}
}

func TestTheGoWorkAmbiguousFallbackKeepsTheFilesAnalysedAndNamesBothEdits(t *testing.T) {
	msg := DefaultDiagnosticMessage("project_root_ambiguous")
	if !strings.Contains(msg, "The files under it are still analysed") || !strings.Contains(msg, "Removing every use entry that names it, from each go.work that holds one, or removing that go.work, clears this diagnostic") || !strings.Contains(msg, "run go build ./... in the directory of each go.work that holds one, and in the nested directory, after it") {
		t.Errorf("project_root_ambiguous: the remedy must say its files are still analysed and name the two edits that clear it: %q", msg)
	}
}

// tscCommand finds the compiler command as a word, so a message that names a tsconfig is not read as naming the command.
var tscCommand = regexp.MustCompile(`\btsc\b`)

func TestTheTscGuardFindsTheCommandAndNotATsconfig(t *testing.T) {
	for text, want := range map[string]bool{
		"Run tsc.":                      true,
		"Run tsc --noEmit.":             true,
		"Run npx tsc.":                  true,
		"Run `tsc`.":                    true,
		"Check tsc's output.":           true,
		"listed by a tsconfig":          false,
		"edit tsconfig.json":            false,
		"a tsconfig.base.json it names": false,
	} {
		if got := tscCommand.MatchString(text); got != want {
			t.Errorf("the tsc guard on %q: got %v, want %v", text, got, want)
		}
	}
}

func TestTheListedJavaScriptLimitOffersNoRouteAndNoCommand(t *testing.T) {
	msg := ListedJavaScriptLimit
	for _, offered := range []string{"narrow", "include", "exclude", "allowJs", "mise", "npm", "npx", "--"} {
		if strings.Contains(msg, offered) {
			t.Errorf("the listed-JavaScript limit must offer no route and no command, but names %q: %q", offered, msg)
		}
	}
	if tscCommand.MatchString(msg) {
		t.Errorf("the listed-JavaScript limit must offer no command, but names tsc: %q", msg)
	}
	if !strings.Contains(msg, "converting that JavaScript to TypeScript, with the new file listed by a tsconfig, is the only change that covers it") {
		t.Errorf("the listed-JavaScript limit must name converting the file to TypeScript, with the new file listed by a tsconfig, as the only change that covers it: %q", msg)
	}
}

func TestTheRootAndLayerFallbacksNameNoConfigRouteThatEditsTheBuild(t *testing.T) {
	for _, code := range []string{DiagRootSourcesUnlisted, DiagLayerSourcesUnlisted} {
		msg := DefaultDiagnosticMessage(code)
		if strings.Contains(msg, "reference such a config") {
			t.Errorf("%s fallback names a config route that edits the build without saying so: %q", code, msg)
		}
	}
}

func TestTheTestSourcesFallbackEndsWithAPeriod(t *testing.T) {
	msg := DefaultDiagnosticMessage(DiagTestSourcesUnlisted)
	if !strings.HasSuffix(msg, "Then scan with --scope all.") {
		t.Errorf("the test-sources fallback must end with a period after --scope all: %q", msg)
	}
}

func TestTheTestSourcesFallbackSaysWhatToDoIfTheNewConfigExtendsAnother(t *testing.T) {
	msg := DefaultDiagnosticMessage(DiagTestSourcesUnlisted)
	if !strings.Contains(msg, "If it extends another tsconfig, give it its own exclude") {
		t.Errorf("the test-sources fallback must carry the extends sentence the root and layer fallbacks carry: %q", msg)
	}
}
