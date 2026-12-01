package tssetup

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

type repositoryValue struct {
	name  string
	value string
	shown string
}

var repositoryValues = []repositoryValue{
	{name: "newline and escape", value: "7.0.2\n\x1b[2Jx", shown: `7.0.2\n\x1b[2Jx`},
	{name: "NEL", value: "pkg\u0085Y", shown: `pkg\u0085Y`},
}

func assertShownEscaped(t *testing.T, got string, row repositoryValue) {
	t.Helper()
	if strings.Contains(got, "\x1b") || strings.Contains(got, "\u0085") {
		t.Errorf("a raw escape or NEL reaches the output: %q", got)
	}
	if strings.Contains(got, row.value) {
		t.Errorf("the repository-controlled value appears unescaped: %q", got)
	}
	if !strings.Contains(got, row.shown) {
		t.Errorf("the value is not shown escaped (want %q inside): %q", row.shown, got)
	}
}

func TestMisePreparePreviewShowsItsVersionEscaped(t *testing.T) {
	for _, row := range repositoryValues {
		t.Run(row.name, func(t *testing.T) {
			var out bytes.Buffer
			printMisePreparePreview(&out, "mise_project", row.value)
			assertShownEscaped(t, out.String(), row)
		})
	}
}

func TestSetupPreviewShowsEveryRepositoryFieldEscaped(t *testing.T) {
	fields := []struct {
		name    string
		preview func(value string) Preview
	}{
		{"arguments", func(v string) Preview { return Preview{Executable: "npm", Args: []string{"install", v}} }},
		{"working directory", func(v string) Preview { return Preview{WorkingDirectory: v} }},
		{"expected changes", func(v string) Preview { return Preview{ExpectedChanges: v} }},
		{"network use", func(v string) Preview { return Preview{NetworkDisclosure: v} }},
		{"lifecycle-script policy", func(v string) Preview { return Preview{ScriptSuppressionPolicy: v} }},
		{"pin disclosure", func(v string) Preview { return Preview{PinDisclosure: v} }},
	}
	for _, field := range fields {
		for _, row := range repositoryValues {
			t.Run(field.name+" with "+row.name, func(t *testing.T) {
				var out bytes.Buffer
				printSetupPreview(&out, field.preview(row.value))
				assertShownEscaped(t, out.String(), row)
			})
		}
	}
}

func TestMiseSetupFailureDetailShowsItsVersionEscaped(t *testing.T) {
	installs := []struct {
		name      string
		installed miseInstallResult
	}{
		{"attempt failed", miseInstallResult{Attempted: true}},
		{"not eligible", miseInstallResult{Observed: true, Class: "native_invalid"}},
	}
	for _, install := range installs {
		for _, row := range repositoryValues {
			t.Run(install.name+" with "+row.name, func(t *testing.T) {
				assertShownEscaped(t, miseSetupOfferFailureDetail(install.installed, row.value, "mise_project"), row)
			})
		}
	}
}

func TestProjectPackageFailureDetailShowsItsErrorEscaped(t *testing.T) {
	for _, row := range repositoryValues {
		t.Run(row.name, func(t *testing.T) {
			detail := projectPackageSetupFailureDetail(Outcome{}, errors.New("registry "+row.value))
			assertShownEscaped(t, detail, row)
		})
	}
}
