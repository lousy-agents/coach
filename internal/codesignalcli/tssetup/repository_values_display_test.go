package tssetup

import (
	"bytes"
	"strings"
	"testing"
)

const repositoryHostileValue = "7.0.2\n\x1b[2Jx"

const repositoryHostileEscaped = `7.0.2\n\x1b[2Jx`

func assertShownEscaped(t *testing.T, got string) {
	t.Helper()
	if strings.Contains(got, "\x1b") {
		t.Errorf("a raw escape reaches the output: %q", got)
	}
	if !strings.Contains(got, repositoryHostileEscaped) {
		t.Errorf("the repository-controlled value is not shown escaped (want %q inside): %q", repositoryHostileEscaped, got)
	}
}

func TestMisePreparePreviewShowsItsVersionEscaped(t *testing.T) {
	var out bytes.Buffer
	printMisePreparePreview(&out, "mise_project", repositoryHostileValue)
	assertShownEscaped(t, out.String())
}

func TestSetupPreviewShowsEveryRepositoryFieldEscaped(t *testing.T) {
	rows := []struct {
		name    string
		preview Preview
	}{
		{"arguments", Preview{Executable: "npm", Args: []string{"install", repositoryHostileValue}}},
		{"working directory", Preview{WorkingDirectory: repositoryHostileValue}},
		{"expected changes", Preview{ExpectedChanges: repositoryHostileValue}},
		{"network use", Preview{NetworkDisclosure: repositoryHostileValue}},
		{"lifecycle-script policy", Preview{ScriptSuppressionPolicy: repositoryHostileValue}},
		{"pin disclosure", Preview{PinDisclosure: repositoryHostileValue}},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			var out bytes.Buffer
			printSetupPreview(&out, row.preview)
			assertShownEscaped(t, out.String())
		})
	}
}

func TestMiseSetupFailureDetailShowsItsVersionEscaped(t *testing.T) {
	rows := []struct {
		name      string
		installed miseInstallResult
	}{
		{"attempt failed", miseInstallResult{Attempted: true}},
		{"not eligible", miseInstallResult{Observed: true, Class: "native_invalid"}},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			assertShownEscaped(t, miseSetupOfferFailureDetail(row.installed, repositoryHostileValue, "mise_project"))
		})
	}
}
