package configauthoring

import (
	"strings"
	"testing"
)

func TestCompilerNotSetNoteNamesTheSupportedSet(t *testing.T) {
	note := compilerNotSetNote(CompilerReadiness{
		DeclaredVersion:              "^5",
		DeclarationExcludesSupported: true,
		SupportedVersions:            []string{"7.0.2", "7.1.2"},
	})

	if want := "which cannot supply 7.0.2 or 7.1.2)"; !strings.Contains(note, want) {
		t.Errorf("note = %q, want it to contain %q", note, want)
	}
}
