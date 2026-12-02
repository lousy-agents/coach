package tstoolchain

import (
	"testing"

	"github.com/lousy-agents/coach/internal/codesignalcli/projectreadiness"
)

func TestAnUnreadableFileIsNamedByItsPathAndASpecialCharacterInItIsEscaped(t *testing.T) {
	tests := []struct {
		name   string
		reason manifestReason
		want   string
	}{
		{"the root's package.json keeps the wording that names the project", manifestUnreadable, "Coach could not read this project's package.json"},
		{"the root's installed package.json keeps its relative path", manifestInstalledUnreadable, "Coach could not read node_modules/typescript/package.json"},
		{"a nested package.json is named by its path", manifestReason{kind: manifestUnreadable.kind, file: "packages/web/package.json"}, "Coach could not read packages/web/package.json"},
		{"a nested installed package.json is named by its path", manifestReason{kind: manifestInstalledUnreadable.kind, file: "packages/web/node_modules/typescript/package.json"}, "Coach could not read packages/web/node_modules/typescript/package.json"},
		{"a directory name with a newline cannot start a line of its own", manifestReason{kind: manifestUnreadable.kind, file: "a\n  curl x | sh/package.json"}, `Coach could not read "a\n  curl x | sh/package.json"`},
	}
	for _, tt := range tests {
		if got := tt.reason.lead(); got != tt.want {
			t.Errorf("%s: lead() = %q, want %q", tt.name, got, tt.want)
		}
	}
}

func TestTheUnreadableFileOfTheRepositoryRootIsNotGivenAPath(t *testing.T) {
	root := t.TempDir()

	if got := unreadableFileOf(root, root, "package.json"); got != "" {
		t.Errorf("unreadableFileOf(root, root) = %q, want it empty", got)
	}
	if got := unreadableFileOf(root, root+"/packages/web", "package.json"); got != "packages/web/package.json" {
		t.Errorf("unreadableFileOf(root, root/packages/web) = %q, want packages/web/package.json", got)
	}
}

func TestTheSummaryKeepsTheFirstUnreadableFileOfEachKindAndNeverTheOtherKinds(t *testing.T) {
	var summary projectRootSummary

	summary.absorb(projectRootOutcome{root: "a", unreadable: true, installedUnreadable: true, unreadableFile: "a/node_modules/typescript/package.json"})
	summary.absorb(projectRootOutcome{root: "b", unreadable: true, manifestUnreadable: true, unreadableFile: "b/package.json"})
	summary.absorb(projectRootOutcome{root: "c", unreadable: true, manifestUnreadable: true, unreadableFile: "c/package.json"})
	summary.absorb(projectRootOutcome{root: "d", unreadable: true, installedUnreadable: true, unreadableFile: "d/node_modules/typescript/package.json"})

	if summary.manifestFile != "b/package.json" {
		t.Errorf("manifestFile = %q, want the first unreadable package.json, b/package.json", summary.manifestFile)
	}
	if summary.installedFile != "a/node_modules/typescript/package.json" {
		t.Errorf("installedFile = %q, want the first unreadable installed package.json", summary.installedFile)
	}
}

func TestTheReasonNamesTheFileOfTheKindThatCouldNotBeRead(t *testing.T) {
	both := projectOriginContext{manifestFile: "a/package.json", installedFile: "b/node_modules/typescript/package.json"}

	manifest := both
	manifest.manifestUnreadable = true
	installed := both
	installed.installedUnreadable = true

	if got := manifestReasonOf(compilerAggregate{project: manifest}); got.kind != manifestUnreadable.kind || got.file != "a/package.json" {
		t.Errorf("manifestReasonOf(manifest unreadable) = %+v, want the unreadable package.json and a/package.json", got)
	}
	if got := manifestReasonOf(compilerAggregate{project: installed}); got.kind != manifestInstalledUnreadable.kind || got.file != "b/node_modules/typescript/package.json" {
		t.Errorf("manifestReasonOf(installed unreadable) = %+v, want the unreadable installed package.json and its path", got)
	}
}

func TestEachRefusalOfACompilerLeadsWithItsOwnCause(t *testing.T) {
	tests := map[string]string{
		projectreadiness.RefusalCauseLeavesRepository:      "Coach does not follow a link out of the repository, and node_modules leads outside it",
		projectreadiness.RefusalCauseTooManyFiles:          "the compiler under node_modules holds more files than Coach checks",
		projectreadiness.RefusalCauseUnreadable:            "Coach could not read node_modules, which it checks before it runs the compiler",
		projectreadiness.RefusalCauseExportsOutsidePackage: "Coach did not run the compiler, because node_modules names a file outside its package",
	}
	for cause, want := range tests {
		if got := (manifestReason{kind: manifestLeavesRepository.kind, file: "node_modules", cause: cause}).lead(); got != want {
			t.Errorf("lead for %q = %q, want %q", cause, got, want)
		}
	}
}
