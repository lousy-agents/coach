package tstoolchain

import "testing"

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
